package openstack

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/image/v2/members"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccImagesImageAccessAcceptV2_basic(t *testing.T) {
	var member members.Member

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckImagesImageAccessAcceptV2Destroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccImagesImageAccessAcceptV2Basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckImagesImageAccessV2Exists(t.Context(), "openstack_images_image_access_accept_v2.image_access_accept_1", &member),
					resource.TestCheckResourceAttrPtr(
						"openstack_images_image_access_accept_v2.image_access_accept_1", "status", &member.Status),
					resource.TestCheckResourceAttr(
						"openstack_images_image_access_accept_v2.image_access_accept_1", "status", "accepted"),
				),
			},
			{
				ResourceName:      "openstack_images_image_access_accept_v2.image_access_accept_1",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccImagesImageAccessAcceptV2Update(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckImagesImageAccessV2Exists(t.Context(), "openstack_images_image_access_accept_v2.image_access_accept_1", &member),
					resource.TestCheckResourceAttrPtr(
						"openstack_images_image_access_accept_v2.image_access_accept_1", "status", &member.Status),
					resource.TestCheckResourceAttr(
						"openstack_images_image_access_accept_v2.image_access_accept_1", "status", "rejected"),
				),
			},
		},
	})
}

func testAccCheckImagesImageAccessAcceptV2Destroy(ctx context.Context) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		config := testAccProvider.Meta().(*Config)

		imageClient, err := config.ImageV2Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack Image: %w", err)
		}

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "openstack_images_image_access_accept_v2" {
				continue
			}

			imageID, memberID, err := parsePairedIDs(rs.Primary.ID, "openstack_images_image_access_accept_v2")
			if err != nil {
				return err
			}

			_, err = members.Get(ctx, imageClient, imageID, memberID).Extract()
			if err == nil {
				return errors.New("Image membership still exists")
			}
		}

		return nil
	}
}

var testAccImagesImageAccessAcceptV2 = fmt.Sprintf(`
data "openstack_identity_auth_scope_v3" "scope" {
  name = "scope"
}

resource "openstack_images_image_v2" "image_1" {
  name   = "CirrOS-tf_1"
  image_source_url = "%[1]s"
  container_format = "bare"
  disk_format = "qcow2"
  visibility = "shared"

  timeouts {
    create = "10m"
  }
}

resource "openstack_images_image_access_v2" "image_access_1" {
  image_id  = openstack_images_image_v2.image_1.id
  member_id = data.openstack_identity_auth_scope_v3.scope.project_id
}
`, osImageSourceURL)

func testAccImagesImageAccessAcceptV2Basic() string {
	return fmt.Sprintf(`
%s

resource "openstack_images_image_access_accept_v2" "image_access_accept_1" {
  image_id  = openstack_images_image_access_v2.image_access_1.image_id
  status    = "accepted"
}
`, testAccImagesImageAccessAcceptV2)
}

func testAccImagesImageAccessAcceptV2Update() string {
	return fmt.Sprintf(`
%s

resource "openstack_images_image_access_accept_v2" "image_access_accept_1" {
  image_id  = openstack_images_image_access_v2.image_access_1.image_id
  status    = "rejected"
}
`, testAccImagesImageAccessAcceptV2)
}
