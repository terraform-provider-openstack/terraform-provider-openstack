package openstack

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/blockstorage/v3/backups"
	"github.com/gophercloud/gophercloud/v2/openstack/blockstorage/v3/volumes"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccBlockStorageV3Volume_basic(t *testing.T) {
	var volume volumes.Volume

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckBlockStorageV3VolumeDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccBlockStorageV3VolumeBasic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBlockStorageV3VolumeExists(t.Context(), "openstack_blockstorage_volume_v3.volume_1", &volume),
					testAccCheckBlockStorageV3VolumeMetadata(&volume, "foo", "bar"),
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "name", "volume_1"),
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "size", "1"),
				),
			},
			{
				ResourceName:      "openstack_blockstorage_volume_v3.volume_1",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBlockStorageV3VolumeUpdate,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBlockStorageV3VolumeExists(t.Context(), "openstack_blockstorage_volume_v3.volume_1", &volume),
					testAccCheckBlockStorageV3VolumeMetadata(&volume, "foo", "bar"),
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "name", "volume_1-updated"),
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "size", "2"),
				),
			},
		},
	})
}

func TestAccBlockStorageV3Volume_online_resize(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
			testAccPreOnlineResize(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckBlockStorageV3VolumeDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccBlockStorageV3VolumeOnlineResize(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "size", "1"),
				),
			},
			{
				Config: testAccBlockStorageV3VolumeOnlineResizeUpdate(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "size", "2"),
				),
			},
		},
	})
}

func TestAccBlockStorageV3Volume_image(t *testing.T) {
	var volume volumes.Volume

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckBlockStorageV3VolumeDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccBlockStorageV3VolumeImage(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBlockStorageV3VolumeExists(t.Context(), "openstack_blockstorage_volume_v3.volume_1", &volume),
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "name", "volume_1"),
				),
			},
			{
				ResourceName:      "openstack_blockstorage_volume_v3.volume_1",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccBlockStorageV3Volume_timeout(t *testing.T) {
	var volume volumes.Volume

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckBlockStorageV3VolumeDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccBlockStorageV3VolumeTimeout,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBlockStorageV3VolumeExists(t.Context(), "openstack_blockstorage_volume_v3.volume_1", &volume),
				),
			},
		},
	})
}

func TestAccBlockStorageV3Volume_attachment(t *testing.T) {
	var volume volumes.Volume

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckBlockStorageV3VolumeDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccBlockStorageV3VolumeAttachment(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBlockStorageV3VolumeExists(t.Context(), "openstack_blockstorage_volume_v3.volume_1", &volume),
					testAccCheckBlockStorageV3VolumeAttachment(&volume, *regexp.MustCompile(`\/dev\/.dc`)),
				),
			},
		},
	})
}

func TestAccBlockStorageV3VolumeFromBackup(t *testing.T) {
	var volume volumes.Volume

	var backupID string

	// The backup has to exist before the config is built, so run the
	// prechecks first to avoid creating it for skipped runs.
	if os.Getenv("TF_ACC") != "" {
		testAccPreCheck(t)
		testAccPreCheckNonAdminOnly(t)

		backupID = testAccBlockStorageV3CreateBackup(t)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckBlockStorageV3VolumeDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccBlockStorageV3VolumeFromBackup(backupID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBlockStorageV3VolumeExists(t.Context(), "openstack_blockstorage_volume_v3.volume_1", &volume),
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "name", "volume_1"),
				),
			},
		},
	})
}

