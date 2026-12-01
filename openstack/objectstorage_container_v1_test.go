package openstack

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newObjectStorageTestClient(endpoint string) *gophercloud.ServiceClient {
	return &gophercloud.ServiceClient{
		ProviderClient: &gophercloud.ProviderClient{},
		Endpoint:       endpoint,
	}
}

func writeSwiftJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// swiftObject is a minimal object entry of a Swift JSON container listing.
func swiftObject(name string) map[string]any {
	return map[string]any{
		"name":          name,
		"bytes":         1,
		"hash":          "d41d8cd98f00b204e9800998ecf8427e",
		"content_type":  "application/octet-stream",
		"last_modified": "2024-01-01T00:00:00.000000",
	}
}

// fakeSwift is a minimal object storage API fake, backed by a single
// container. Objects are "deleted" by removing them from its objects map, so
// repeated listing passes eventually return an empty container.
type fakeSwift struct {
	container string

	mu sync.Mutex

	objects        map[string]bool   // object name -> exists
	failures       map[string]string // object name -> "error"/"404" injected on individual deletes
	bulkFailures   map[string]string // object name -> "error"/"404" injected on bulk deletes
	bulkStatusCode int               // status code to fail all bulk requests with
	bulkBatches    [][]string        // object names per bulk request
	bulkCalls      int               // number of bulk requests, even if failed
	deleted        map[string]int    // object name/version -> individual deletes
	versionedList  []map[string]any  // listing with versions, overrides objects
}

func newFakeSwift(container string, names ...string) *fakeSwift {
	fs := &fakeSwift{
		container: container,
		objects:   map[string]bool{},
		deleted:   map[string]int{},
	}
	for _, name := range names {
		fs.objects[name] = true
	}

	return fs
}

