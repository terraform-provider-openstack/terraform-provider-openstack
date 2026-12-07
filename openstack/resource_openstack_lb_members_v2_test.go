package openstack

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/loadbalancer/v2/pools"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func testAccCheckLBV2MembersComputeHash(members *[]pools.Member, weight int, address string, idx *int) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		membersResource := resourceMembersV2().Schema["member"].Elem.(*schema.Resource)
		f := schema.HashResource(membersResource)

		for _, m := range flattenLBMembersV2(*members) {
			if m["address"] == address && m["weight"] == weight {
				*idx = f(m)

				break
			}
		}

		return nil
	}
}

func TestAccLBV2Members_basic(t *testing.T) {
	var members []pools.Member

	var idx1 int

	var idx2 int

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
			testAccPreCheckLB(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckLBV2MembersDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: TestAccLbV2MembersConfigBasic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLBV2MembersExists(t.Context(), "openstack_lb_members_v2.members_1", &members),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.#", "2"),
					testAccCheckLBV2MembersComputeHash(&members, 0, "192.168.199.110", &idx1),
					testAccCheckLBV2MembersComputeHash(&members, 1, "192.168.199.111", &idx2),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.weight", "0"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.weight", "1"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.backup", "false"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.backup", "true"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.monitor_address", "192.168.199.110"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.monitor_address", "192.168.199.111"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.monitor_port", "8088"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.monitor_port", "8088"),
				),
			},
			{
				ResourceName:      "openstack_lb_members_v2.members_1",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: TestAccLbV2MembersConfigUpdate,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLBV2MembersExists(t.Context(), "openstack_lb_members_v2.members_1", &members),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.#", "2"),
					testAccCheckLBV2MembersComputeHash(&members, 10, "192.168.199.110", &idx1),
					testAccCheckLBV2MembersComputeHash(&members, 15, "192.168.199.111", &idx2),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.weight", "10"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.weight", "15"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.backup", "true"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.backup", "false"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.monitor_address", "192.168.199.10"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.monitor_address", "192.168.199.11"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.monitor_port", "8080"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.monitor_port", "8080"),
				),
			},
			{
				Config: TestAccLbV2MembersConfigUnsetSubnet,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLBV2MembersExists(t.Context(), "openstack_lb_members_v2.members_1", &members),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.#", "2"),
					testAccCheckLBV2MembersComputeHash(&members, 10, "192.168.199.110", &idx1),
					testAccCheckLBV2MembersComputeHash(&members, 15, "192.168.199.111", &idx2),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.weight", "10"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.weight", "15"),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.0.subnet_id", ""),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.1.subnet_id", ""),
				),
			},
			{
				Config: TestAccLbV2MembersConfigDeleteMembers,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLBV2MembersExists(t.Context(), "openstack_lb_members_v2.members_1", &members),
					resource.TestCheckResourceAttr("openstack_lb_members_v2.members_1", "member.#", "0"),
				),
			},
		},
	})
}

func testAccCheckLBV2MembersDestroy(ctx context.Context) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		config := testAccProvider.Meta().(*Config)

		lbClient, err := config.LoadBalancerV2Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack load balancing client: %w", err)
		}

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "openstack_lb_members_v2" {
				continue
			}

			poolID := rs.Primary.Attributes["pool_id"]

			allPages, err := pools.ListMembers(lbClient, poolID, pools.ListMembersOpts{}).AllPages(ctx)
			if err != nil {
				if gophercloud.ResponseCodeIs(err, http.StatusNotFound) {
					return nil
				}

				return fmt.Errorf("Error getting openstack_lb_members_v2: %w", err)
			}

			members, err := pools.ExtractMembers(allPages)
			if err != nil {
				return fmt.Errorf("Unable to retrieve openstack_lb_members_v2: %w", err)
			}

			if len(members) > 0 {
				return fmt.Errorf("Members still exist: %s", rs.Primary.ID)
			}
		}

		return nil
	}
}

func testAccCheckLBV2MembersExists(ctx context.Context, n string, members *[]pools.Member) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("No ID is set")
		}

		config := testAccProvider.Meta().(*Config)

		lbClient, err := config.LoadBalancerV2Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack load balancing client: %w", err)
		}

		poolID := rs.Primary.Attributes["pool_id"]

		allPages, err := pools.ListMembers(lbClient, poolID, pools.ListMembersOpts{}).AllPages(ctx)
		if err != nil {
			return fmt.Errorf("Error getting openstack_lb_members_v2: %w", err)
		}

		found, err := pools.ExtractMembers(allPages)
		if err != nil {
			return fmt.Errorf("Unable to retrieve openstack_lb_members_v2: %w", err)
		}

		*members = found

		return nil
	}
}