// testAccBlockStorageV3CreateBackup creates a volume and a backup of it, and
// registers their deletion as a test cleanup. It returns the backup ID.
func testAccBlockStorageV3CreateBackup(t *testing.T) string {
	t.Helper()

	ctx := t.Context()

	config, err := testAccAuthFromEnv(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client, err := config.BlockStorageV3Client(ctx, osRegionName)
	if err != nil {
		t.Fatal(err)
	}

	volume, err := volumes.Create(ctx, client, volumes.CreateOpts{
		Size: 1,
		Name: acctest.RandomWithPrefix("tf-acc-volume"),
	}, nil).Extract()
	if err != nil {
		t.Fatal(err)
	}

	var backupID string

	t.Cleanup(func() {
		// t.Context() is canceled before cleanups run.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Minute)
		defer cancel()

		if backupID != "" {
			err := backups.Delete(ctx, client, backupID).ExtractErr()
			if err != nil && !gophercloud.ResponseCodeIs(err, http.StatusNotFound) {
				t.Errorf("Error deleting backup %s: %s", backupID, err)
			}

			err = testAccBlockStorageV3BackupWaitForDelete(ctx, client, backupID)
			if err != nil {
				t.Errorf("Error waiting for backup %s to be deleted: %s", backupID, err)
			}
		}

		err := volumes.Delete(ctx, client, volume.ID, nil).ExtractErr()
		if err != nil && !gophercloud.ResponseCodeIs(err, http.StatusNotFound) {
			t.Errorf("Error deleting volume %s: %s", volume.ID, err)
		}
	})

	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	err = volumes.WaitForStatus(waitCtx, client, volume.ID, "available")
	if err != nil {
		t.Fatal(err)
	}

	backup, err := backups.Create(ctx, client, backups.CreateOpts{
		VolumeID: volume.ID,
		Name:     acctest.RandomWithPrefix("tf-acc-backup"),
	}).Extract()
	if err != nil {
		t.Fatal(err)
	}

	backupID = backup.ID

	err = gophercloud.WaitFor(waitCtx, func(ctx context.Context) (bool, error) {
		b, err := backups.Get(ctx, client, backupID).Extract()
		if err != nil {
			return false, err
		}

		if b.Status == "error" {
			return false, fmt.Errorf("backup %s went into error status", backupID)
		}

		return b.Status == "available", nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return backupID
}

func testAccBlockStorageV3BackupWaitForDelete(ctx context.Context, client *gophercloud.ServiceClient, id string) error {
	return gophercloud.WaitFor(ctx, func(ctx context.Context) (bool, error) {
		_, err := backups.Get(ctx, client, id).Extract()
		if gophercloud.ResponseCodeIs(err, http.StatusNotFound) {
			return true, nil
		}

		return false, err
	})
}

func testAccCheckBlockStorageV3VolumeDestroy(ctx context.Context) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		config := testAccProvider.Meta().(*Config)

		blockStorageClient, err := config.BlockStorageV3Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack block storage client: %w", err)
		}

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "openstack_blockstorage_volume_v3" {
				continue
			}

			_, err := volumes.Get(ctx, blockStorageClient, rs.Primary.ID).Extract()
			if err == nil {
				return errors.New("Volume still exists")
			}
		}

		return nil
	}
}

func testAccCheckBlockStorageV3VolumeExists(ctx context.Context, n string, volume *volumes.Volume) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("No ID is set")
		}

		config := testAccProvider.Meta().(*Config)

		blockStorageClient, err := config.BlockStorageV3Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack block storage client: %w", err)
		}

		found, err := volumes.Get(ctx, blockStorageClient, rs.Primary.ID).Extract()
		if err != nil {
			return err
		}

		if found.ID != rs.Primary.ID {
			return errors.New("Volume not found")
		}

		*volume = *found

		return nil
	}
}

func testAccCheckBlockStorageV3VolumeMetadata(
	volume *volumes.Volume, k string, v string,
) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if volume.Metadata == nil {
			return errors.New("No metadata")
		}

		for key, value := range volume.Metadata {
			if k != key {
				continue
			}

			if v == value {
				return nil
			}

			return fmt.Errorf("Bad value for %s: %s", k, value)
		}

		return fmt.Errorf("Metadata not found: %s", k)
	}
}

func testAccCheckBlockStorageV3VolumeAttachment(
	volume *volumes.Volume, r regexp.Regexp,
) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if volume.Attachments == nil {
			return errors.New("No Attachment information")
		}

		if len(volume.Attachments) == 0 {
			return errors.New("Volume shows not being attached to any Instance")
		} else if len(volume.Attachments) > 1 {
			return errors.New("Volume shows being attached to more Instances than expected")
		}

		match := r.MatchString(volume.Attachments[0].Device)
		if match {
			return nil
		}

		return errors.New("Volume shows other mountpoint than expected")
	}
}

func TestAccBlockStorageV3Volume_VolumeTypeUpdate(t *testing.T) {
	var volume volumes.Volume

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckBlockStorageV3VolumeDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccBlockStorageV3VolumeRetype(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBlockStorageV3VolumeExists(t.Context(), "openstack_blockstorage_volume_v3.volume_1", &volume),
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "volume_type", "initial_type"),
				),
			},
			{
				Config: testAccBlockStorageV3VolumeRetypeUpdate(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBlockStorageV3VolumeExists(t.Context(), "openstack_blockstorage_volume_v3.volume_1", &volume),
					resource.TestCheckResourceAttr(
						"openstack_blockstorage_volume_v3.volume_1", "volume_type", "new_type"),
				),
			},
		},
	})
}

