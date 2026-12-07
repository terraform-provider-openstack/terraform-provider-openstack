package openstack

import (
	"context"
	"fmt"
	"log"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/blockstorage/v3/volumetypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func expandBlockStorageVolumeTypeV3ExtraSpecs(raw map[string]any) volumetypes.ExtraSpecsOpts {
	extraSpecs := make(volumetypes.ExtraSpecsOpts, len(raw))
	for k, v := range raw {
		extraSpecs[k] = v.(string)
	}

	return extraSpecs
}

// blockStorageVolumeTypeV3EncryptionOpts is the request body for creating or
// updating an encryption spec. gophercloud's encryption opts always send
// cipher and key_size, so an unset value would reach Cinder as "" or 0, which
// Cinder stores as is. These opts send null instead. Sending null on update
// also clears a value that was removed from the configuration.
type blockStorageVolumeTypeV3EncryptionOpts struct {
	Provider        string
	Cipher          string
	KeySize         int
	ControlLocation string
}

func (opts blockStorageVolumeTypeV3EncryptionOpts) ToEncryptionCreateMap() (map[string]any, error) {
	return opts.toMap(), nil
}

func (opts blockStorageVolumeTypeV3EncryptionOpts) ToUpdateEncryptionMap() (map[string]any, error) {
	return opts.toMap(), nil
}

func (opts blockStorageVolumeTypeV3EncryptionOpts) toMap() map[string]any {
	enc := map[string]any{
		"provider":         opts.Provider,
		"control_location": opts.ControlLocation,
		"cipher":           nil,
		"key_size":         nil,
	}

	if opts.Cipher != "" {
		enc["cipher"] = opts.Cipher
	}

	if opts.KeySize != 0 {
		enc["key_size"] = opts.KeySize
	}

	return map[string]any{"encryption": enc}
}

func expandBlockStorageVolumeTypeV3Encryption(raw []any) blockStorageVolumeTypeV3EncryptionOpts {
	enc := raw[0].(map[string]any)

	return blockStorageVolumeTypeV3EncryptionOpts{
		Provider:        enc["provider"].(string),
		Cipher:          enc["cipher"].(string),
		KeySize:         enc["key_size"].(int),
		ControlLocation: enc["control_location"].(string),
	}
}

func flattenBlockStorageVolumeTypeV3Encryption(enc *volumetypes.GetEncryptionType) []map[string]any {
	// Cinder answers 200 with an empty body when the type has no encryption.
	if enc.EncryptionID == "" {
		return nil
	}

	return []map[string]any{
		{
			"provider":         enc.Provider,
			"cipher":           enc.Cipher,
			"key_size":         enc.KeySize,
			"control_location": enc.ControlLocation,
		},
	}
}

// updateBlockStorageVolumeTypeV3Encryption creates, updates or deletes the
// encryption spec to match the configuration. Update and delete need the
// encryption ID, which Cinder returns only from a get.
func updateBlockStorageVolumeTypeV3Encryption(ctx context.Context, client *gophercloud.ServiceClient, d *schema.ResourceData) error {
	oldRaw, newRaw := d.GetChange("encryption")
	oldEnc, newEnc := oldRaw.([]any), newRaw.([]any)

	switch {
	case len(oldEnc) == 0:
		createOpts := expandBlockStorageVolumeTypeV3Encryption(newEnc)

		log.Printf("[DEBUG] openstack_blockstorage_volume_type_v3 %s encryption create options: %#v", d.Id(), createOpts)

		if err := volumetypes.CreateEncryption(ctx, client, d.Id(), createOpts).Err; err != nil {
			return fmt.Errorf("Error creating encryption for openstack_blockstorage_volume_type_v3 %s: %w", d.Id(), err)
		}
	case len(newEnc) == 0:
		current, err := volumetypes.GetEncryption(ctx, client, d.Id()).Extract()
		if err != nil {
			return fmt.Errorf("Error getting encryption to delete for openstack_blockstorage_volume_type_v3 %s: %w", d.Id(), err)
		}

		log.Printf("[DEBUG] Deleting encryption %s from openstack_blockstorage_volume_type_v3 %s", current.EncryptionID, d.Id())

		if err := volumetypes.DeleteEncryption(ctx, client, d.Id(), current.EncryptionID).ExtractErr(); err != nil {
			return fmt.Errorf("Error deleting encryption for openstack_blockstorage_volume_type_v3 %s: %w", d.Id(), err)
		}
	default:
		current, err := volumetypes.GetEncryption(ctx, client, d.Id()).Extract()
		if err != nil {
			return fmt.Errorf("Error getting encryption to update for openstack_blockstorage_volume_type_v3 %s: %w", d.Id(), err)
		}

		updateOpts := expandBlockStorageVolumeTypeV3Encryption(newEnc)

		log.Printf("[DEBUG] openstack_blockstorage_volume_type_v3 %s encryption %s update options: %#v", d.Id(), current.EncryptionID, updateOpts)

		if err := volumetypes.UpdateEncryption(ctx, client, d.Id(), current.EncryptionID, updateOpts).Err; err != nil {
			return fmt.Errorf("Error updating encryption for openstack_blockstorage_volume_type_v3 %s: %w", d.Id(), err)
		}
	}

	return nil
}
