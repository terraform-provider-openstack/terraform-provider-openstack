package openstack

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccNetworkingV2SecGroupDataSource_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-secgroup")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingSecGroupV2DataSourceGroup(name),
			},
			{
				Config: testAccOpenStackNetworkingSecGroupV2DataSourceBasic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSecGroupV2DataSourceID("data.openstack_networking_secgroup_v2.secgroup_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "name", name),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "description", "My neutron security group"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "tags.#", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "all_tags.#", "2"),
				),
			},
		},
	})
}

func TestAccNetworkingV2SecGroupDataSource_secGroupID(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-secgroup")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingSecGroupV2DataSourceGroup(name),
			},
			{
				Config: testAccOpenStackNetworkingSecGroupV2DataSourceSecGroupID(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSecGroupV2DataSourceID("data.openstack_networking_secgroup_v2.secgroup_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "name", name),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "tags.#", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "all_tags.#", "2"),
				),
			},
		},
	})
}

func TestAccNetworkingV2SecGroupDataSource_stateful(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-secgroup")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingSecGroupV2DataSourceStatefulNotSet(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSecGroupV2DataSourceID("data.openstack_networking_secgroup_v2.secgroup_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "stateful", "true"),
				),
			},
			{
				Config: testAccOpenStackNetworkingSecGroupV2DataSourceStatefulSetFalse(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSecGroupV2DataSourceID("data.openstack_networking_secgroup_v2.secgroup_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "stateful", "false"),
				),
			},
			{
				Config: testAccOpenStackNetworkingSecGroupV2DataSourceStatefulSetTrue(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingSecGroupV2DataSourceID("data.openstack_networking_secgroup_v2.secgroup_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_secgroup_v2.secgroup_1", "stateful", "false"),
				),
			},
		},
	})
}

func testAccCheckNetworkingSecGroupV2DataSourceID(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Can't find security group data source: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("Security group data source ID not set")
		}

		return nil
	}
}

func testAccOpenStackNetworkingSecGroupV2DataSourceGroup(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_secgroup_v2" "secgroup_1" {
  name        = "%[1]s"
  description = "My neutron security group"
  tags = [
    "foo",
    "bar",
  ]
}
`, name)
}

func testAccOpenStackNetworkingSecGroupV2DataSourceBasic(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_secgroup_v2" "secgroup_1" {
  name = openstack_networking_secgroup_v2.secgroup_1.name
  tags = [
    "bar",
  ]
}
`, testAccOpenStackNetworkingSecGroupV2DataSourceGroup(name))
}

func testAccOpenStackNetworkingSecGroupV2DataSourceSecGroupID(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_secgroup_v2" "secgroup_1" {
  secgroup_id = openstack_networking_secgroup_v2.secgroup_1.id
  tags = [
    "foo",
  ]
}
`, testAccOpenStackNetworkingSecGroupV2DataSourceGroup(name))
}

func testAccOpenStackNetworkingSecGroupV2DataSourceStatefulNotSet(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_secgroup_v2" "secgroup_1" {
  name        = "%[1]s"
  description = "My neutron security group"
}

data "openstack_networking_secgroup_v2" "secgroup_1" {
  name = openstack_networking_secgroup_v2.secgroup_1.name
}
`, name)
}

func testAccOpenStackNetworkingSecGroupV2DataSourceStatefulSetFalse(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_secgroup_v2" "secgroup_1" {
  name        = "%[1]s"
  description = "My neutron security group"
  stateful    = false
}

data "openstack_networking_secgroup_v2" "secgroup_1" {
  name     = openstack_networking_secgroup_v2.secgroup_1.name
  stateful = false
}
`, name)
}

func testAccOpenStackNetworkingSecGroupV2DataSourceStatefulSetTrue(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_secgroup_v2" "secgroup_1" {
  name        = "%[1]s-stateful"
  description = "My neutron security group"
  stateful    = true
}

resource "openstack_networking_secgroup_v2" "secgroup_2" {
  name        = "%[1]s-stateful"
  description = "My neutron security group"
  stateful    = false
}

data "openstack_networking_secgroup_v2" "secgroup_1" {
  name     = openstack_networking_secgroup_v2.secgroup_2.name
  description = openstack_networking_secgroup_v2.secgroup_1.description
  stateful = false
}
`, name)
}
