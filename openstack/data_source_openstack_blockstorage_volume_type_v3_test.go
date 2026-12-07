package openstack

import (
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/blockstorage/v3/volumetypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccBlockStorageV3VolumeTypeDataSource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccBlockStorageV3VolumeTypeDataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_1", "name", "volume_type_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_1", "description", "volume_type_1"),
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_1", "is_public", "false"),
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_1", "extra_specs.spec1", "foo"),
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_2", "name", "volume_type_2"),
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_2", "description", "volume_type_2"),
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_2", "is_public", "true"),
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_2", "extra_specs.spec3", "foo"),
					resource.TestCheckResourceAttr(
						"data.openstack_blockstorage_volume_type_v3.vt_ds_3", "name", "volume_type_2"),
				),
			},
		},
	})
}

const testAccBlockStorageV3VolumeTypeDataSource = `
resource "openstack_blockstorage_volume_type_v3" "volume_type_1" {
  name = "volume_type_1"
  description = "volume_type_1"
  is_public = false
  extra_specs = {
    spec1 = "foo"
    spec2 = "bar"
  }

}

resource "openstack_blockstorage_volume_type_v3" "volume_type_2" {
  name = "volume_type_2"
  description = "volume_type_2"
  is_public = true
  extra_specs = {
    spec3 = "foo"
    spec4 = "bar"
  }

}

data "openstack_blockstorage_volume_type_v3" "vt_ds_1" {
  name = openstack_blockstorage_volume_type_v3.volume_type_1.name
  is_public = false
  extra_specs = {
    spec1 = "foo"
    spec2 = "bar"
  }
}

data "openstack_blockstorage_volume_type_v3" "vt_ds_2" {
  is_public = openstack_blockstorage_volume_type_v3.volume_type_2.is_public
  extra_specs = {
    spec4 = "bar"
  }
}

data "openstack_blockstorage_volume_type_v3" "vt_ds_3" {
  description = openstack_blockstorage_volume_type_v3.volume_type_2.description
}
`

func TestUnitFilterBlockStorageVolumeTypesV3(t *testing.T) {
	volumeTypes := []volumetypes.VolumeType{
		{ID: "1", Name: "ssd", Description: "fast", ExtraSpecs: map[string]string{"tier": "gold", "replica": "3"}},
		{ID: "2", Name: "ssd-small", Description: "fast", ExtraSpecs: map[string]string{"tier": "silver"}},
		{ID: "3", Name: "hdd", Description: "slow"},
	}

	ids := func(vts []volumetypes.VolumeType) []string {
		out := make([]string, 0, len(vts))
		for _, vt := range vts {
			out = append(out, vt.ID)
		}

		return out
	}

	cases := map[string]struct {
		name, description string
		extraSpecs        map[string]any
		expected          []string
	}{
		"no filters":           {expected: []string{"1", "2", "3"}},
		"exact name only":      {name: "ssd", expected: []string{"1"}},
		"description":          {description: "fast", expected: []string{"1", "2"}},
		"extra specs subset":   {extraSpecs: map[string]any{"tier": "gold"}, expected: []string{"1"}},
		"extra spec missing":   {extraSpecs: map[string]any{"tier": "bronze"}, expected: []string{}},
		"combined filters":     {description: "fast", extraSpecs: map[string]any{"tier": "silver"}, expected: []string{"2"}},
		"no extra specs on vt": {name: "hdd", extraSpecs: map[string]any{"tier": "gold"}, expected: []string{}},
	}

	for name, tc := range cases {
		actual := ids(filterBlockStorageVolumeTypesV3(volumeTypes, tc.name, tc.description, tc.extraSpecs))
		assert.Equal(t, tc.expected, actual, name)
	}
}
