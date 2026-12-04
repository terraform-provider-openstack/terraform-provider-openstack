package openstack

import (
	"fmt"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/projects"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccLBQuotaV2_basic(t *testing.T) {
	var project projects.Project

	projectName := "ACPTTEST-" + acctest.RandString(5)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckLB(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckIdentityV3ProjectDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccLBQuotaV2Basic(projectName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIdentityV3ProjectExists(t.Context(), "openstack_identity_project_v3.project_1", &project),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "loadbalancer", "1"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "listener", "2"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "member", "3"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "pool", "4"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "health_monitor", "5"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "l7_rule", "40"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "l7_policy", "41"),
				),
			},
			{
				ResourceName:      "openstack_lb_quota_v2.quota_1",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLBQuotaV2Update1(projectName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIdentityV3ProjectExists(t.Context(), "openstack_identity_project_v3.project_1", &project),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "loadbalancer", "6"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "listener", "7"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "member", "8"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "pool", "9"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "health_monitor", "10"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "l7_rule", "42"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "l7_policy", "43"),
				),
			},
			{
				Config: testAccLBQuotaV2Update2(projectName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIdentityV3ProjectExists(t.Context(), "openstack_identity_project_v3.project_1", &project),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "loadbalancer", "11"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "listener", "12"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "member", "13"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "pool", "14"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "health_monitor", "15"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "l7_rule", "-1"),
					resource.TestCheckResourceAttr(
						"openstack_lb_quota_v2.quota_1", "l7_policy", "-1"),
				),
			},
		},
	})
}

func testAccLBQuotaV2Basic(name string) string {
	return fmt.Sprintf(`
resource "openstack_identity_project_v3" "project_1" {
  name = "%s"
}

resource "openstack_lb_quota_v2" "quota_1" {
  project_id          = openstack_identity_project_v3.project_1.id
  loadbalancer        = 1
  listener            = 2
  member              = 3
  pool                = 4
  health_monitor      = 5
  l7_rule             = 40
  l7_policy           = 41
}
`, name)
}

func testAccLBQuotaV2Update1(name string) string {
	return fmt.Sprintf(`
resource "openstack_identity_project_v3" "project_1" {
  name = "%s"
}

resource "openstack_lb_quota_v2" "quota_1" {
  project_id          = openstack_identity_project_v3.project_1.id
  loadbalancer        = 6
  listener            = 7
  member              = 8
  pool                = 9
  health_monitor      = 10
  l7_rule             = 42
  l7_policy           = 43
}
`, name)
}

func testAccLBQuotaV2Update2(name string) string {
	return fmt.Sprintf(`
resource "openstack_identity_project_v3" "project_1" {
  name = "%s"
}

resource "openstack_lb_quota_v2" "quota_1" {
  project_id          = openstack_identity_project_v3.project_1.id
  loadbalancer        = 11
  listener            = 12
  member              = 13
  pool                = 14
  health_monitor      = 15
  l7_rule             = -1
  l7_policy           = -1
}
`, name)
}
