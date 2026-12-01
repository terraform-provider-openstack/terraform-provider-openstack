package openstack

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/objectstorage/v1/containers"
	"github.com/gophercloud/gophercloud/v2/openstack/objectstorage/v1/objects"
	"github.com/gophercloud/gophercloud/v2/pagination"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceObjectStorageContainerV1() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceObjectStorageContainerV1Create,
		ReadContext:   resourceObjectStorageContainerV1Read,
		UpdateContext: resourceObjectStorageContainerV1Update,
		DeleteContext: resourceObjectStorageContainerV1Delete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaVersion: 1,
		StateUpgraders: []schema.StateUpgrader{
			{
				Type:    resourceObjectStorageContainerV1V0().CoreConfigSchema().ImpliedType(),
				Upgrade: resourceObjectStorageContainerStateUpgradeV0,
				Version: 0,
			},
		},

		Schema: map[string]*schema.Schema{
			"region": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: false,
			},
			"container_read": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: false,
			},
			"container_sync_to": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: false,
			},
			"container_sync_key": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: false,
			},
			"container_write": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: false,
			},
			"content_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: false,
			},
			"versioning": {
				Type:          schema.TypeBool,
				Optional:      true,
				Default:       false,
				ConflictsWith: []string{"versioning_legacy"},
			},
			"versioning_legacy": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ValidateFunc: validation.StringInSlice([]string{
								"versions", "history",
							}, true),
						},
						"location": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
				ConflictsWith: []string{"versioning"},
				// This method is not actually deprecated on Openstack layer. They
				// are strongly advising to use the method through `versioning`.
				// Deprecation notice is to drive users to use it as well but might
				// not be removed if it's not removed from upstream Openstack first
				Deprecated: "Use newer \"versioning\" implementation",
			},
			"metadata": {
				Type:     schema.TypeMap,
				Optional: true,
				ForceNew: false,
			},
			"force_destroy": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"storage_policy": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"storage_class": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
		},
	}
}

func resourceObjectStorageContainerV1Create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	objectStorageClient, err := config.ObjectStorageV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("error creating OpenStack object storage client: %s", err)
	}

	cn := d.Get("name").(string)

	createOpts := &containerCreateOpts{
		CreateOpts: containers.CreateOpts{
			ContainerRead:    d.Get("container_read").(string),
			ContainerSyncTo:  d.Get("container_sync_to").(string),
			ContainerSyncKey: d.Get("container_sync_key").(string),
			ContainerWrite:   d.Get("container_write").(string),
			ContentType:      d.Get("content_type").(string),
			StoragePolicy:    d.Get("storage_policy").(string),
			VersionsEnabled:  d.Get("versioning").(bool),
			Metadata:         resourceContainerMetadataV2(d),
		},
		StorageClass: d.Get("storage_class").(string),
	}

	versioning := d.Get("versioning_legacy").(*schema.Set)
	if versioning.Len() > 0 {
		vParams := versioning.List()[0]
		if vRaw, ok := vParams.(map[string]any); ok {
			switch vRaw["type"].(string) {
			case "versions":
				createOpts.VersionsLocation = vRaw["location"].(string)
			case "history":
				createOpts.HistoryLocation = vRaw["location"].(string)
			}
		}
	}

	log.Printf("[DEBUG] Create Options for objectstorage_container_v1: %#v", createOpts)

	_, err = containers.Create(ctx, objectStorageClient, cn, createOpts).Extract()
	if err != nil {
		return diag.Errorf("error creating objectstorage_container_v1: %s", err)
	}

	log.Printf("[INFO] objectstorage_container_v1 created with ID: %s", cn)

	// Store the ID now
	d.SetId(cn)

	return resourceObjectStorageContainerV1Read(ctx, d, meta)
}

