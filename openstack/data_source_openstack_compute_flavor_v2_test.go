package openstack

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

func TestUnitComputeV2FlavorDataSourceVisibility(t *testing.T) {
	// Simulate Nova returning all accessible flavors regardless of is_public.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/flavors/detail":
			_, _ = fmt.Fprint(w, `{"flavors":[
				{"id":"1","name":"public","os-flavor-access:is_public":true},
				{"id":"2","name":"private","os-flavor-access:is_public":false}
			]}`)
		case "/flavors/1":
			_, _ = fmt.Fprint(w, `{"flavor":{"id":"1","name":"public","os-flavor-access:is_public":true}}`)
		case "/flavors/1/os-extra_specs", "/flavors/2/os-extra_specs":
			_, _ = fmt.Fprint(w, `{"extra_specs":{}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	config := &Config{}
	config.OsClient = &gophercloud.ProviderClient{
		EndpointLocator: func(gophercloud.EndpointOpts) (string, error) {
			return server.URL + "/", nil
		},
	}

	tests := []struct {
		name    string
		attrs   map[string]string
		wantID  string
		wantErr string
	}{
		{"public", map[string]string{"is_public": "true"}, "1", ""},
		{"private", map[string]string{"is_public": "false"}, "2", ""},
		{"omitted", map[string]string{}, "", "more than one result"},
		{"name mismatch", map[string]string{"name": "public", "is_public": "false"}, "", "no results"},
		{"ID mismatch", map[string]string{"flavor_id": "1", "is_public": "false"}, "", "no results"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := dataSourceComputeFlavorV2()
			state := &sdkterraform.InstanceState{Attributes: tt.attrs}
			raw, err := state.AttrsAsObjectValue(source.CoreConfigSchema().ImpliedType())
			require.NoError(t, err)

			state.RawConfig = raw
			d := source.Data(state)
			diags := source.ReadContext(t.Context(), d, config)

			if tt.wantErr != "" {
				require.True(t, diags.HasError())
				require.Contains(t, diags[0].Summary, tt.wantErr)

				return
			}

			require.Empty(t, diags)
			require.Equal(t, tt.wantID, d.Id())
		})
	}
}

func TestAccComputeV2FlavorDataSource_basic(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccComputeV2FlavorDataSourceBasic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2FlavorDataSourceID("data.openstack_compute_flavor_v2.flavor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "name", "m1.acctest"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "ram", "512"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "disk", "10"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "vcpus", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "is_public", "true"),
				),
			},
		},
	})
}

func TestAccComputeV2FlavorDataSource_testQueries(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckNonAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccComputeV2FlavorDataSourceQueryDisk,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2FlavorDataSourceID("data.openstack_compute_flavor_v2.flavor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "name", "m1.resize"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "ram", "512"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "disk", "11"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "vcpus", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "is_public", "true"),
				),
			},
			{
				Config: testAccComputeV2FlavorDataSourceQueryMinDisk,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2FlavorDataSourceID("data.openstack_compute_flavor_v2.flavor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "name", "m1.acctest"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "ram", "512"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "disk", "10"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "vcpus", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "is_public", "true"),
				),
			},
			{
				Config: testAccComputeV2FlavorDataSourceQueryMinRAM,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2FlavorDataSourceID("data.openstack_compute_flavor_v2.flavor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "name", "m1.acctest"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "ram", "512"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "disk", "10"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "vcpus", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "is_public", "true"),
				),
			},
			{
				Config: testAccComputeV2FlavorDataSourceQueryVCPUs,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2FlavorDataSourceID("data.openstack_compute_flavor_v2.flavor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "name", "m1.acctest"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "ram", "512"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "disk", "10"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "vcpus", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "is_public", "true"),
				),
			},
		},
	})
}

func TestAccComputeV2FlavorDataSource_extraSpecs(t *testing.T) {
	flavorName := acctest.RandomWithPrefix("tf-acc-flavor")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccComputeV2FlavorExtraSpecs1(flavorName),
			},
			{
				Config: testAccComputeV2FlavorDataSourceExtraSpecs(flavorName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2FlavorDataSourceID("data.openstack_compute_flavor_v2.flavor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "name", flavorName),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "extra_specs.%", "2"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "extra_specs.hw:cpu_policy", "CPU-POLICY"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "extra_specs.hw:cpu_thread_policy", "CPU-THREAD-POLICY"),
				),
			},
		},
	})
}

func TestAccComputeV2FlavorDataSource_flavorID(t *testing.T) {
	flavorName := acctest.RandomWithPrefix("tf-acc-flavor")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccComputeV2FlavorExtraSpecs1(flavorName),
			},
			{
				Config: testAccComputeV2FlavorDataSourceFlavorID(flavorName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2FlavorDataSourceID("data.openstack_compute_flavor_v2.flavor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "name", flavorName),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "extra_specs.%", "2"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "extra_specs.hw:cpu_policy", "CPU-POLICY"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "extra_specs.hw:cpu_thread_policy", "CPU-THREAD-POLICY"),
				),
			},
		},
	})
}

func testAccCheckComputeV2FlavorDataSourceID(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Can't find flavor data source: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("Flavor data source ID not set")
		}

		return nil
	}
}

const testAccComputeV2FlavorDataSourceBasic = `
data "openstack_compute_flavor_v2" "flavor_1" {
  name = "m1.acctest"
}
`

const testAccComputeV2FlavorDataSourceQueryDisk = `
data "openstack_compute_flavor_v2" "flavor_1" {
  disk = 11
}
`

const testAccComputeV2FlavorDataSourceQueryMinDisk = `
data "openstack_compute_flavor_v2" "flavor_1" {
  name = "m1.acctest"
  min_disk = 10
}
`

const testAccComputeV2FlavorDataSourceQueryMinRAM = `
data "openstack_compute_flavor_v2" "flavor_1" {
  name = "m1.acctest"
  min_ram = 512
}
`

const testAccComputeV2FlavorDataSourceQueryVCPUs = `
data "openstack_compute_flavor_v2" "flavor_1" {
  name = "m1.acctest"
  vcpus = 1
}
`

func testAccComputeV2FlavorDataSourceExtraSpecs(flavorName string) string {
	flavorResource := testAccComputeV2FlavorExtraSpecs1(flavorName)

	return fmt.Sprintf(`
          %s

          data "openstack_compute_flavor_v2" "flavor_1" {
            name = openstack_compute_flavor_v2.flavor_1.name
          }
          `, flavorResource)
}

func testAccComputeV2FlavorDataSourceFlavorID(flavorName string) string {
	flavorResource := testAccComputeV2FlavorExtraSpecs1(flavorName)

	return fmt.Sprintf(`
          %s

          data "openstack_compute_flavor_v2" "flavor_1" {
            flavor_id = openstack_compute_flavor_v2.flavor_1.id
          }
          `, flavorResource)
}

func TestAccComputeV2FlavorDataSource_queryDiskZero(t *testing.T) {
	flavorName := acctest.RandomWithPrefix("tf-acc-flavor")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccComputeV2FlavorDataSourceZeroDisk(flavorName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckComputeV2FlavorDataSourceID("data.openstack_compute_flavor_v2.flavor_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "name", flavorName),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "ram", "512"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "vcpus", "1"),
					resource.TestCheckResourceAttr(
						"data.openstack_compute_flavor_v2.flavor_1", "disk", "0"),
				),
			},
		},
	})
}

func testAccComputeV2FlavorDataSourceZeroDisk(flavorName string) string {
	return fmt.Sprintf(`
resource "openstack_compute_flavor_v2" "flavor_1" {
  name      = "%s"
  ram       = 512
  vcpus     = 1
  disk      = 0
  is_public = true
}

data "openstack_compute_flavor_v2" "flavor_1" {
  vcpus = openstack_compute_flavor_v2.flavor_1.vcpus
  ram   = 512
  disk  = 0
}
`, flavorName)
}
