package openstack

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccNetworkingV2QoSPolicyDataSource_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-qos")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccNetworkingV2QoSPolicyDataSource(name),
			},
			{
				Config: testAccOpenStackNetworkingQoSPolicyV2DataSourceBasic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingQoSPolicyV2DataSourceID("data.openstack_networking_qos_policy_v2.qos_policy_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_qos_policy_v2.qos_policy_1", "name", name),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_qos_policy_v2.qos_policy_1", "description", "terraform qos policy acceptance test"),
				),
			},
		},
	})
}

func TestAccNetworkingV2QoSPolicyDataSource_description(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-qos")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccNetworkingV2QoSPolicyDataSource(name),
			},
			{
				Config: testAccOpenStackNetworkingQoSPolicyV2DataSourceDescription(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingQoSPolicyV2DataSourceID("data.openstack_networking_qos_policy_v2.qos_policy_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_qos_policy_v2.qos_policy_1", "name", name),
					resource.TestCheckResourceAttr(
						"data.openstack_networking_qos_policy_v2.qos_policy_1", "description", "terraform qos policy acceptance test"),
				),
			},
		},
	})
}

func testAccCheckNetworkingQoSPolicyV2DataSourceID(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Can't find QoS policy data source: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("QoS policy data source ID not set")
		}

		return nil
	}
}

func testAccNetworkingV2QoSPolicyDataSource(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_qos_policy_v2" "qos_policy_1" {
  name        = "%[1]s"
  description = "terraform qos policy acceptance test"
}
`, name)
}

func testAccOpenStackNetworkingQoSPolicyV2DataSourceBasic(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_qos_policy_v2" "qos_policy_1" {
  name = openstack_networking_qos_policy_v2.qos_policy_1.name
}
`, testAccNetworkingV2QoSPolicyDataSource(name))
}

func testAccOpenStackNetworkingQoSPolicyV2DataSourceDescription(name string) string {
	return fmt.Sprintf(`
%s

data "openstack_networking_qos_policy_v2" "qos_policy_1" {
  description = openstack_networking_qos_policy_v2.qos_policy_1.description
}
`, testAccNetworkingV2QoSPolicyDataSource(name))
}