func resourceObjectStorageContainerV1Read(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	objectStorageClient, err := config.ObjectStorageV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("error creating OpenStack object storage client: %s", err)
	}

	result := containers.Get(ctx, objectStorageClient, d.Id(), nil)
	if result.Err != nil {
		return diag.FromErr(CheckDeleted(d, result.Err, "container"))
	}

	headers, err := result.Extract()
	if err != nil {
		return diag.Errorf("error extracting headers for objectstorage_container_v1 '%s': %s", d.Id(), err)
	}

	log.Printf("[DEBUG] Retrieved headers for objectstorage_container_v1 '%s': %#v", d.Id(), headers)

	metadata, err := result.ExtractMetadata()
	if err != nil {
		return diag.Errorf("error extracting metadata for objectstorage_container_v1 '%s': %s", d.Id(), err)
	}

	log.Printf("[DEBUG] Retrieved metadata for objectstorage_container_v1 '%s': %#v", d.Id(), metadata)

	d.Set("name", d.Id())

	if len(headers.Read) > 0 && headers.Read[0] != "" {
		d.Set("container_read", strings.Join(headers.Read, ","))
	}

	if len(headers.Write) > 0 && headers.Write[0] != "" {
		d.Set("container_write", strings.Join(headers.Write, ","))
	}

	if len(headers.StoragePolicy) > 0 {
		d.Set("storage_policy", headers.StoragePolicy)
	}

	versioningResource := resourceObjectStorageContainerV1().Schema["versioning_legacy"].Elem.(*schema.Resource)

	if headers.VersionsLocation != "" && headers.HistoryLocation != "" {
		return diag.Errorf("error reading versioning headers for objectstorage_container_v1 '%s': found location for both exclusive types, versions ('%s') and history ('%s')", d.Id(), headers.VersionsLocation, headers.HistoryLocation)
	}

	if headers.VersionsLocation != "" {
		versioning := map[string]any{
			"type":     "versions",
			"location": headers.VersionsLocation,
		}
		if err := d.Set("versioning_legacy", schema.NewSet(schema.HashResource(versioningResource), []any{versioning})); err != nil {
			return diag.Errorf("error setting 'versions' versioning for objectstorage_container_v1 '%s': %s", d.Id(), err)
		}
	}

	if headers.HistoryLocation != "" {
		versioning := map[string]any{
			"type":     "history",
			"location": headers.HistoryLocation,
		}
		if err := d.Set("versioning_legacy", schema.NewSet(schema.HashResource(versioningResource), []any{versioning})); err != nil {
			return diag.Errorf("error setting 'history' versioning for objectstorage_container_v1 '%s': %s", d.Id(), err)
		}
	}

	// Despite the create request "X-Object-Storage-Class" header, the
	// response header is "X-Storage-Class".
	d.Set("storage_class", result.Header.Get("X-Storage-Class"))

	d.Set("versioning", headers.VersionsEnabled)
	d.Set("region", GetRegion(d, config))

	return nil
}

func resourceObjectStorageContainerV1Update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	objectStorageClient, err := config.ObjectStorageV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("error creating OpenStack object storage client: %s", err)
	}

	containerRead := d.Get("container_read").(string)
	containerSyncTo := d.Get("container_sync_to").(string)
	containerSyncKey := d.Get("container_sync_key").(string)
	containerWrite := d.Get("container_write").(string)
	contentType := d.Get("content_type").(string)

	updateOpts := containers.UpdateOpts{
		ContainerRead:    &containerRead,
		ContainerSyncTo:  &containerSyncTo,
		ContainerSyncKey: &containerSyncKey,
		ContainerWrite:   &containerWrite,
		ContentType:      &contentType,
	}

	if d.HasChange("versioning") {
		versioning := d.Get("versioning").(bool)
		updateOpts.VersionsEnabled = &versioning
	}

	if d.HasChange("versioning_legacy") {
		versioning := d.Get("versioning_legacy").(*schema.Set)
		if versioning.Len() == 0 {
			updateOpts.RemoveVersionsLocation = "true"
			updateOpts.RemoveHistoryLocation = "true"
		} else {
			vParams := versioning.List()[0]
			if vRaw, ok := vParams.(map[string]any); ok {
				if len(vRaw["location"].(string)) == 0 || len(vRaw["type"].(string)) == 0 {
					updateOpts.RemoveVersionsLocation = "true"
					updateOpts.RemoveHistoryLocation = "true"
				}

				switch vRaw["type"].(string) {
				case "versions":
					updateOpts.VersionsLocation = vRaw["location"].(string)
				case "history":
					updateOpts.HistoryLocation = vRaw["location"].(string)
				}
			}
		}
	}

	// remove legacy versioning first, before enabling the new versioning
	if updateOpts.VersionsEnabled != nil && *updateOpts.VersionsEnabled &&
		(updateOpts.RemoveVersionsLocation == "true" || updateOpts.RemoveHistoryLocation == "true") {
		opts := containers.UpdateOpts{
			RemoveVersionsLocation: "true",
			RemoveHistoryLocation:  "true",
		}

		_, err = containers.Update(ctx, objectStorageClient, d.Id(), opts).Extract()
		if err != nil {
			return diag.Errorf("error updating objectstorage_container_v1 '%s': %s", d.Id(), err)
		}
	}

	// remove new versioning first, before enabling the legacy versioning
	if (updateOpts.VersionsLocation != "" || updateOpts.HistoryLocation != "") &&
		updateOpts.VersionsEnabled != nil && !*updateOpts.VersionsEnabled {
		opts := containers.UpdateOpts{
			VersionsEnabled: updateOpts.VersionsEnabled,
		}

		_, err = containers.Update(ctx, objectStorageClient, d.Id(), opts).Extract()
		if err != nil {
			return diag.Errorf("error updating objectstorage_container_v1 '%s': %s", d.Id(), err)
		}
	}

	if d.HasChange("metadata") {
		updateOpts.Metadata = resourceContainerMetadataV2(d)
	}

	_, err = containers.Update(ctx, objectStorageClient, d.Id(), updateOpts).Extract()
	if err != nil {
		return diag.Errorf("error updating objectstorage_container_v1 '%s': %s", d.Id(), err)
	}

	return resourceObjectStorageContainerV1Read(ctx, d, meta)
}

