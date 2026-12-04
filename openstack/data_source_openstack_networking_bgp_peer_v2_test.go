package openstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccNetworkingV2BGPPeerDataSource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerBasic(),
			},
			{
				Config: testAccOpenStackNetworkingBGPPeerV2DataSourceBasic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingNetworkV2DataSourceID("data.openstack_networking_bgp_peer_v2.peer_acc"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "name", "peer_acc1"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "peer_ip", "127.0.0.1"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "remote_as", "65001"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "auth_type", "md5"),
				),
			},
		},
	})
}

func TestAccNetworkingV2BGPPeerDataSource_peerID(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-bgp-peer")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerID(name),
			},
			{
				Config: testAccOpenStackNetworkingBGPPeerV2DataSourceID(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingNetworkV2DataSourceID("data.openstack_networking_bgp_peer_v2.peer_acc"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "name", name),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "peer_ip", "127.0.0.2"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "remote_as", "65002"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "auth_type", "md5"),
				),
			},
		},
	})
}

func TestAccNetworkingV2BGPPeerDataSource_name(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-bgp-peer")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerName(name),
			},
			{
				Config: testAccOpenStackNetworkingBGPPeerV2DataSourceName(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkingNetworkV2DataSourceID("data.openstack_networking_bgp_peer_v2.peer_acc"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "name", name),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "peer_ip", "127.0.0.2"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "remote_as", "65002"),
					resource.TestCheckResourceAttr("data.openstack_networking_bgp_peer_v2.peer_acc", "auth_type", "md5"),
				),
			},
		},
	})
}

const testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer1 = `
resource "openstack_networking_bgp_peer_v2" "peer_acc1" {
  name = "peer_acc1"
  peer_ip = "127.0.0.1"
  remote_as = 65001
  auth_type = "md5"
  password = "secret"
}`

func testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer2(name string) string {
	return fmt.Sprintf(`
resource "openstack_networking_bgp_peer_v2" "peer_acc2" {
  name = "%[1]s"
  peer_ip = "127.0.0.2"
  remote_as = 65002
  auth_type = "md5"
  password = "secret"
}`, name)
}

func testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerBasic() string {
	return testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer1
}

func testAccOpenStackNetworkingBGPPeerV2DataSourceBasic() string {
	return fmt.Sprintf(`
%s

data "openstack_networking_bgp_peer_v2" "peer_acc" {
}
`, testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer1)
}

func testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerID(name string) string {
	return fmt.Sprintf(`
%s

%s`, testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer1,
		testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer2(name))
}

func testAccOpenStackNetworkingBGPPeerV2DataSourceID(name string) string {
	return fmt.Sprintf(`
%s

%s

data "openstack_networking_bgp_peer_v2" "peer_acc" {
  peer_id = resource.openstack_networking_bgp_peer_v2.peer_acc2.id
}
`, testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer1,
		testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer2(name))
}

func testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerName(name string) string {
	return fmt.Sprintf(`
%s

%s`, testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer1,
		testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer2(name))
}

func testAccOpenStackNetworkingBGPPeerV2DataSourceName(name string) string {
	return fmt.Sprintf(`
%s

%s

data "openstack_networking_bgp_peer_v2" "peer_acc" {
  name = "%s"
}
`, testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer1,
		testAccOpenStackNetworkingBGPPeerV2DataSourceBGPPeerPeer2(name), name)
}