func (fs *fakeSwift) handler() http.Handler {
	mux := http.NewServeMux()
	prefix := "/" + fs.container

	mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			// Used to detect versioning on the container.
			if fs.versionedList != nil {
				w.Header().Set("X-Versions-Location", "versions")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		fs.mu.Lock()
		defer fs.mu.Unlock()

		marker := r.URL.Query().Get("marker")
		if fs.versionedList != nil {
			// Versioned listing: return the versions after the marker. Swift
			// lists objects in name order, so keep the list name-sorted.
			list := []map[string]any{}
			for _, o := range fs.versionedList {
				if o["name"].(string) > marker {
					list = append(list, o)
				}
			}
			sort.SliceStable(list, func(i, j int) bool {
				return list[i]["name"].(string) < list[j]["name"].(string)
			})
			writeSwiftJSON(w, list)
			return
		}

		names := make([]string, 0, len(fs.objects))
		for name := range fs.objects {
			if name > marker {
				names = append(names, name)
			}
		}
		sort.Strings(names)

		list := make([]map[string]any, 0, len(names))
		for _, name := range names {
			list = append(list, swiftObject(name))
		}
		writeSwiftJSON(w, list)
	})

	mux.HandleFunc(prefix+"/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "not supported", http.StatusBadRequest)
			return
		}

		name, err := url.PathUnescape(strings.TrimPrefix(r.URL.Path, prefix+"/"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		fs.mu.Lock()
		defer fs.mu.Unlock()

		switch fs.failures[name] {
		case "404":
			w.WriteHeader(http.StatusNotFound)
			return
		case "error":
			http.Error(w, "injected failure", http.StatusInternalServerError)
			return
		}

		key := name
		versionID := r.URL.Query().Get("version-id")
		if versionID != "" {
			key += "@" + versionID
		}
		if fs.versionedList != nil && !fs.hasVersionedObject(name, versionID) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fs.deleted[key]++
		if fs.versionedList != nil {
			fs.removeVersionedObject(name, versionID)
		} else if versionID == "" {
			delete(fs.objects, name)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "not supported", http.StatusBadRequest)
			return
		}

		fs.mu.Lock()
		fs.bulkCalls++
		statusCode := fs.bulkStatusCode
		fs.mu.Unlock()

		if statusCode != 0 {
			http.Error(w, "injected bulk failure", statusCode)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var names []string
		escapedContainer := url.PathEscape(fs.container)
		for _, line := range strings.Split(strings.TrimSuffix(string(body), "\n"), "\n") {
			if line == "" {
				continue
			}
			name, err := url.PathUnescape(strings.TrimPrefix(line, escapedContainer+"/"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			names = append(names, name)
		}

		fs.mu.Lock()
		defer fs.mu.Unlock()
		fs.bulkBatches = append(fs.bulkBatches, names)

		var bulkErrors [][]string
		deleted := 0
		notFound := 0
		for _, name := range names {
			switch fs.bulkFailures[name] {
			case "error":
				path := escapedContainer + "/" + url.PathEscape(name)
				bulkErrors = append(bulkErrors, []string{path, "409 Conflict"})
			case "404":
				notFound++
			default:
				if fs.versionedList != nil {
					fs.removeVersionedObject(name, "")
				} else {
					delete(fs.objects, name)
				}
				deleted++
			}
		}

		writeSwiftJSON(w, map[string]any{
			"Response Status":  "200 OK",
			"Response Body":    "",
			"Errors":           bulkErrors,
			"Number Deleted":   deleted,
			"Number Not Found": notFound,
		})
	})

	return mux
}

// hasVersionedObject checks whether an object exists in the versioned
// listing under the given version. An empty versionID matches plain objects
// only.
func (fs *fakeSwift) hasVersionedObject(name, versionID string) bool {
	for _, o := range fs.versionedList {
		if o["name"].(string) != name {
			continue
		}
		oVersion, hasVersion := o["version_id"]
		if versionID == "" && !hasVersion {
			return true
		}
		if versionID != "" && hasVersion && oVersion.(string) == versionID {
			return true
		}
	}
	return false
}

// removeVersionedObject removes an entry from the versioned listing. An empty
// versionID removes only entries without a version, i.e. plain objects.
func (fs *fakeSwift) removeVersionedObject(name, versionID string) {
	remaining := fs.versionedList[:0]
	for _, o := range fs.versionedList {
		if o["name"].(string) == name {
			if versionID != "" {
				if o["version_id"] == versionID {
					continue
				}
			} else if _, hasVersion := o["version_id"]; !hasVersion {
				continue
			}
		}
		remaining = append(remaining, o)
	}
	fs.versionedList = remaining
}

func TestDeleteContainerObjectsBulkV1SplitsBatches(t *testing.T) {
	container := "my-container"
	names := make([]string, 0, objectStorageBulkDeleteBatchSize+1)
	for i := 0; i < objectStorageBulkDeleteBatchSize+1; i++ {
		names = append(names, fmt.Sprintf("obj-%05d", i))
	}

	fs := newFakeSwift(container, names...)
	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsBulkV1(context.Background(), client, container)
	require.NoError(t, err)

	fs.mu.Lock()
	defer fs.mu.Unlock()
	require.Len(t, fs.bulkBatches, 2)

	total := 0
	for _, batch := range fs.bulkBatches {
		total += len(batch)
		assert.LessOrEqual(t, len(batch), objectStorageBulkDeleteBatchSize)
	}
	assert.Equal(t, len(names), total)
	assert.Empty(t, fs.objects)
}

func TestDeleteContainerObjectsBulkV1RetriesBulkErrorsIndividually(t *testing.T) {
	container := "my-container"
	// "obj c/ü" makes the bulk middleware report an error, which must be
	// retried with an individual delete request.
	fs := newFakeSwift(container, "obj-a", "obj c/ü")
	fs.bulkFailures = map[string]string{"obj c/ü": "error"}

	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsBulkV1(context.Background(), client, container)
	require.NoError(t, err)

	fs.mu.Lock()
	defer fs.mu.Unlock()
	require.Len(t, fs.bulkBatches, 1)
	assert.Equal(t, 1, fs.deleted["obj c/ü"])
}

func TestDeleteContainerObjectsBulkV1FallsBackOnBulkRequestFailure(t *testing.T) {
	container := "my-container"
	fs := newFakeSwift(container, "obj-a", "obj-b")
	fs.bulkStatusCode = http.StatusBadRequest
	// Objects that no longer exist must not cause the purge to fail.
	fs.failures = map[string]string{"obj-b": "404"}

	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsBulkV1(context.Background(), client, container)
	require.NoError(t, err)

	assert.GreaterOrEqual(t, fs.bulkCalls, 1)
	fs.mu.Lock()
	defer fs.mu.Unlock()
	assert.Equal(t, 1, fs.deleted["obj-a"])
	assert.NotContains(t, fs.deleted, "obj-b")
}

func TestDeleteContainerObjectsBulkV1PropagatesDeleteFailure(t *testing.T) {
	container := "my-container"
	fs := newFakeSwift(container, "obj-a")
	fs.bulkStatusCode = http.StatusBadRequest
	fs.failures = map[string]string{"obj-a": "error"}

	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsBulkV1(context.Background(), client, container)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "'obj-a'")
}