func resourceObjectStorageContainerV1Delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	objectStorageClient, err := config.ObjectStorageV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("error creating OpenStack object storage client: %s", err)
	}

	_, err = containers.Delete(ctx, objectStorageClient, d.Id()).Extract()
	if err != nil {
		if gophercloud.ResponseCodeIs(err, http.StatusConflict) && d.Get("force_destroy").(bool) {
			// Container may have things. Delete them.
			log.Printf("[DEBUG] Attempting to forceDestroy objectstorage_container_v1 '%s': %+v", d.Id(), err)

			err := deleteContainerObjectsV1(ctx, objectStorageClient, d.Id(), config.ObjectStorageBulkDelete)

			if err != nil {
				return diag.FromErr(err)
			}

			return resourceObjectStorageContainerV1Delete(ctx, d, meta)
		}

		return diag.FromErr(CheckDeleted(d, err, fmt.Sprintf("error deleting objectstorage_container_v1 '%s'", d.Id())))
	}

	d.SetId("")

	return nil
}

func resourceContainerMetadataV2(d *schema.ResourceData) map[string]string {
	m := make(map[string]string)
	for key, val := range d.Get("metadata").(map[string]any) {
		m[key] = val.(string)
	}

	return m
}

const (
	// objectStorageBulkDeleteBatchSize matches Swift's default
	// max_deletes_per_request of the bulk-delete middleware.
	objectStorageBulkDeleteBatchSize = 10000
	// objectStorageDeleteConcurrency is the number of concurrent
	// delete requests performed while purging a container.
	objectStorageDeleteConcurrency = 5
)

// deleteContainerObjectsV1 deletes all objects of the given container. For
// versioned containers all object versions are deleted as well. When
// bulkDelete is true the Swift bulk-delete middleware is used, which deletes
// up to objectStorageBulkDeleteBatchSize objects per request using
// objectStorageDeleteConcurrency concurrent requests. Individual deletes are
// performed concurrently as well.
func deleteContainerObjectsV1(ctx context.Context, objectStorageClient *gophercloud.ServiceClient, container string, bulkDelete bool) error {
	headers, err := containers.Get(ctx, objectStorageClient, container, nil).Extract()
	if err != nil {
		return fmt.Errorf("error fetching headers of objectstorage_container_v1 '%s': %+w", container, err)
	}

	if headers.VersionsEnabled || headers.VersionsLocation != "" || headers.HistoryLocation != "" {
		// Object versions can only be addressed by their version ID, which
		// the bulk-delete middleware does not support. Objects without any
		// versions can still be deleted in bulk. With legacy versioning,
		// deleting an object restores ("pops back") its previous version, so
		// list and delete again until a pass no longer deletes anything.
		for {
			deleted, err := deleteContainerObjectVersionsV1(ctx, objectStorageClient, container, bulkDelete)
			if err != nil {
				return err
			}

			if deleted == 0 {
				return nil
			}
		}
	}

	if bulkDelete {
		return deleteContainerObjectsBulkV1(ctx, objectStorageClient, container)
	}

	return deleteContainerObjectsSequentialV1(ctx, objectStorageClient, container)
}

