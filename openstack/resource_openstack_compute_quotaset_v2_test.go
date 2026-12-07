package openstack

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/quotasets"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/projects"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccComputeQuotasetV2_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-quotaset")

	var (
		project  projects.Project
		quotaset quotasets.QuotaSet
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckIdentityV3ProjectDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccComputeQuotasetV2Basic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIdentityV3ProjectExists(t.Context(), "openstack_identity_project_v3.project_1", &project),
					testAccCheckComputeQuotasetV2Exists(t.Context(), "openstack_compute_quotaset_v2.quotaset_1", &quotaset),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "fixed_ips", "2"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "floating_ips", "2"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_file_content_bytes", "2"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_file_path_bytes", "1"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_files", "2"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "key_pairs", "1"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "metadata_items", "1"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "ram", "2"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "security_group_rules", "2"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "security_groups", "2"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "cores", "1"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "instances", "2"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "server_groups", "1"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "server_group_members", "1"),
				),
			},
			{
				ResourceName:      "openstack_compute_quotaset_v2.quotaset_1",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccComputeQuotasetV2Update1(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIdentityV3ProjectExists(t.Context(), "openstack_identity_project_v3.project_1", &project),
					testAccCheckComputeQuotasetV2Exists(t.Context(), "openstack_compute_quotaset_v2.quotaset_1", &quotaset),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "fixed_ips", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "floating_ips", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_file_content_bytes", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_file_path_bytes", "3"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_files", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "key_pairs", "3"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "metadata_items", "3"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "ram", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "security_group_rules", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "security_groups", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "cores", "3"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "instances", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "server_groups", "3"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "server_group_members", "3"),
				),
			},
			{
				Config: testAccComputeQuotasetV2Update2(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIdentityV3ProjectExists(t.Context(), "openstack_identity_project_v3.project_1", &project),
					testAccCheckComputeQuotasetV2Exists(t.Context(), "openstack_compute_quotaset_v2.quotaset_1", &quotaset),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "fixed_ips", "5"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "floating_ips", "5"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_file_content_bytes", "5"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_file_path_bytes", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "injected_files", "5"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "key_pairs", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "metadata_items", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "ram", "5"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "security_group_rules", "5"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "security_groups", "5"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "cores", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "instances", "5"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "server_groups", "4"),
					resource.TestCheckResourceAttr(
						"openstack_compute_quotaset_v2.quotaset_1", "server_group_members", "4"),
				),
			},
		},
	})
}

func testAccCheckComputeQuotasetV2Exists(ctx context.Context, n string, quotaset *quotasets.QuotaSet) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("No ID is set")
		}

		config := testAccProvider.Meta().(*Config)

		computeClient, err := config.ComputeV2Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack compute client: %w", err)
		}

		projectID := strings.Split(rs.Primary.ID, "/")[0]

		found, err := quotasets.Get(ctx, computeClient, projectID).Extract()
		if err != nil {
			return err
		}

		if found.ID != projectID {
			return errors.New("Quotaset not found")
		}

		*quotaset = *found

		return nil
	}
}

func testAccComputeQuotasetV2Basic(name string) string {
	return fmt.Sprintf(`
resource "openstack_identity_project_v3" "project_1" {
  name = "%[1]s"
}

resource "openstack_compute_quotaset_v2" "quotaset_1" {
  project_id                  = openstack_identity_project_v3.project_1.id
  fixed_ips                   = 2
  floating_ips                = 2
  injected_file_content_bytes = 2
  injected_file_path_bytes    = 1
  injected_files              = 2
  key_pairs                   = 1
  metadata_items              = 1
  ram                         = 2
  security_group_rules        = 2
  security_groups             = 2
  cores                       = 1
  instances                   = 2
  server_groups               = 1
  server_group_members        = 1
}
`, name)
}

func testAccComputeQuotasetV2Update1(name string) string {
	return fmt.Sprintf(`
resource "openstack_identity_project_v3" "project_1" {
  name = "%[1]s"
}

resource "openstack_compute_quotaset_v2" "quotaset_1" {
  project_id           = openstack_identity_project_v3.project_1.id
  fixed_ips                   = 4
  floating_ips                = 4
  injected_file_content_bytes = 4
  injected_file_path_bytes    = 3
  injected_files              = 4
  key_pairs                   = 3
  metadata_items              = 3
  ram                         = 4
  security_group_rules        = 4
  security_groups             = 4
  cores                       = 3
  instances                   = 4
  server_groups               = 3
  server_group_members        = 3
}
`, name)
}

func testAccComputeQuotasetV2Update2(name string) string {
	return fmt.Sprintf(`
resource "openstack_identity_project_v3" "project_1" {
  name = "%[1]s"
}

resource "openstack_compute_quotaset_v2" "quotaset_1" {
  project_id           = openstack_identity_project_v3.project_1.id
  fixed_ips                   = 5
  floating_ips                = 5
  injected_file_content_bytes = 5
  injected_file_path_bytes    = 4
  injected_files              = 5
  key_pairs                   = 4
  metadata_items              = 4
  ram                         = 5
  security_group_rules        = 5
  security_groups             = 5
  cores                       = 4
  instances                   = 5
  server_groups               = 4
  server_group_members        = 4
}
`, name)
}
