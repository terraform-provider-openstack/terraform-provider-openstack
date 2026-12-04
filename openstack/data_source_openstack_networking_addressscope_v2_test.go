package openstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccNetworkingV2AddressScopeDataSource_name(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-addrscope")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingAddressScopeV2DataSourceAddressscope(name),
			},
			{
				Config: testAccOpenStackNetworkingAddressScopeV2DataSourceName(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingNetworkV2DataSourceID("data.openstack_networking_addressscope_v2.addressscope_1"),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "name", name),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "ip_version", "4"),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "shared", "false"),
				),
			},
		},
	})
}

func TestAccNetworkingV2AddressScopeDataSource_ipversion(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-addrscope")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingAddressScopeV2DataSourceAddressscope(name),
			},
			{
				Config: testAccOpenStackNetworkingAddressScopeV2DataSourceIPVersion(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingNetworkV2DataSourceID("data.openstack_networking_addressscope_v2.addressscope_1"),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "name", name),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "ip_version", "4"),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "shared", "false"),
				),
			},
		},
	})
}

func TestAccNetworkingV2AddressScopeDataSource_shared(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-addrscope")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingAddressScopeV2DataSourceAddressscope(name),
			},
			{
				Config: testAccOpenStackNetworkingAddressScopeV2DataSourceShared(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingNetworkV2DataSourceID("data.openstack_networking_addressscope_v2.addressscope_1"),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "name", name),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "ip_version", "4"),
					resource.TestCheckResourceAttr("openstack_networking_addressscope_v2.addressscope_1", "shared", "false"),
				),
			},
		},
	})
}

func testAccOpenStackNetworkingAddressScopeV2DataSourceAddressscope(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_addressscope_v2" "addressscope_1" {
  name       = "%[1]s"
  ip_version = 4
  shared     = false
}`, name)
}

func testAccOpenStackNetworkingAddressScopeV2DataSourceName(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_addressscope_v2" "addressscope_1" {
  name = openstack_networking_addressscope_v2.addressscope_1.name
}
`, testAccOpenStackNetworkingAddressScopeV2DataSourceAddressscope(name))
}

func testAccOpenStackNetworkingAddressScopeV2DataSourceIPVersion(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_addressscope_v2" "addressscope_1" {
  ip_version = openstack_networking_addressscope_v2.addressscope_1.ip_version
}
`, testAccOpenStackNetworkingAddressScopeV2DataSourceAddressscope(name))
}

func testAccOpenStackNetworkingAddressScopeV2DataSourceShared(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_addressscope_v2" "addressscope_1" {
  shared = openstack_networking_addressscope_v2.addressscope_1.shared
}
`, testAccOpenStackNetworkingAddressScopeV2DataSourceAddressscope(name))
}
