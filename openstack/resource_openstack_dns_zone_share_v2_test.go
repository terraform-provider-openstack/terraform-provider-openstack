package openstack

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/dns/v2/zones"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccDNSV2ZoneShare_basic(t *testing.T) {
	zoneName := fmt.Sprintf("ACPTTEST%s.com.", acctest.RandString(5))
	targetProjectName := "ACPTTEST-Target-" + acctest.RandString(5)

	var zone zones.Zone

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckAdminOnly(t)
			testAccPreCheckDNS(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckDNSZoneShareV2Destroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccResourceDNSZoneShareV2Config(zoneName, targetProjectName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDNSZoneShareV2Exists(t.Context(), "openstack_dns_zone_share_v2.share"),
					resource.TestCheckResourceAttr("openstack_dns_zone_v2.zone", "name", zoneName),
					resource.TestCheckResourceAttrPair("openstack_dns_zone_share_v2.share", "target_project_id", "openstack_identity_project_v3.target", "id"),

					testAccCheckDNSV2ZoneExists(t.Context(), "openstack_dns_zone_v2.zone", &zone),
					resource.TestCheckResourceAttrPtr("data.openstack_dns_zone_share_v2.zone_only", "zone_id", &zone.ID),

					resource.TestCheckResourceAttrPtr("data.openstack_dns_zone_share_v2.zone_and_project_id", "zone_id", &zone.ID),
					resource.TestCheckResourceAttrPair("data.openstack_dns_zone_share_v2.zone_and_project_id", "project_id", "openstack_dns_zone_v2.zone", "project_id"),

					resource.TestCheckResourceAttrPtr("data.openstack_dns_zone_share_v2.zone_project_id_and_target", "zone_id", &zone.ID),
					resource.TestCheckResourceAttrPair("data.openstack_dns_zone_share_v2.zone_project_id_and_target", "project_id", "openstack_dns_zone_v2.zone", "project_id"),
					resource.TestCheckResourceAttrPair("data.openstack_dns_zone_share_v2.zone_project_id_and_target", "target_project_id", "openstack_identity_project_v3.target", "id"),
				),
			},
			{
				ResourceName:      "openstack_dns_zone_share_v2.share",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAcckDNSZoneShareV2ImportID("openstack_dns_zone_v2.zone", "openstack_dns_zone_share_v2.share"),
			},
			{
				ResourceName:      "openstack_dns_zone_share_v2.share",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAcckDNSZoneShareProjectV2ImportID("openstack_dns_zone_v2.zone", "openstack_dns_zone_share_v2.share", "openstack_identity_project_v3.target"),
			},
		},
	})
}

func testAccCheckDNSZoneShareV2Exists(ctx context.Context, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("DNS zone share resource not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("DNS zone share resource has no ID set")
		}

		config := testAccProvider.Meta().(*Config)

		dnsClient, err := config.DNSV2Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating DNS client: %w", err)
		}

		zoneID := rs.Primary.Attributes["zone_id"]
		shareID := rs.Primary.ID
		dnsClient.MoreHeaders = map[string]string{
			headerAuthSudoTenantID: rs.Primary.Attributes["project_id"],
		}

		_, err = zones.GetShare(ctx, dnsClient, zoneID, shareID).Extract()
		if err != nil {
			return fmt.Errorf("Error getting DNS zone share: %w", err)
		}

		return nil
	}
}

func testAccCheckDNSZoneShareV2Destroy(ctx context.Context) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		config := testAccProvider.Meta().(*Config)

		dnsClient, err := config.DNSV2Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating DNS client: %w", err)
		}

		for _, rs := range s.RootModule().Resources {
			// Skip data sources and resources with no zone_id.
			if rs.Type == "data.openstack_dns_zone_share_v2" || rs.Primary.Attributes["zone_id"] == "" {
				continue
			}

			zoneID := rs.Primary.Attributes["zone_id"]
			shareID := rs.Primary.ID
			dnsClient.MoreHeaders = map[string]string{
				headerAuthSudoTenantID: rs.Primary.Attributes["project_id"],
			}

			_, err = zones.GetShare(ctx, dnsClient, zoneID, shareID).Extract()
			if err == nil {
				return fmt.Errorf("DNS zone share still exists: %s", shareID)
			}

			return nil
		}

		return nil
	}
}

func testAccResourceDNSZoneShareV2Config(zoneName, targetProjectName string) string {
	return fmt.Sprintf(`
resource "openstack_dns_zone_v2" "zone" {
  name  = "%s"
  email = "admin@example.com"
  ttl   = 3000
  type  = "PRIMARY"
}

resource "openstack_identity_project_v3" "target" {
  name        = "%s"
  description = "The target project with which we share the zone"
}

resource "openstack_dns_zone_share_v2" "share" {
  zone_id           = openstack_dns_zone_v2.zone.id
  target_project_id = openstack_identity_project_v3.target.id
}

data "openstack_dns_zone_share_v2" "zone_only" {
  zone_id  = openstack_dns_zone_v2.zone.id
  share_id = openstack_dns_zone_share_v2.share.id
}

data "openstack_dns_zone_share_v2" "zone_and_project_id" {
  zone_id    = openstack_dns_zone_v2.zone.id
  project_id = openstack_dns_zone_v2.zone.project_id

  share_id = openstack_dns_zone_share_v2.share.id
}

data "openstack_dns_zone_share_v2" "zone_project_id_and_target" {
  zone_id           = openstack_dns_zone_v2.zone.id
  project_id        = openstack_dns_zone_v2.zone.project_id
  target_project_id = openstack_identity_project_v3.target.id

  share_id = openstack_dns_zone_share_v2.share.id
}
`, zoneName, targetProjectName)
}

func testAcckDNSZoneShareV2ImportID(zoneResource, shareResource string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		zone, ok := s.RootModule().Resources[zoneResource]
		if !ok {
			return "", fmt.Errorf("DNS zone not found: %s", zoneResource)
		}

		share, ok := s.RootModule().Resources[shareResource]
		if !ok {
			return "", fmt.Errorf("DNS zone share not found: %s", shareResource)
		}

		return fmt.Sprintf("%s/%s", zone.Primary.ID, share.Primary.ID), nil
	}
}

func testAcckDNSZoneShareProjectV2ImportID(zoneResource, shareResource, projectResource string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		zone, ok := s.RootModule().Resources[zoneResource]
		if !ok {
			return "", fmt.Errorf("DNS zone not found: %s", zoneResource)
		}

		share, ok := s.RootModule().Resources[shareResource]
		if !ok {
			return "", fmt.Errorf("DNS zone share not found: %s", shareResource)
		}

		project, ok := s.RootModule().Resources[projectResource]
		if !ok {
			return "", fmt.Errorf("Project not found: %s", projectResource)
		}

		return fmt.Sprintf("%s/%s/%s", zone.Primary.ID, share.Primary.ID, project.Primary.ID), nil
	}
}
