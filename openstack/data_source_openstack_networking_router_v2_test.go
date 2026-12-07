package openstack

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccNetworkingV2RouterDataSource_name(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-router")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingRouterV2DataSourceRouter(name),
			},
			{
				Config: testAccOpenStackNetworkingRouterV2DataSourceName(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingRouterV2DataSourceID("data.openstack_networking_router_v2.router"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_networking_router_v2.router", "name"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_networking_router_v2.router", "description"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_networking_router_v2.router", "admin_state_up"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_networking_router_v2.router", "status"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_router_v2.router", "flavor_id", osNetworkFlavorID),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_router_v2.router", "tags.#", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_router_v2.router", "all_tags.#", "2"),
				),
			},
		},
	})
}

func testAccCheckNetworkingRouterV2DataSourceID(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Can't find router data source: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("Router data source ID not set")
		}

		return nil
	}
}

func testAccOpenStackNetworkingRouterV2DataSourceRouter(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_router_v2" "router" {
  name           = "%s"
  description    = "description"
  admin_state_up = "true"
  flavor_id      = "%s"
  tags = [
    "foo",
    "bar",
  ]
}
`, name, osNetworkFlavorID)
}

func testAccOpenStackNetworkingRouterV2DataSourceName(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_router_v2" "router" {
  name           = openstack_networking_router_v2.router.name
  description    = "description"
  admin_state_up = "true"
  flavor_id      = "%s"
  tags = [
    "foo",
  ]
}
`, testAccOpenStackNetworkingRouterV2DataSourceRouter(name), osNetworkFlavorID)
}
