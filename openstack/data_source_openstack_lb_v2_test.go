package openstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccLBV2DataSources_basic covers the load balancer, listener, pool,
// member and monitor data sources against a single load balancer, so the
// test boots one amphora instead of one per data source.
func TestAccLBV2DataSources_basic(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
			testAccPreCheckLB(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceLbV2ConfigBasic,
				Check: resource.ComposeTestCheckFunc(
					// openstack_lb_loadbalancer_v2
					resource.TestCheckResourceAttr(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "name", "loadbalancer_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "description", "loadbalancer_1 description"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "tags.#", "3"),
					resource.TestCheckTypeSetElemAttr(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "tags.*", "tag1"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "vip_subnet_id"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "vip_port_id"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "vip_network_id"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "pools.#", "1"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "pools.0.id"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "listeners.#", "1"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_loadbalancer_v2.lb_ds", "listeners.0.id"),

					// openstack_lb_listener_v2
					resource.TestCheckResourceAttr(
						"data.openstack_lb_listener_v2.ls_ds", "name", "listener_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_listener_v2.ls_ds", "description", "listener_1 description"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_listener_v2.ls_ds", "tags.#", "3"),
					resource.TestCheckTypeSetElemAttr(
						"data.openstack_lb_listener_v2.ls_ds", "tags.*", "tag1"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_listener_v2.ls_ds", "provisioning_status"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_listener_v2.ls_ds", "operating_status"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_listener_v2.ls_ds", "protocol", "HTTP"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_listener_v2.ls_ds", "protocol_port", "80"),
					resource.TestCheckResourceAttrPair(
						"data.openstack_lb_listener_v2.ls_ds", "loadbalancers.0.id",
						"openstack_lb_loadbalancer_v2.loadbalancer_1", "id"),

					// openstack_lb_pool_v2
					resource.TestCheckResourceAttr(
						"data.openstack_lb_pool_v2.pool_ds", "name", "pool_1"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_pool_v2.pool_ds", "provisioning_status"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_pool_v2.pool_ds", "operating_status"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_pool_v2.pool_ds", "listeners.#", "1"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_pool_v2.pool_ds", "listeners.0.id"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_pool_v2.pool_ds", "members.#", "2"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_pool_v2.pool_ds", "members.0.id"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_pool_v2.pool_ds", "healthmonitor_id"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_pool_v2.pool_ds", "protocol", "HTTP"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_pool_v2.pool_ds", "lb_method", "ROUND_ROBIN"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_pool_v2.pool_ds", "tags.#", "3"),
					resource.TestCheckTypeSetElemAttr(
						"data.openstack_lb_pool_v2.pool_ds", "tags.*", "tag1"),

					// openstack_lb_member_v2
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_1", "name", "member_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_2", "name", "member_2"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_member_v2.mb_ds_2", "member_id"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_1", "tags.#", "3"),
					resource.TestCheckTypeSetElemAttr(
						"data.openstack_lb_member_v2.mb_ds_1", "tags.*", "tag1"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_1", "monitor_address", "192.168.199.73"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_1", "monitor_port", "8181"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_2", "monitor_address", ""),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_2", "monitor_port", "0"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_1", "protocol_port", "8080"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_2", "protocol_port", "9090"),

					// openstack_lb_monitor_v2
					resource.TestCheckResourceAttr(
						"data.openstack_lb_monitor_v2.monitor_ds_1", "name", "monitor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_monitor_v2.monitor_ds_1", "pools.#", "1"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_monitor_v2.monitor_ds_1", "pools.0.id"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_monitor_v2.monitor_ds_2", "name", "monitor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_monitor_v2.monitor_ds_2", "type", "HTTP"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_monitor_v2.monitor_ds_2", "http_method", "GET"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_monitor_v2.monitor_ds_2", "expected_codes", "200-205"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_monitor_v2.monitor_ds_2", "url_path", "/host"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_monitor_v2.monitor_ds_2", "pools.#", "1"),
					resource.TestCheckResourceAttrSet(
						"data.openstack_lb_monitor_v2.monitor_ds_2", "pools.0.id"),
				),
			},
			{
				// Look members up by a name that several members share.
				Config: testAccDataSourceLBV2MemberManifestUpdate1(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_3", "name", "member_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_4", "name", "member_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_3", "tags.#", "2"),
					resource.TestCheckTypeSetElemAttr(
						"data.openstack_lb_member_v2.mb_ds_3", "tags.*", "tag11"),
					resource.TestCheckResourceAttr(
						"data.openstack_lb_member_v2.mb_ds_4", "tags.#", "2"),
					resource.TestCheckTypeSetElemAttr(
						"data.openstack_lb_member_v2.mb_ds_4", "tags.*", "tag13"),
				),
			},
		},
	})
}

const testAccDataSourceLbV2ConfigBasic = `
resource "openstack_networking_network_v2" "network_1" {
  name           = "network_1"
  admin_state_up = "true"
}

resource "openstack_networking_subnet_v2" "subnet_1" {
  name       = "subnet_1"
  cidr       = "192.168.199.0/24"
  ip_version = 4
  network_id = openstack_networking_network_v2.network_1.id
}

resource "openstack_lb_loadbalancer_v2" "loadbalancer_1" {
  name                  = "loadbalancer_1"
  description           = "loadbalancer_1 description"
  loadbalancer_provider = "octavia"
  vip_subnet_id         = openstack_networking_subnet_v2.subnet_1.id
  tags = [
    "tag1",
    "tag2",
    "tag3",
  ]

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}

resource "openstack_lb_listener_v2" "listener_1" {
  name            = "listener_1"
  description     = "listener_1 description"
  protocol        = "HTTP"
  protocol_port   = 80
  loadbalancer_id = openstack_lb_loadbalancer_v2.loadbalancer_1.id
  tags = [
    "tag1",
    "tag2",
    "tag3",
  ]
}

resource "openstack_lb_pool_v2" "pool_1" {
  name        = "pool_1"
  protocol    = "HTTP"
  lb_method   = "ROUND_ROBIN"
  listener_id = openstack_lb_listener_v2.listener_1.id
  tags = [
    "tag1",
    "tag2",
    "tag3",
  ]
}

resource "openstack_lb_member_v2" "member_1" {
  pool_id         = openstack_lb_pool_v2.pool_1.id
  name            = "member_1"
  address         = "192.168.199.13"
  protocol_port   = 8080
  monitor_address = "192.168.199.73"
  monitor_port    = 8181
  tags = [
    "tag1",
    "tag2",
    "tag3",
  ]
}

resource "openstack_lb_member_v2" "member_2" {
  pool_id       = openstack_lb_pool_v2.pool_1.id
  name          = "member_2"
  address       = "192.168.199.23"
  protocol_port = 9090
  subnet_id     = openstack_networking_subnet_v2.subnet_1.id
}

resource "openstack_lb_monitor_v2" "monitor_1" {
  pool_id          = openstack_lb_pool_v2.pool_1.id
  name             = "monitor_1"
  delay            = 20
  timeout          = 10
  max_retries      = 3
  max_retries_down = 7
  type             = "HTTP"
  url_path         = "/host"
  http_method      = "GET"
  expected_codes   = "200-205"
}

data "openstack_lb_loadbalancer_v2" "lb_ds" {
  loadbalancer_id = openstack_lb_loadbalancer_v2.loadbalancer_1.id
  description     = openstack_lb_loadbalancer_v2.loadbalancer_1.description
  vip_address     = openstack_lb_loadbalancer_v2.loadbalancer_1.vip_address
  depends_on      = [openstack_lb_pool_v2.pool_1]
  tags_any = [
    "tag1",
    "tag2",
  ]
  tags_not = [
    "incorrect_tag_1",
    "incorrect_tag_2",
  ]
  tags_not_any = [
    "incorrect_tag_3",
    "incorrect_tag_4",
  ]
}

data "openstack_lb_listener_v2" "ls_ds" {
  listener_id = openstack_lb_listener_v2.listener_1.id
  tags = [
    "tag1",
    "tag3",
  ]
}

data "openstack_lb_pool_v2" "pool_ds" {
  pool_id         = openstack_lb_pool_v2.pool_1.id
  protocol        = "HTTP"
  lb_method       = "ROUND_ROBIN"
  loadbalancer_id = openstack_lb_loadbalancer_v2.loadbalancer_1.id
  depends_on = [
    openstack_lb_member_v2.member_1,
    openstack_lb_member_v2.member_2,
    openstack_lb_monitor_v2.monitor_1,
  ]
  tags = [
    "tag1",
    "tag2",
    "tag3",
  ]
}

data "openstack_lb_member_v2" "mb_ds_1" {
  name    = openstack_lb_member_v2.member_1.name
  pool_id = openstack_lb_pool_v2.pool_1.id
  tags = [
    "tag1",
    "tag2",
    "tag3",
  ]
}

data "openstack_lb_member_v2" "mb_ds_2" {
  member_id = openstack_lb_member_v2.member_2.id
  pool_id   = openstack_lb_pool_v2.pool_1.id
}

data "openstack_lb_monitor_v2" "monitor_ds_1" {
  monitor_id = openstack_lb_monitor_v2.monitor_1.id
}

data "openstack_lb_monitor_v2" "monitor_ds_2" {
  name           = "monitor_1"
  pool_id        = openstack_lb_pool_v2.pool_1.id
  url_path       = "/host"
  type           = "HTTP"
  http_method    = "GET"
  expected_codes = "200-205"
  depends_on = [
    openstack_lb_monitor_v2.monitor_1,
  ]
}
`

func testAccDataSourceLBV2MemberManifestUpdate1() string {
	return fmt.Sprintf(`
%s
resource "openstack_lb_member_v2" "member_3" {
  pool_id         = openstack_lb_pool_v2.pool_1.id
  name            = "member_1"
  address         = "192.168.199.33"
  protocol_port   = 8080
  monitor_address = "192.168.199.93"
  monitor_port    = 8181
  tags = [
    "tag11",
    "tag12",
  ]
}

resource "openstack_lb_member_v2" "member_4" {
  pool_id       = openstack_lb_pool_v2.pool_1.id
  name          = "member_1"
  address       = "192.168.199.43"
  protocol_port = 9090
  subnet_id     = openstack_networking_subnet_v2.subnet_1.id
  tags = [
    "tag13",
    "tag14",
  ]
}

data "openstack_lb_member_v2" "mb_ds_3" {
  name    = openstack_lb_member_v2.member_3.name
  pool_id = openstack_lb_pool_v2.pool_1.id
  tags = [
    "tag11",
  ]
}

data "openstack_lb_member_v2" "mb_ds_4" {
  member_id = openstack_lb_member_v2.member_4.id
  pool_id   = openstack_lb_pool_v2.pool_1.id
  tags = [
    "tag13",
    "tag14",
  ]
}
`, testAccDataSourceLbV2ConfigBasic)
}