// deleteContainerObjectVersionsV1 performs a single list and delete pass over
// a versioned container and returns the number of deleted objects. Object
// versions are deleted by their version ID with individual, concurrent delete
// requests, since the bulk-delete middleware cannot address object versions.
// Objects without any versions are deleted by name, in bulk when bulkDelete is
// true.
func deleteContainerObjectVersionsV1(ctx context.Context, objectStorageClient *gophercloud.ServiceClient, container string, bulkDelete bool) (int, error) {
	// Cancellation is used to stop all workers as soon as one of them fails.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	versionedJobs := make(chan objects.Object, objectStorageDeleteConcurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	var deleted int

	for i := 0; i < objectStorageDeleteConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for object := range versionedJobs {
				if ctx.Err() != nil {
					// Keep draining the jobs channel so the pager does not
					// block, but don't perform any more work.
					continue
				}

				opts := objects.DeleteOpts{
					ObjectVersionID: object.VersionID,
				}

				_, err := objects.Delete(ctx, objectStorageClient, container, object.Name, opts).Extract()
				if err != nil {
					if gophercloud.ResponseCodeIs(err, http.StatusNotFound) {
						// The version has already been deleted, e.g. by an
						// overlapping request. Treat it as already gone.
						continue
					}

					latest := "latest"
					if !object.IsLatest && object.VersionID != "" {
						latest = object.VersionID
					}

					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("error deleting object '%s@%s' from objectstorage_container_v1 '%s': %+w", object.Name, latest, container, err)
					}
					mu.Unlock()
					cancel()
					continue
				}

				mu.Lock()
				deleted++
				mu.Unlock()
			}
		}()
	}

	var plainNames []string
	opts := &objects.ListOpts{
		Versions: true,
	}
	// Retrieve a pager (i.e. a paginated collection)
	pager := objects.List(objectStorageClient, container, opts)
	// Define an anonymous function to be executed on each page's iteration
	pagerErr := pager.EachPage(ctx, func(_ context.Context, page pagination.Page) (bool, error) {
		objectList, err := objects.ExtractInfo(page)
		if err != nil {
			return false, fmt.Errorf("error extracting names from objects from page for objectstorage_container_v1 '%s': %+w", container, err)
		}

		for _, object := range objectList {
			if object.VersionID == "" {
				plainNames = append(plainNames, object.Name)
				continue
			}

			select {
			case versionedJobs <- object:
			case <-ctx.Done():
				return false, ctx.Err()
			}
		}

		return true, nil
	})
	close(versionedJobs)
	wg.Wait()

	if firstErr != nil {
		return deleted, firstErr
	}

	if pagerErr != nil {
		return deleted, pagerErr
	}

	if len(plainNames) == 0 {
		return deleted, nil
	}

	if bulkDelete {
		n, err := bulkDeleteObjectsV1(ctx, objectStorageClient, container, plainNames)
		return deleted + n, err
	}

	n, err := deleteContainerObjectsIndividuallyV1(ctx, objectStorageClient, container, plainNames)
	return deleted + n, err
}

// deleteContainerObjectsSequentialV1 deletes all objects of a container with
// individual delete requests, one page at a time.
func deleteContainerObjectsSequentialV1(ctx context.Context, objectStorageClient *gophercloud.ServiceClient, container string) error {
	pager := objects.List(objectStorageClient, container, &objects.ListOpts{})
	return pager.EachPage(ctx, func(_ context.Context, page pagination.Page) (bool, error) {
		objectNames, err := objects.ExtractNames(page)
		if err != nil {
			return false, fmt.Errorf("error extracting names from objects from page for objectstorage_container_v1 '%s': %+w", container, err)
		}

		_, err = deleteContainerObjectsIndividuallyV1(ctx, objectStorageClient, container, objectNames)
		if err != nil {
			return false, err
		}

		return true, nil
	})
}

