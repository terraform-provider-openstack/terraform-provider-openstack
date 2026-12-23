package openstack

import (
	"context"
	"log"
	"time"

	"github.com/gophercloud/gophercloud/v2/openstack/db/v1/databases"
	"github.com/gophercloud/gophercloud/v2/openstack/db/v1/instances"
	"github.com/gophercloud/gophercloud/v2/openstack/db/v1/users"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceDatabaseInstanceV1() *schema.Resource {
	resource := &schema.Resource{
		CreateContext: resourceDatabaseInstanceV1Create,
		ReadContext:   resourceDatabaseInstanceV1Read,
		DeleteContext: resourceDatabaseInstanceV1Delete,
		UpdateContext: resourceDatabaseInstanceUpdate,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"region": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},

			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},

			"flavor_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				DefaultFunc: schema.EnvDefaultFunc("OS_FLAVOR_ID", nil),
			},

			"size": {
				Type:         schema.TypeInt,
				Required:     true,
				RequiredWith: []string{"volume_type"},
				ValidateFunc: validation.IntAtLeast(1),
			},

			"volume_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"datastore": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"version": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
					},
				},
			},

			"network": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"uuid": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"port": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"fixed_ip_v4": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"fixed_ip_v6": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},

			"database": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"charset": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"collate": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},

			"user": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"password": {
							Type:      schema.TypeString,
							Optional:  true,
							ForceNew:  true,
							Sensitive: true,
						},
						"host": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"databases": {
							Type:     schema.TypeSet,
							Optional: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},

			"configuration_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: false,
				ForceNew: false,
			},

			"addresses": {
				Type:     schema.TypeList,
				Optional: false,
				Computed: true,
				ForceNew: false,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
		},
	}

	resource.CustomizeDiff = databaseInstanceV1CustomizeDiff(resource.Schema)

	return resource
}

func resourceDatabaseInstanceV1Create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	databaseV1Client, err := config.DatabaseV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack database client: %s", err)
	}

	createOpts := &instances.CreateOpts{
		FlavorRef: d.Get("flavor_id").(string),
		Name:      d.Get("name").(string),
		Size:      d.Get("size").(int),
	}

	// volume_type
	if v, ok := d.GetOk("volume_type"); ok {
		createOpts.VolumeType = v.(string)
	}

	// datastore
	var datastore instances.DatastoreOpts
	if v, ok := d.GetOk("datastore"); ok {
		datastore = expandDatabaseInstanceV1Datastore(v.([]any))
	}

	createOpts.Datastore = &datastore

	// networks
	var networks []instances.NetworkOpts
	if v, ok := d.GetOk("network"); ok {
		networks = expandDatabaseInstanceV1Networks(v.([]any))
	}

	createOpts.Networks = networks

	// databases
	var dbs databases.BatchCreateOpts
	if v, ok := d.GetOk("database"); ok {
		dbs = expandDatabaseInstanceV1Databases(v.([]any))
	}

	createOpts.Databases = dbs

	// users
	var userList users.BatchCreateOpts
	if v, ok := d.GetOk("user"); ok {
		userList = expandDatabaseInstanceV1Users(v.([]any))
	}

	createOpts.Users = userList

	log.Printf("[DEBUG] openstack_db_instance_v1 create options: %#v", createOpts)

	instance, err := instances.Create(ctx, databaseV1Client, createOpts).Extract()
	if err != nil {
		return diag.Errorf("Error creating openstack_db_instance_v1: %s", err)
	}

	// Store the ID now, so a failed wait taints the resource instead of orphaning it.
	d.SetId(instance.ID)

	// Wait for the instance to become available.
	log.Printf("[DEBUG] Waiting for openstack_db_instance_v1 %s to become available", instance.ID)

	stateConf := &retry.StateChangeConf{
		Pending:    []string{"BUILD"},
		Target:     []string{"ACTIVE", "HEALTHY"},
		Refresh:    databaseInstanceV1StateRefreshFunc(ctx, databaseV1Client, instance.ID),
		Timeout:    d.Timeout(schema.TimeoutCreate),
		Delay:      0,
		MinTimeout: 3 * time.Second,
	}

	_, err = stateConf.WaitForStateContext(ctx)
	if err != nil {
		return diag.Errorf("Error waiting for openstack_db_instance_v1 %s to become ready: %s", instance.ID, err)
	}

	if configuration, ok := d.GetOk("configuration_id"); ok {
		log.Printf("[DEBUG] Attaching configuration %s to openstack_db_instance_v1 %s", configuration, instance.ID)

		err := instances.AttachConfigurationGroup(ctx, databaseV1Client, instance.ID, configuration.(string)).ExtractErr()
		if err != nil {
			return diag.Errorf("error attaching configuration group %s to openstack_db_instance_v1 %s: %s",
				configuration, instance.ID, err)
		}
	}

	return resourceDatabaseInstanceV1Read(ctx, d, meta)
}

