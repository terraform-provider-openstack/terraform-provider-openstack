package openstack

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/db/v1/configurations"
	"github.com/gophercloud/gophercloud/v2/openstack/db/v1/instances"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccDatabaseV1Instance_basic(t *testing.T) {
	var instance instances.Instance

	var configuration configurations.Config

	name := acctest.RandomWithPrefix("tf-acc-db")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
			testAccPreCheckDatabase(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckDatabaseV1InstanceDestroy(t.Context()),
			testAccCheckDatabaseV1ConfigurationDestroy(t.Context()),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccDatabaseV1InstanceBasic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseV1InstanceExists(t.Context(),
						"openstack_db_instance_v1.basic", &instance),
					resource.TestCheckResourceAttrPtr(
						"openstack_db_instance_v1.basic", "name", &instance.Name),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "volume_type", "lvmdriver-1"),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "user.0.name", "testuser"),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "user.0.password", "testpassword"),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "database.0.name", "testdb1"),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "database.0.charset", "utf8"),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "database.0.collate", "utf8_general_ci"),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "database.1.name", "testdb2"),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "database.1.charset", "utf8"),
					resource.TestCheckResourceAttr(
						"openstack_db_instance_v1.basic", "database.1.collate", "utf8_general_ci"),
					resource.TestCheckResourceAttrSet(
						"openstack_db_instance_v1.basic", "configuration_id"),
					testAccCheckDatabaseV1ConfigurationExists(t.Context(),
						"openstack_db_configuration_v1.basic", &configuration),
				),
			},
		},
	})
}

func TestAccDatabaseV1Instance_resizeFlavor(t *testing.T) {
	var instance instances.Instance

	var instanceID string

	name := acctest.RandomWithPrefix("tf-acc-db-resize")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
			testAccPreCheckDatabase(t)

			if osDBFlavorIDResize == "" {
				t.Skip("OS_DB_FLAVOR_ID_RESIZE must be set to resize a database instance flavor")
			}
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckDatabaseV1InstanceDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccDatabaseV1InstanceResizeFlavor(name, osDBFlavorID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseV1InstanceExists(t.Context(), "openstack_db_instance_v1.resize", &instance),
					testAccCheckDatabaseV1InstanceID("openstack_db_instance_v1.resize", &instanceID),
					testAccCheckDatabaseV1InstanceFlavor(&instance, osDBFlavorID),
					resource.TestCheckResourceAttr("openstack_db_instance_v1.resize", "flavor_id", osDBFlavorID),
				),
			},
			{
				Config: testAccDatabaseV1InstanceResizeFlavor(name, osDBFlavorIDResize),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("openstack_db_instance_v1.resize", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseV1InstanceExists(t.Context(), "openstack_db_instance_v1.resize", &instance),
					testAccCheckDatabaseV1InstanceID("openstack_db_instance_v1.resize", &instanceID),
					testAccCheckDatabaseV1InstanceFlavor(&instance, osDBFlavorIDResize),
					resource.TestCheckResourceAttr("openstack_db_instance_v1.resize", "flavor_id", osDBFlavorIDResize),
					resource.TestCheckResourceAttr("openstack_db_instance_v1.resize", "size", "10"),
				),
			},
		},
	})
}

func testAccCheckDatabaseV1InstanceID(name string, expectedID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("Not found: %s", name)
		}

		if *expectedID == "" {
			*expectedID = rs.Primary.ID

			return nil
		}

		if rs.Primary.ID != *expectedID {
			return fmt.Errorf("database instance was recreated: got ID %s, want %s", rs.Primary.ID, *expectedID)
		}

		return nil
	}
}

func testAccCheckDatabaseV1InstanceFlavor(instance *instances.Instance, flavorID string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if instance.Flavor.ID != flavorID {
			return fmt.Errorf("instance has flavor %s, expected %s", instance.Flavor.ID, flavorID)
		}

		return nil
	}
}

func testAccCheckDatabaseV1InstanceExists(ctx context.Context, n string, instance *instances.Instance) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("No ID is set")
		}

		config := testAccProvider.Meta().(*Config)

		databaseV1Client, err := config.DatabaseV1Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack compute client: %w", err)
		}

		found, err := instances.Get(ctx, databaseV1Client, rs.Primary.ID).Extract()
		if err != nil {
			return err
		}

		if found.ID != rs.Primary.ID {
			return errors.New("Instance not found")
		}

		*instance = *found

		return nil
	}
}

func testAccCheckDatabaseV1InstanceDestroy(ctx context.Context) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		config := testAccProvider.Meta().(*Config)

		databaseV1Client, err := config.DatabaseV1Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack compute client: %w", err)
		}

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "openstack_db_instance_v1" {
				continue
			}

			_, err := instances.Get(ctx, databaseV1Client, rs.Primary.ID).Extract()
			if err == nil {
				return errors.New("Instance still exists")
			}
		}

		return nil
	}
}

func testAccDatabaseV1InstanceBasic(name string) string {
	return fmt.Sprintf(`
resource "openstack_db_instance_v1" "basic" {
  name             = "%[5]s"
  flavor_id        = "%[4]s"
  configuration_id = openstack_db_configuration_v1.basic.id

  datastore {
    version = "%[1]s"
    type    = "%[2]s"
  }

  network {
    uuid = "%[3]s"
  }

  size = 10
  volume_type = "lvmdriver-1"

  database {
    name    = "testdb1"
    charset = "utf8"
    collate = "utf8_general_ci"
  }

  database {
    name    = "testdb2"
    charset = "utf8"
    collate = "utf8_general_ci"
  }

  user {
    name      = "testuser"
    password  = "testpassword"
    databases = ["testdb1"]
    host      = "%%"
  }

}

resource "openstack_db_configuration_v1" "basic" {
  name        = "%[5]s"
  description = "test"

  datastore {
    version = "%[1]s"
    type    = "%[2]s"
  }

  configuration {
    name  = "collation_server"
    value = "latin1_swedish_ci"
  }

  configuration {
    name  = "collation_database"
    value = "latin1_swedish_ci"
  }

  configuration {
    name  = "max_connections"
    value = 200
  }
}
`, osDBDatastoreVersion, osDBDatastoreType, osNetworkID, osDBFlavorID, name)
}

func testAccDatabaseV1InstanceResizeFlavor(name, flavorID string) string {
	return fmt.Sprintf(`
resource "openstack_db_instance_v1" "resize" {
  name      = "%[5]s"
  flavor_id = "%[4]s"

  datastore {
    version = "%[1]s"
    type    = "%[2]s"
  }

  network {
    uuid = "%[3]s"
  }

  size        = 10
  volume_type = "lvmdriver-1"

  database {
    name    = "testdb1"
    charset = "utf8"
    collate = "utf8_general_ci"
  }

  user {
    name      = "testuser"
    password  = "testpassword"
    databases = ["testdb1"]
    host      = "%%"
  }
}
`, osDBDatastoreVersion, osDBDatastoreType, osNetworkID, flavorID, name)
}