// deleteContainerObjectsBulkV1 deletes all objects of a container using the
// Swift bulk-delete middleware. Objects are listed page by page and deleted in
// batches with concurrent requests. Deletion and listing run concurrently,
// therefore listing and deleting is repeated until a pass no longer deletes
// any object.
func deleteContainerObjectsBulkV1(ctx context.Context, objectStorageClient *gophercloud.ServiceClient, container string) error {
	for {
		deleted, err := deleteContainerObjectsBulkPassV1(ctx, objectStorageClient, container)
		if err != nil {
			return err
		}

		if deleted == 0 {
			return nil
		}
	}
}

func deleteContainerObjectsBulkPassV1(ctx context.Context, objectStorageClient *gophercloud.ServiceClient, container string) (int, error) {
	// Cancellation is used to stop all workers as soon as one of them fails.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan []string, objectStorageDeleteConcurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	var deleted int

	for i := 0; i < objectStorageDeleteConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range jobs {
				if ctx.Err() != nil {
					// Keep draining the jobs channel so the pager does not
					// block, but don't perform any more work.
					continue
				}

				n, err := bulkDeleteObjectsV1(ctx, objectStorageClient, container, batch)
				mu.Lock()
				deleted += n
				if err != nil && firstErr == nil {
					firstErr = err
				}
				mu.Unlock()

				if err != nil {
					cancel()
				}
			}
		}()
	}

	pager := objects.List(objectStorageClient, container, &objects.ListOpts{})
	pagerErr := pager.EachPage(ctx, func(_ context.Context, page pagination.Page) (bool, error) {
		objectNames, err := objects.ExtractNames(page)
		if err != nil {
			return false, fmt.Errorf("error extracting names from objects from page for objectstorage_container_v1 '%s': %+w", container, err)
		}

		for len(objectNames) > 0 {
			batch := objectNames
			if len(batch) > objectStorageBulkDeleteBatchSize {
				batch = batch[:objectStorageBulkDeleteBatchSize]
			}
			objectNames = objectNames[len(batch):]

			select {
			case jobs <- batch:
			case <-ctx.Done():
				return false, ctx.Err()
			}
		}

		return true, nil
	})
	close(jobs)
	wg.Wait()

	if firstErr != nil {
		return deleted, firstErr
	}

	return deleted, pagerErr
}

// bulkDeleteObjectsV1 deletes a batch of objects via the bulk-delete
// middleware. Objects the middleware could not delete (or the whole batch, if
// the request itself failed) are retried with individual delete requests.
func bulkDeleteObjectsV1(ctx context.Context, objectStorageClient *gophercloud.ServiceClient, container string, names []string) (int, error) {
	resp, err := objects.BulkDelete(ctx, objectStorageClient, container, names).Extract()
	if err != nil {
		log.Printf("[DEBUG] Bulk-delete of %d objects from objectstorage_container_v1 '%s' failed, falling back to individual deletions: %+v", len(names), container, err)

		return deleteContainerObjectsIndividuallyV1(ctx, objectStorageClient, container, names)
	}

	if len(resp.Errors) > 0 {
		failed := make([]string, 0, len(resp.Errors))
		prefix := url.PathEscape(container) + "/"
		for _, e := range resp.Errors {
			if len(e) == 0 {
				continue
			}
			if name, err := url.PathUnescape(strings.TrimPrefix(e[0], prefix)); err == nil && name != e[0] {
				failed = append(failed, name)
			}
		}

		if len(failed) > 0 {
			n, err := deleteContainerObjectsIndividuallyV1(ctx, objectStorageClient, container, failed)
			return resp.NumberDeleted + n, err
		}

		return resp.NumberDeleted, fmt.Errorf("bulk-delete of objects from objectstorage_container_v1 '%s' failed: %+v", container, resp.Errors)
	}

	return resp.NumberDeleted, nil
}

// deleteContainerObjectsIndividuallyV1 deletes the given objects one by one.
// Objects that no longer exist are treated as successfully deleted.
func deleteContainerObjectsIndividuallyV1(ctx context.Context, objectStorageClient *gophercloud.ServiceClient, container string, names []string) (int, error) {
	deleted := 0
	for _, name := range names {
		_, err := objects.Delete(ctx, objectStorageClient, container, name, nil).Extract()
		if err != nil {
			if gophercloud.ResponseCodeIs(err, http.StatusNotFound) {
				continue
			}

			return deleted, fmt.Errorf("error deleting object '%s' from objectstorage_container_v1 '%s': %+w", name, container, err)
		}
		deleted++
	}

	return deleted, nil
}