func resourceDatabaseInstanceV1Read(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	databaseV1Client, err := config.DatabaseV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack database client: %s", err)
	}

	instance, err := instances.Get(ctx, databaseV1Client, d.Id()).Extract()
	if err != nil {
		return diag.FromErr(CheckDeleted(d, err, "Error retrieving openstack_db_instance_v1"))
	}

	log.Printf("[DEBUG] Retrieved openstack_db_instance_v1 %s: %#v", d.Id(), instance)

	d.Set("name", instance.Name)
	d.Set("flavor_id", instance.Flavor.ID)
	d.Set("size", instance.Volume.Size)
	d.Set("addresses", instance.IP)
	d.Set("region", GetRegion(d, config))

	return nil
}

func resourceDatabaseInstanceUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	// Preserve the previous state on failure instead of persisting unapplied changes.
	d.Partial(true)

	config := meta.(*Config)

	databaseV1Client, err := config.DatabaseV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack database client: %s", err)
	}

	if d.HasChange("size") {
		oldSize, newSize := d.GetChange("size")
		if newSize.(int) <= oldSize.(int) {
			return diag.Errorf("decreasing openstack_db_instance_v1 volume size is not supported")
		}

		log.Printf("[DEBUG] Resizing openstack_db_instance_v1 %s volume from %d to %d GB", d.Id(), oldSize, newSize)

		err = instances.ResizeVolume(ctx, databaseV1Client, d.Id(), newSize.(int)).ExtractErr()
		if err != nil {
			return diag.Errorf("error resizing openstack_db_instance_v1 %s volume: %s", d.Id(), err)
		}

		stateConf := &retry.StateChangeConf{
			Pending:    []string{"RESIZE"},
			Target:     []string{"ACTIVE", "HEALTHY"},
			Refresh:    databaseInstanceV1VolumeResizeStateRefreshFunc(ctx, databaseV1Client, d.Id(), newSize.(int)),
			Timeout:    d.Timeout(schema.TimeoutUpdate),
			Delay:      0,
			MinTimeout: 3 * time.Second,
		}

		_, err = stateConf.WaitForStateContext(ctx)
		if err != nil {
			// The resize may have completed even if the update deadline expired.
			// Allow one bounded read to recover the actual size.
			readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()

			instance, readErr := instances.Get(readCtx, databaseV1Client, d.Id()).Extract()
			if readErr != nil {
				return diag.Errorf("error waiting for openstack_db_instance_v1 %s volume resize: %s (could not refresh size: %s)", d.Id(), err, readErr)
			}

			if instance.Volume.Size > 0 {
				recordDatabaseInstanceV1VolumeSize(d, instance.Volume.Size)
			}

			return diag.Errorf("error waiting for openstack_db_instance_v1 %s volume resize: %s", d.Id(), err)
		}

		recordDatabaseInstanceV1VolumeSize(d, newSize.(int))
	}

	if d.HasChange("configuration_id") {
		o, n := d.GetChange("configuration_id")

		err := instances.DetachConfigurationGroup(ctx, databaseV1Client, d.Id()).ExtractErr()
		if err != nil {
			return diag.FromErr(err)
		}

		log.Printf("Detaching configuration %s from openstack_db_instance_v1 %s", o, d.Id())

		if n != "" {
			err := instances.AttachConfigurationGroup(ctx, databaseV1Client, d.Id(), n.(string)).ExtractErr()
			if err != nil {
				return diag.FromErr(err)
			}

			log.Printf("Attaching configuration to openstack_db_instance_v1 %s", d.Id())
		}

		d.Set("configuration_id", n)
	}

	d.Partial(false)

	return resourceDatabaseInstanceV1Read(ctx, d, meta)
}

// Partial mode discards even explicit writes. Once Trove reports a volume
// size, save it while keeping any pending configuration change out of state.
func recordDatabaseInstanceV1VolumeSize(d *schema.ResourceData, size int) {
	d.Partial(false)
	d.Set("size", size)

	if d.HasChange("configuration_id") {
		previous, _ := d.GetChange("configuration_id")
		d.Set("configuration_id", previous)
	}
}

func resourceDatabaseInstanceV1Delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	databaseV1Client, err := config.DatabaseV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack database client: %s", err)
	}

	err = instances.Delete(ctx, databaseV1Client, d.Id()).ExtractErr()
	if err != nil {
		return diag.FromErr(CheckDeleted(d, err, "Error deleting openstack_db_instance_v1"))
	}

	stateConf := &retry.StateChangeConf{
		Pending:    []string{"ACTIVE", "SHUTDOWN"},
		Target:     []string{"DELETED"},
		Refresh:    databaseInstanceV1StateRefreshFunc(ctx, databaseV1Client, d.Id()),
		Timeout:    d.Timeout(schema.TimeoutDelete),
		Delay:      0,
		MinTimeout: 3 * time.Second,
	}

	_, err = stateConf.WaitForStateContext(ctx)
	if err != nil {
		return diag.Errorf("Error waiting for openstack_db_instance_v1 %s to Delete:  %s", d.Id(), err)
	}

	return nil
}