// versionedObject is a minimal entry of a Swift JSON listing of a versioned
// container (?versions).
func versionedObject(name, versionID string, isLatest bool) map[string]any {
	o := swiftObject(name)
	o["version_id"] = versionID
	o["is_latest"] = isLatest

	return o
}

func TestDeleteContainerObjectsV1Versioned(t *testing.T) {
	container := "my-container"
	fs := newFakeSwift(container)
	fs.versionedList = []map[string]any{
		versionedObject("versioned-object", "111", false),
		versionedObject("versioned-object", "222", true),
		swiftObject("plain-object"),
	}

	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsV1(context.Background(), client, container, true)
	require.NoError(t, err)

	fs.mu.Lock()
	defer fs.mu.Unlock()
	assert.Equal(t, 1, fs.deleted["versioned-object@111"])
	assert.Equal(t, 1, fs.deleted["versioned-object@222"])
	assert.Empty(t, fs.versionedList)
	assert.NotContains(t, fs.deleted, "plain-object")
	require.Len(t, fs.bulkBatches, 1)
	assert.Equal(t, []string{"plain-object"}, fs.bulkBatches[0])
}

func TestDeleteContainerObjectsV1VersionedWithoutBulk(t *testing.T) {
	container := "my-container"
	fs := newFakeSwift(container)
	fs.versionedList = []map[string]any{
		versionedObject("versioned-object", "111", false),
		swiftObject("plain-object"),
	}

	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsV1(context.Background(), client, container, false)
	require.NoError(t, err)

	fs.mu.Lock()
	defer fs.mu.Unlock()
	assert.Equal(t, 1, fs.deleted["versioned-object@111"])
	assert.Equal(t, 1, fs.deleted["plain-object"])
	assert.Zero(t, fs.bulkCalls)
	assert.Empty(t, fs.versionedList)
}

func TestDeleteContainerObjectsV1VersionedPropagatesVersionDeleteFailure(t *testing.T) {
	container := "my-container"
	fs := newFakeSwift(container)
	fs.versionedList = []map[string]any{
		versionedObject("versioned-object", "111", false),
	}
	fs.failures = map[string]string{"versioned-object": "error"}

	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsV1(context.Background(), client, container, true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "versioned-object@111")
	assert.False(t, strings.Contains(err.Error(), "'latest'"))
}

func TestDeleteContainerObjectsV1VersionedTolerates404(t *testing.T) {
	container := "my-container"
	fs := newFakeSwift(container)
	fs.versionedList = []map[string]any{
		versionedObject("versioned-object", "111", true),
	}
	// Simulates a version that is already gone: the delete request for it
	// returns 404, e.g. because an overlapping request deleted it first.
	fs.failures = map[string]string{"versioned-object": "404"}

	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsV1(context.Background(), client, container, true)
	require.NoError(t, err)

	fs.mu.Lock()
	defer fs.mu.Unlock()
	assert.NotContains(t, fs.deleted, "versioned-object@111")
}

func TestDeleteContainerObjectsV1SequentialWithoutBulk(t *testing.T) {
	container := "my-container"
	fs := newFakeSwift(container, "obj-a", "obj-b", "obj-c")

	srv := httptest.NewServer(fs.handler())
	defer srv.Close()

	client := newObjectStorageTestClient(srv.URL + "/")
	err := deleteContainerObjectsV1(context.Background(), client, container, false)
	require.NoError(t, err)

	fs.mu.Lock()
	defer fs.mu.Unlock()
	assert.Zero(t, fs.bulkCalls)
	for _, name := range []string{"obj-a", "obj-b", "obj-c"} {
		assert.Equal(t, 1, fs.deleted[name])
	}
	assert.Empty(t, fs.objects)
}
