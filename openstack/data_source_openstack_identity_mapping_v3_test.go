package openstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccIdentityV3MappingDataSource_basic(t *testing.T) {
	mappingID := acctest.RandomWithPrefix("tf-acc-mapping")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckIdentityV3MappingDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccIdentityV3MappingDataSourceBasic(mappingID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.openstack_identity_mapping_v3.mapping_1", "mapping_id", mappingID),
					resource.TestCheckResourceAttrPair(
						"data.openstack_identity_mapping_v3.mapping_1", "id",
						"openstack_identity_mapping_v3.mapping_1", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.openstack_identity_mapping_v3.mapping_1", "rules",
						"openstack_identity_mapping_v3.mapping_1", "rules",
					),
				),
			},
		},
	})
}

func testAccIdentityV3MappingDataSourceBasic(mappingID string) string {
	return fmt.Sprintf(`
resource "openstack_identity_mapping_v3" "mapping_1" {
  mapping_id = "%s"
  rules = jsonencode([
    {
      local = [
        {
          user = {
            name = "{0}"
          }
        },
        {
          group = {
            name = "federated"
            domain = {
              id = "default"
            }
          }
        }
      ]
      remote = [
        {
          type = "REMOTE_USER"
        },
        {
          type       = "HTTP_OIDC_GROUPS"
          not_any_of = ["guests"]
        }
      ]
    }
  ])
}

data "openstack_identity_mapping_v3" "mapping_1" {
  mapping_id = openstack_identity_mapping_v3.mapping_1.mapping_id
}
`, mappingID)
}
