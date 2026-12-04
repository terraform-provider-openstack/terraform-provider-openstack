package openstack

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccNetworkingV2SubnetPoolDataSourceBasic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-subnetpool")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingSubnetPoolV2DataSourceSubnetPool(name),
			},
			{
				Config: testAccOpenStackNetworkingSubnetPoolV2DataSourceBasic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSubnetPoolV2DataSourceID("data.openstack_networking_subnetpool_v2.subnetpool_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_subnetpool_v2.subnetpool_1", "name", name),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_subnetpool_v2.subnetpool_1", "all_tags.#", "2"),
				),
			},
		},
	})
}

func TestAccNetworkingV2SubnetPoolDataSourceTestQueries(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-subnetpool")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingSubnetPoolV2DataSourceSubnetPool(name),
			},
			{
				Config: testAccOpenStackNetworkingSubnetPoolV2DataSourceDefaultQuota(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSubnetPoolV2DataSourceID("data.openstack_networking_subnetpool_v2.subnetpool_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_subnetpool_v2.subnetpool_1", "all_tags.#", "2"),
				),
			},
			{
				Config: testAccOpenStackNetworkingSubnetPoolV2DataSourcePrefixLengths(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSubnetPoolV2DataSourceID("data.openstack_networking_subnetpool_v2.subnetpool_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_subnetpool_v2.subnetpool_1", "tags.#", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_subnetpool_v2.subnetpool_1", "all_tags.#", "2"),
				),
			},
			{
				Config: testAccOpenStackNetworkingSubnetPoolV2DataSourceDescription(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSubnetPoolV2DataSourceID("data.openstack_networking_subnetpool_v2.subnetpool_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_subnetpool_v2.subnetpool_1", "tags.#", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_subnetpool_v2.subnetpool_1", "all_tags.#", "2"),
				),
			},
		},
	})
}

func testAccCheckNetworkingSubnetPoolV2DataSourceID(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Can't find subnetpool data source: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("Subnetpool data source ID not set")
		}

		return nil
	}
}

func testAccOpenStackNetworkingSubnetPoolV2DataSourceSubnetPool(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_subnetpool_v2" "subnetpool_1" {
  name = "%[1]s"
  description = "terraform subnetpool acceptance test"

  prefixes = ["10.10.0.0/16", "10.11.11.0/24"]

  default_quota = 4

  default_prefixlen = 25
  min_prefixlen = 24
  max_prefixlen = 30

  tags = [
    "foo",
    "bar",
  ]
}
`, name)
}

func testAccOpenStackNetworkingSubnetPoolV2DataSourceBasic(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_subnetpool_v2" "subnetpool_1" {
  name = openstack_networking_subnetpool_v2.subnetpool_1.name
}
`, testAccOpenStackNetworkingSubnetPoolV2DataSourceSubnetPool(name))
}

func testAccOpenStackNetworkingSubnetPoolV2DataSourceDefaultQuota(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_subnetpool_v2" "subnetpool_1" {
  default_quota = 4
}
`, testAccOpenStackNetworkingSubnetPoolV2DataSourceSubnetPool(name))
}

func testAccOpenStackNetworkingSubnetPoolV2DataSourcePrefixLengths(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_subnetpool_v2" "subnetpool_1" {
  default_prefixlen = 25
  min_prefixlen = 24
  max_prefixlen = 30
  tags = [
    "foo",
  ]
}
`, testAccOpenStackNetworkingSubnetPoolV2DataSourceSubnetPool(name))
}

func testAccOpenStackNetworkingSubnetPoolV2DataSourceDescription(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_subnetpool_v2" "subnetpool_1" {
  description = openstack_networking_subnetpool_v2.subnetpool_1.description
  tags = [
    "bar",
  ]
}
`, testAccOpenStackNetworkingSubnetPoolV2DataSourceSubnetPool(name))
}
