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
	deleted        map[string]int    // object name -> individual deletes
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
		fs.mu.Lock()
		defer fs.mu.Unlock()

		marker := r.URL.Query().Get("marker")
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

		fs.deleted[name]++
		delete(fs.objects, name)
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
				delete(fs.objects, name)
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