const testAccBlockStorageV3VolumeBasic = `
resource "openstack_blockstorage_volume_v3" "volume_1" {
  name = "volume_1"
  description = "first test volume"
  metadata = {
    foo = "bar"
  }
  size = 1
  volume_retype_policy = "never"
}
`

func testAccBlockStorageV3VolumeOnlineResize() string {
	return fmt.Sprintf(`
resource "openstack_compute_instance_v2" "basic" {
  name            = "instance_1"
  flavor_name     = "%s"
  image_name      = "%s"
}

resource "openstack_blockstorage_volume_v3" "volume_1" {
  name = "volume_1"
  description = "test volume"
  size = 1
  enable_online_resize = true
}

resource "openstack_compute_volume_attach_v2" "va_1" {
  instance_id = openstack_compute_instance_v2.basic.id
  volume_id   = openstack_blockstorage_volume_v3.volume_1.id
}
`, osFlavorName, osImageName)
}

func testAccBlockStorageV3VolumeOnlineResizeUpdate() string {
	return fmt.Sprintf(`
resource "openstack_compute_instance_v2" "basic" {
  name            = "instance_1"
  flavor_name     = "%s"
  image_name      = "%s"
}

resource "openstack_blockstorage_volume_v3" "volume_1" {
  name = "volume_1"
  description = "test volume"
  size = 2
  enable_online_resize = true
}

resource "openstack_compute_volume_attach_v2" "va_1" {
  instance_id = openstack_compute_instance_v2.basic.id
  volume_id   = openstack_blockstorage_volume_v3.volume_1.id
}
`, osFlavorName, osImageName)
}

const testAccBlockStorageV3VolumeUpdate = `
resource "openstack_blockstorage_volume_v3" "volume_1" {
  name = "volume_1-updated"
  description = "first test volume"
  metadata = {
    foo = "bar"
  }
  size = 2
}
`

func testAccBlockStorageV3VolumeImage() string {
	return fmt.Sprintf(`
resource "openstack_blockstorage_volume_v3" "volume_1" {
  name = "volume_1"
  size = 5
  image_id = "%s"
}
`, osImageID)
}

const testAccBlockStorageV3VolumeTimeout = `
resource "openstack_blockstorage_volume_v3" "volume_1" {
  name = "volume_1"
  description = "first test volume"
  size = 1

  timeouts {
    create = "5m"
    delete = "5m"
  }
}
`

func testAccBlockStorageV3VolumeAttachment() string {
	return fmt.Sprintf(`
resource "openstack_blockstorage_volume_v3" "volume_1" {
  name = "volume_1"
  size = 1
}

resource "openstack_compute_instance_v2" "instance_1" {
  name = "instance_1"
  security_groups = ["default"]
  network {
    uuid = "%s"
  }
}

resource "openstack_compute_volume_attach_v2" "va_1" {
  instance_id = openstack_compute_instance_v2.instance_1.id
  volume_id = openstack_blockstorage_volume_v3.volume_1.id
  device = "/dev/vdc"
}
`, osNetworkID)
}

func testAccBlockStorageV3VolumeFromBackup(backupID string) string {
	return fmt.Sprintf(`
resource "openstack_blockstorage_volume_v3" "volume_1" {
  name = "volume_1"
  backup_id = "%s"
  size = 2
}
`, backupID)
}

func testAccBlockStorageV3VolumeRetype() string {
	return `
resource "openstack_blockstorage_volume_type_v3" "initial_type" {
  name        = "initial_type"
  description = "initial_type"
  is_public   = true
}

resource "openstack_blockstorage_volume_type_v3" "new_type" {
  name        = "new_type"
  description = "new_type"
  is_public   = true
}

resource "openstack_blockstorage_volume_v3" "volume_1" {
  name                 = "volume_1"
  size                 = 1
  volume_retype_policy = "on-demand"
  volume_type          = openstack_blockstorage_volume_type_v3.initial_type.name
}`
}

func testAccBlockStorageV3VolumeRetypeUpdate() string {
	return `
resource "openstack_blockstorage_volume_type_v3" "initial_type" {
  name        = "initial_type"
  description = "initial_type"
  is_public   = true
}

resource "openstack_blockstorage_volume_type_v3" "new_type" {
  name        = "new_type"
  description = "new_type"
  is_public   = true
}

resource "openstack_blockstorage_volume_v3" "volume_1" {
  name                 = "volume_1"
  size                 = 1
  volume_retype_policy = "on-demand"
  volume_type          = openstack_blockstorage_volume_type_v3.new_type.name
}`
}
