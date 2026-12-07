package openstack

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/users"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccComputeV2KeypairDataSource_basic(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-kp")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckComputeV2KeypairDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccComputeV2KeypairDataSourceBasic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2KeypairDataSourceID("data.openstack_compute_keypair_v2.kp"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_keypair_v2.kp", "name", name),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_keypair_v2.kp", "fingerprint", "78:a9:d0:f9:af:a8:1b:ca:bb:9f:65:88:47:af:1d:a9"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_keypair_v2.kp", "public_key", "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDAjpC1hwiOCCmKEWxJ4qzTTsJbKzndLo1BCz5PcwtUnflmU+gHJtWMZKpuEGVi29h0A/+ydKek1O18k10Ff+4tyFjiHDQAT9+OfgWf7+b1yK+qDip3X1C0UPMbwHlTfSGWLGZquwhvEFx9k3h/M+VtMvwR1lJ9LUyTAImnNjWG7TAIPmui30HvM2UiFEmqkr4ijq45MyX2+fLIePLRIFuu1p4whjHAQYufqyno3BS48icQb4p6iVEZPo4AE2o9oIyQvj2mx4dk5Y8CgSETOZTYDOR3rU2fZTRDRgPJDH9FWvQjF5tA0p3d9CoWWd2s6GKKbfoUIi8R/Db1BSPJwkqB jrp-hp-pc"),
				),
			},
		},
	})
}

func TestAccComputeV2KeypairDataSourceOtherUser(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-kp")

	var user users.User

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckComputeV2KeypairDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccComputeV2KeypairDataSourceOtherUser(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2KeypairDataSourceID("data.openstack_compute_keypair_v2.kp"),
					testAccCheckIdentityV3UserExists(t.Context(), "openstack_identity_user_v3.user_1", &user),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_keypair_v2.kp", "name", "the-key-name"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_keypair_v2.kp", "fingerprint", "78:a9:d0:f9:af:a8:1b:ca:bb:9f:65:88:47:af:1d:a9"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_keypair_v2.kp", "public_key", "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDAjpC1hwiOCCmKEWxJ4qzTTsJbKzndLo1BCz5PcwtUnflmU+gHJtWMZKpuEGVi29h0A/+ydKek1O18k10Ff+4tyFjiHDQAT9+OfgWf7+b1yK+qDip3X1C0UPMbwHlTfSGWLGZquwhvEFx9k3h/M+VtMvwR1lJ9LUyTAImnNjWG7TAIPmui30HvM2UiFEmqkr4ijq45MyX2+fLIePLRIFuu1p4whjHAQYufqyno3BS48icQb4p6iVEZPo4AE2o9oIyQvj2mx4dk5Y8CgSETOZTYDOR3rU2fZTRDRgPJDH9FWvQjF5tA0p3d9CoWWd2s6GKKbfoUIi8R/Db1BSPJwkqB jrp-hp-pc"),
					resource.TestCheckResourceAttrPtr(
						"data.openstack_compute_keypair_v2.kp", "user_id", &user.ID),
				),
			},
		},
	})
}

func testAccCheckComputeV2KeypairDataSourceID(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Can't find keypair data source: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("Keypair data source ID not set")
		}

		return nil
	}
}

func testAccComputeV2KeypairDataSourceBasic(name string) string {
	return fmt.Sprintf(`
resource "openstack_compute_keypair_v2" "kp" {
  name = "%[1]s"
  public_key = "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDAjpC1hwiOCCmKEWxJ4qzTTsJbKzndLo1BCz5PcwtUnflmU+gHJtWMZKpuEGVi29h0A/+ydKek1O18k10Ff+4tyFjiHDQAT9+OfgWf7+b1yK+qDip3X1C0UPMbwHlTfSGWLGZquwhvEFx9k3h/M+VtMvwR1lJ9LUyTAImnNjWG7TAIPmui30HvM2UiFEmqkr4ijq45MyX2+fLIePLRIFuu1p4whjHAQYufqyno3BS48icQb4p6iVEZPo4AE2o9oIyQvj2mx4dk5Y8CgSETOZTYDOR3rU2fZTRDRgPJDH9FWvQjF5tA0p3d9CoWWd2s6GKKbfoUIi8R/Db1BSPJwkqB jrp-hp-pc"
}

data "openstack_compute_keypair_v2" "kp" {
  name = openstack_compute_keypair_v2.kp.name
}
`, name)
}

func testAccComputeV2KeypairDataSourceOtherUser(name string) string {
	return fmt.Sprintf(`
resource "openstack_identity_project_v3" "project_1" {
  name = "%[1]s"
}
	
resource "openstack_identity_user_v3" "user_1" {
  name = "%[1]s-user"
  default_project_id = openstack_identity_project_v3.project_1.id
}
  
resource "openstack_compute_keypair_v2" "kp" {
  name = "the-key-name"
  public_key = "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDAjpC1hwiOCCmKEWxJ4qzTTsJbKzndLo1BCz5PcwtUnflmU+gHJtWMZKpuEGVi29h0A/+ydKek1O18k10Ff+4tyFjiHDQAT9+OfgWf7+b1yK+qDip3X1C0UPMbwHlTfSGWLGZquwhvEFx9k3h/M+VtMvwR1lJ9LUyTAImnNjWG7TAIPmui30HvM2UiFEmqkr4ijq45MyX2+fLIePLRIFuu1p4whjHAQYufqyno3BS48icQb4p6iVEZPo4AE2o9oIyQvj2mx4dk5Y8CgSETOZTYDOR3rU2fZTRDRgPJDH9FWvQjF5tA0p3d9CoWWd2s6GKKbfoUIi8R/Db1BSPJwkqB jrp-hp-pc"
  user_id = openstack_identity_user_v3.user_1.id
}
data "openstack_compute_keypair_v2" "kp" {
  name = openstack_compute_keypair_v2.kp.name
  user_id = openstack_identity_user_v3.user_1.id
}
`, name)
}
