package openstack

import (
	"context"

	"github.com/gophercloud/gophercloud/v2/openstack/blockstorage/v3/volumetypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceBlockStorageVolumeTypeV3() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceBlockStorageVolumeTypeV3Read,

		Schema: map[string]*schema.Schema{
			"region": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},

			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},

			"description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},

			"is_public": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},

			"extra_specs": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},

			"qos_specs_id": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"public_access": {
				Type:     schema.TypeBool,
				Computed: true,
			},
		},
	}
}

func dataSourceBlockStorageVolumeTypeV3Read(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	client, err := config.BlockStorageV3Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack block storage client: %s", err)
	}

	// Name and description are passed to Cinder as list filters
	// (gophercloud v2.10.0+). Cinder may ignore filters that its
	// resource_filters configuration does not allow, so the results are
	// still filtered exactly below.
	listOpts := volumetypes.ListOpts{
		Name:        d.Get("name").(string),
		Description: d.Get("description").(string),
		IsPublic:    volumetypes.VisibilityDefault,
	}

	// A plain GetOk cannot tell `is_public = false` from an unset value.
	if v, ok := getOkExists(d, "is_public"); ok {
		if v.(bool) {
			listOpts.IsPublic = volumetypes.VisibilityPublic
		} else {
			listOpts.IsPublic = volumetypes.VisibilityPrivate
		}
	}

	allPages, err := volumetypes.List(client, listOpts).AllPages(ctx)
	if err != nil {
		return diag.Errorf("Unable to query openstack_blockstorage_volume_type_v3: %s", err)
	}

	var allVolumeTypes []volumetypes.VolumeType

	err = volumetypes.ExtractVolumeTypesInto(allPages, &allVolumeTypes)
	if err != nil {
		return diag.Errorf("Unable to retrieve openstack_blockstorage_volume_type_v3: %s", err)
	}

	allVolumeTypes = filterBlockStorageVolumeTypesV3(allVolumeTypes,
		listOpts.Name, listOpts.Description, d.Get("extra_specs").(map[string]any))

	if len(allVolumeTypes) > 1 {
		return diag.Errorf("Your openstack_blockstorage_volume_type_v3 query returned multiple results")
	}

	if len(allVolumeTypes) < 1 {
		return diag.Errorf("Your openstack_blockstorage_volume_type_v3 query returned no results")
	}

	dataSourceBlockStorageVolumeTypeV3Attributes(d, allVolumeTypes[0])
	d.Set("region", GetRegion(d, config))

	return nil
}

// filterBlockStorageVolumeTypesV3 keeps the volume types that exactly match
// the given name and description (when set) and that have all the given
// extra specs. Cinder cannot filter by extra specs through gophercloud, so
// that filter is always applied here.
func filterBlockStorageVolumeTypesV3(volumeTypes []volumetypes.VolumeType, name, description string, extraSpecs map[string]any) []volumetypes.VolumeType {
	filtered := make([]volumetypes.VolumeType, 0, len(volumeTypes))

	for _, vt := range volumeTypes {
		if name != "" && vt.Name != name {
			continue
		}

		if description != "" && vt.Description != description {
			continue
		}

		match := true

		for k, v := range extraSpecs {
			if vtVal, ok := vt.ExtraSpecs[k]; !ok || vtVal != v.(string) {
				match = false

				break
			}
		}

		if match {
			filtered = append(filtered, vt)
		}
	}

	return filtered
}

func dataSourceBlockStorageVolumeTypeV3Attributes(d *schema.ResourceData, volumetype volumetypes.VolumeType) {
	d.SetId(volumetype.ID)
	d.Set("name", volumetype.Name)
	d.Set("description", volumetype.Description)
	d.Set("is_public", volumetype.IsPublic)
	d.Set("qos_specs_id", volumetype.QosSpecID)
	d.Set("public_access", volumetype.PublicAccess)

	if volumetype.ExtraSpecs != nil {
		d.Set("extra_specs", volumetype.ExtraSpecs)
	} else {
		d.Set("extra_specs", map[string]string{})
	}
}