const TestAccLbV2MembersConfigBasic = `
resource "openstack_networking_network_v2" "network_1" {
  name = "network_1"
  admin_state_up = "true"
}

resource "openstack_networking_subnet_v2" "subnet_1" {
  name = "subnet_1"
  network_id = openstack_networking_network_v2.network_1.id
  cidr = "192.168.199.0/24"
  ip_version = 4
}

resource "openstack_lb_loadbalancer_v2" "loadbalancer_1" {
  name = "loadbalancer_1"
  vip_subnet_id = openstack_networking_subnet_v2.subnet_1.id
  vip_address = "192.168.199.10"
}

resource "openstack_lb_listener_v2" "listener_1" {
  name = "listener_1"
  protocol = "HTTP"
  protocol_port = 8080
  loadbalancer_id = openstack_lb_loadbalancer_v2.loadbalancer_1.id
}

resource "openstack_lb_pool_v2" "pool_1" {
  name = "pool_1"
  protocol = "HTTP"
  lb_method = "ROUND_ROBIN"
  listener_id = openstack_lb_listener_v2.listener_1.id
}

resource "openstack_lb_members_v2" "members_1" {
  pool_id = openstack_lb_pool_v2.pool_1.id

  member {
    address = "192.168.199.110"
    protocol_port = 8080
    monitor_address = "192.168.199.110"
    monitor_port = 8088
    subnet_id = openstack_networking_subnet_v2.subnet_1.id
    weight = 0
  }

  member {
    address = "192.168.199.111"
    protocol_port = 8080
    monitor_address = "192.168.199.111"
    monitor_port = 8088
    subnet_id = openstack_networking_subnet_v2.subnet_1.id
    backup = true
  }

  timeouts {
    create = "10m"
    update = "10m"
    delete = "10m"
  }
}
`

const TestAccLbV2MembersConfigUpdate = `
resource "openstack_networking_network_v2" "network_1" {
  name = "network_1"
  admin_state_up = "true"
}

resource "openstack_networking_subnet_v2" "subnet_1" {
  name = "subnet_1"
  cidr = "192.168.199.0/24"
  ip_version = 4
  network_id = openstack_networking_network_v2.network_1.id
}

resource "openstack_lb_loadbalancer_v2" "loadbalancer_1" {
  name = "loadbalancer_1"
  vip_subnet_id = openstack_networking_subnet_v2.subnet_1.id
}

resource "openstack_lb_listener_v2" "listener_1" {
  name = "listener_1"
  protocol = "HTTP"
  protocol_port = 8080
  loadbalancer_id = openstack_lb_loadbalancer_v2.loadbalancer_1.id
}

resource "openstack_lb_pool_v2" "pool_1" {
  name = "pool_1"
  protocol = "HTTP"
  lb_method = "ROUND_ROBIN"
  listener_id = openstack_lb_listener_v2.listener_1.id
}

resource "openstack_lb_members_v2" "members_1" {
  pool_id = openstack_lb_pool_v2.pool_1.id

  member {
    address = "192.168.199.110"
    protocol_port = 8080
    monitor_address = "192.168.199.10"
    monitor_port = 8080
    weight = 10
    admin_state_up = "true"
    subnet_id = openstack_networking_subnet_v2.subnet_1.id
	backup = true
}

  member {
    address = "192.168.199.111"
    protocol_port = 8080
    monitor_address = "192.168.199.11"
    monitor_port = 8080
    weight = 15
    admin_state_up = "true"
    subnet_id = openstack_networking_subnet_v2.subnet_1.id
    backup = false
  }

  timeouts {
    create = "10m"
    update = "10m"
    delete = "10m"
  }
}
`

const TestAccLbV2MembersConfigUnsetSubnet = `
resource "openstack_networking_network_v2" "network_1" {
  name = "network_1"
  admin_state_up = "true"
}

resource "openstack_networking_subnet_v2" "subnet_1" {
  name = "subnet_1"
  cidr = "192.168.199.0/24"
  ip_version = 4
  network_id = openstack_networking_network_v2.network_1.id
}

resource "openstack_lb_loadbalancer_v2" "loadbalancer_1" {
  name = "loadbalancer_1"
  vip_subnet_id = openstack_networking_subnet_v2.subnet_1.id
}

resource "openstack_lb_listener_v2" "listener_1" {
  name = "listener_1"
  protocol = "HTTP"
  protocol_port = 8080
  loadbalancer_id = openstack_lb_loadbalancer_v2.loadbalancer_1.id
}

resource "openstack_lb_pool_v2" "pool_1" {
  name = "pool_1"
  protocol = "HTTP"
  lb_method = "ROUND_ROBIN"
  listener_id = openstack_lb_listener_v2.listener_1.id
}

resource "openstack_lb_members_v2" "members_1" {
  pool_id = openstack_lb_pool_v2.pool_1.id

  member {
    address = "192.168.199.110"
    protocol_port = 8080
    weight = 10
    admin_state_up = "true"
  }

  member {
    address = "192.168.199.111"
    protocol_port = 8080
    weight = 15
    admin_state_up = "true"
  }

  timeouts {
    create = "10m"
    update = "10m"
    delete = "10m"
  }
}
`

const TestAccLbV2MembersConfigDeleteMembers = `
resource "openstack_networking_network_v2" "network_1" {
  name = "network_1"
  admin_state_up = "true"
}

resource "openstack_networking_subnet_v2" "subnet_1" {
  name = "subnet_1"
  cidr = "192.168.199.0/24"
  ip_version = 4
  network_id = openstack_networking_network_v2.network_1.id
}

resource "openstack_lb_loadbalancer_v2" "loadbalancer_1" {
  name = "loadbalancer_1"
  vip_subnet_id = openstack_networking_subnet_v2.subnet_1.id
}

resource "openstack_lb_listener_v2" "listener_1" {
  name = "listener_1"
  protocol = "HTTP"
  protocol_port = 8080
  loadbalancer_id = openstack_lb_loadbalancer_v2.loadbalancer_1.id
}

resource "openstack_lb_pool_v2" "pool_1" {
  name = "pool_1"
  protocol = "HTTP"
  lb_method = "ROUND_ROBIN"
  listener_id = openstack_lb_listener_v2.listener_1.id
}

resource "openstack_lb_members_v2" "members_1" {
  pool_id = openstack_lb_pool_v2.pool_1.id

  timeouts {
    create = "10m"
    update = "10m"
    delete = "10m"
  }
}
`
