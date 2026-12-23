package openstack

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/db/v1/databases"
	"github.com/gophercloud/gophercloud/v2/openstack/db/v1/instances"
	"github.com/gophercloud/gophercloud/v2/openstack/db/v1/users"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
	thclient "github.com/gophercloud/gophercloud/v2/testhelper/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitExpandDatabaseInstanceV1Datastore(t *testing.T) {
	datastore := []any{
		map[string]any{
			"version": "foo",
			"type":    "bar",
		},
	}

	expected := instances.DatastoreOpts{
		Version: "foo",
		Type:    "bar",
	}

	actual := expandDatabaseInstanceV1Datastore(datastore)
	assert.Equal(t, expected, actual)
}

func TestUnitExpandDatabaseInstanceV1Networks(t *testing.T) {
	network := []any{
		map[string]any{
			"uuid":        "foobar",
			"port":        "",
			"fixed_ip_v4": "",
			"fixed_ip_v6": "",
		},
	}

	expected := []instances.NetworkOpts{
		{
			UUID: "foobar",
		},
	}

	actual := expandDatabaseInstanceV1Networks(network)
	assert.Equal(t, expected, actual)
}

func TestUnitExpandDatabaseInstanceV1Databases(t *testing.T) {
	dbs := []any{
		map[string]any{
			"name":    "testdb1",
			"charset": "utf8",
			"collate": "utf8_general_ci",
		},
		map[string]any{
			"name":    "testdb2",
			"charset": "utf8",
			"collate": "utf8_general_ci",
		},
	}

	expected := databases.BatchCreateOpts{
		databases.CreateOpts{
			Name:    "testdb1",
			CharSet: "utf8",
			Collate: "utf8_general_ci",
		},
		databases.CreateOpts{
			Name:    "testdb2",
			CharSet: "utf8",
			Collate: "utf8_general_ci",
		},
	}

	actual := expandDatabaseInstanceV1Databases(dbs)
	assert.Equal(t, expected, actual)
}

func TestUnitExpandDatabaseInstanceV1Users(t *testing.T) {
	userList := []any{
		map[string]any{
			"name":      "testuser",
			"password":  "testpassword",
			"databases": schema.NewSet(schema.HashString, []any{"testdb1"}),
			"host":      "foobar",
		},
	}

	expected := users.BatchCreateOpts{
		users.CreateOpts{
			Name:     "testuser",
			Password: "testpassword",
			Databases: databases.BatchCreateOpts{
				databases.CreateOpts{
					Name: "testdb1",
				},
			},
			Host: "foobar",
		},
	}

	actual := expandDatabaseInstanceV1Users(userList)
	assert.Equal(t, expected, actual)
}

func TestUnitDatabaseInstanceV1FlavorSupportsUpdate(t *testing.T) {
	resource := resourceDatabaseInstanceV1()

	assert.False(t, resource.Schema["flavor_id"].ForceNew)
	assert.NotNil(t, resource.Timeouts.Update)
}

func TestUnitDatabaseInstanceV1FlavorPlan(t *testing.T) {
	resource := resourceDatabaseInstanceV1()

	config := map[string]any{
		"name":      "basic",
		"flavor_id": "flavor-1",
		"size":      10,
		"datastore": []any{map[string]any{"type": "mysql", "version": "8.0"}},
	}

	data := schema.TestResourceDataRaw(t, resource.Schema, config)
	data.SetId("instance-1")
	state := data.State()

	t.Run("flavor change updates in place", func(t *testing.T) {
		changed := map[string]any{}
		for k, v := range config {
			changed[k] = v
		}

		changed["flavor_id"] = "flavor-2"

		diff, err := resource.Diff(t.Context(), state, terraform.NewResourceConfigRaw(changed), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.False(t, diff.RequiresNew())
	})

	t.Run("name change still replaces", func(t *testing.T) {
		changed := map[string]any{}
		for k, v := range config {
			changed[k] = v
		}

		changed["name"] = "renamed"

		diff, err := resource.Diff(t.Context(), state, terraform.NewResourceConfigRaw(changed), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.True(t, diff.RequiresNew())
	})

	t.Run("computed flavor without config has no diff", func(t *testing.T) {
		raw := map[string]any{
			"name":      "basic",
			"size":      10,
			"datastore": []any{map[string]any{"type": "mysql", "version": "8.0"}},
		}

		computed := schema.TestResourceDataRaw(t, resource.Schema, raw)
		computed.SetId("instance-1")
		require.NoError(t, computed.Set("flavor_id", "flavor-1"))

		diff, err := resource.Diff(t.Context(), computed.State(), terraform.NewResourceConfigRaw(raw), nil)
		require.NoError(t, err)

		if diff != nil {
			assert.False(t, diff.RequiresNew())
			assert.NotContains(t, diff.Attributes, "flavor_id")
		}
	})

	t.Run("OS_FLAVOR_ID default is applied on create", func(t *testing.T) {
		t.Setenv("OS_FLAVOR_ID", "flavor-env")

		raw := map[string]any{
			"name":      "basic",
			"size":      10,
			"datastore": []any{map[string]any{"type": "mysql", "version": "8.0"}},
		}

		diff, err := resource.Diff(t.Context(), nil, terraform.NewResourceConfigRaw(raw), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		assert.Equal(t, "flavor-env", diff.Attributes["flavor_id"].New)
	})
}

func TestUnitDatabaseInstanceV1ResizeStateRefreshFunc(t *testing.T) {
	type response struct {
		status string
		flavor string
		fault  string
		code   int
	}

	testCases := []struct {
		name          string
		responses     []response
		expectStates  []string
		expectErrorOn int
		expectError   string
	}{
		{
			name:         "resized",
			responses:    []response{{"RESIZE", "flavor-1", "", 0}, {"RESIZE", "flavor-2", "", 0}, {"ACTIVE", "flavor-2", "", 0}},
			expectStates: []string{"RESIZE", "RESIZE", "ACTIVE"},
		},
		{
			name:         "resized and healthy",
			responses:    []response{{"RESIZE", "flavor-1", "", 0}, {"HEALTHY", "flavor-2", "", 0}},
			expectStates: []string{"RESIZE", "HEALTHY"},
		},
		{
			name:         "not started yet",
			responses:    []response{{"ACTIVE", "flavor-1", "", 0}, {"RESIZE", "flavor-1", "", 0}, {"ACTIVE", "flavor-2", "", 0}},
			expectStates: []string{"RESIZE", "RESIZE", "ACTIVE"},
		},
		{
			name:          "rolled back",
			responses:     []response{{"RESIZE", "flavor-1", "", 0}, {"ACTIVE", "flavor-1", "", 0}},
			expectStates:  []string{"RESIZE", "ACTIVE"},
			expectErrorOn: 2,
			expectError:   "the resize was not applied",
		},
		{
			name:          "error",
			responses:     []response{{"RESIZE", "flavor-1", "", 0}, {"ERROR", "flavor-1", "No valid host was found", 0}},
			expectStates:  []string{"RESIZE", "ERROR"},
			expectErrorOn: 2,
			expectError:   "the instance is in ERROR state: No valid host was found",
		},
		{
			name:          "deleted",
			responses:     []response{{code: http.StatusNotFound}},
			expectStates:  []string{""},
			expectErrorOn: 1,
			expectError:   "was deleted during the resize",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fakeServer := th.SetupHTTP()
			defer fakeServer.Teardown()

			var calls int

			fakeServer.Mux.HandleFunc("/instances/instance-1", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, http.MethodGet)

				resp := tc.responses[calls]
				calls++

				if resp.code != 0 {
					w.WriteHeader(resp.code)

					return
				}

				fault := ""
				if resp.fault != "" {
					fault = fmt.Sprintf(`, "fault": {"message": %q}`, resp.fault)
				}

				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"instance": {"id": "instance-1", "status": %q, "flavor": {"id": %q}, "volume": {"size": 10}%s}}`,
					resp.status, resp.flavor, fault)
			})

			refresh := databaseInstanceV1ResizeStateRefreshFunc(t.Context(), thclient.ServiceClient(fakeServer), "instance-1",
				func(i *instances.Instance) bool {
					return i.Flavor.ID == "flavor-2"
				})

			for n, expectState := range tc.expectStates {
				_, state, err := refresh()
				assert.Equal(t, expectState, state)

				if n+1 == tc.expectErrorOn {
					require.ErrorContains(t, err, tc.expectError)
				} else {
					require.NoError(t, err)
				}
			}
		})
	}
}

func TestUnitDatabaseInstanceV1FlavorUpdateState(t *testing.T) {
	type getResponse struct {
		status string
		flavor string
		fault  string
		code   int
	}

	testCases := []struct {
		name         string
		gets         []getResponse
		actionCode   int
		timeout      time.Duration
		wantError    bool
		wantErrorMsg string
		wantFlavor   string
		wantActions  int32
	}{
		{
			name: "resize applied",
			gets: []getResponse{
				{status: "ACTIVE", flavor: "flavor-1"},
				{status: "ACTIVE", flavor: "flavor-2"},
				{status: "ACTIVE", flavor: "flavor-2"},
			},
			wantFlavor:  "flavor-2",
			wantActions: 1,
		},
		{
			name: "already has target flavor",
			gets: []getResponse{
				{status: "ACTIVE", flavor: "flavor-2"},
			},
			wantFlavor:  "flavor-2",
			wantActions: 0,
		},
		{
			name: "instance is not active",
			gets: []getResponse{
				{status: "BUILD", flavor: "flavor-1"},
			},
			wantError:    true,
			wantErrorMsg: "while the instance is BUILD",
			wantFlavor:   "flavor-1",
			wantActions:  0,
		},
		{
			name: "resize rejected",
			gets: []getResponse{
				{status: "ACTIVE", flavor: "flavor-1"},
			},
			actionCode:   http.StatusBadRequest,
			wantError:    true,
			wantErrorMsg: "Error resizing openstack_db_instance_v1 instance-1 flavor",
			wantFlavor:   "flavor-1",
			wantActions:  1,
		},
		{
			name: "error status with fault",
			gets: []getResponse{
				{status: "ACTIVE", flavor: "flavor-1"},
				{status: "ERROR", flavor: "flavor-1", fault: "No valid host was found"},
			},
			wantError:    true,
			wantErrorMsg: "No valid host was found",
			wantFlavor:   "flavor-1",
			wantActions:  1,
		},
		{
			name: "timeout keeps previous state",
			gets: []getResponse{
				{status: "ACTIVE", flavor: "flavor-1"},
				{status: "RESIZE", flavor: "flavor-1"},
			},
			timeout:      time.Second,
			wantError:    true,
			wantErrorMsg: "Error waiting for openstack_db_instance_v1 instance-1 flavor resize",
			wantFlavor:   "flavor-1",
			wantActions:  1,
		},
		{
			name: "get fails",
			gets: []getResponse{
				{code: http.StatusInternalServerError},
			},
			wantError:    true,
			wantErrorMsg: "Error retrieving openstack_db_instance_v1 instance-1",
			wantFlavor:   "flavor-1",
			wantActions:  0,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			fakeServer := th.SetupHTTP()
			t.Cleanup(fakeServer.Teardown)

			var getCalls atomic.Int32

			var actionCalls atomic.Int32

			fakeServer.Mux.HandleFunc("/instances/instance-1/action", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, http.MethodPost)
				th.TestJSONRequest(t, r, `{"resize":{"flavorRef":"flavor-2"}}`)

				actionCalls.Add(1)

				if tt.actionCode != 0 {
					w.WriteHeader(tt.actionCode)

					return
				}

				w.WriteHeader(http.StatusAccepted)
			})
			fakeServer.Mux.HandleFunc("/instances/instance-1", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, http.MethodGet)

				index := int(getCalls.Add(1)) - 1
				if index >= len(tt.gets) {
					index = len(tt.gets) - 1
				}

				resp := tt.gets[index]

				if resp.code != 0 {
					w.WriteHeader(resp.code)

					return
				}

				fault := ""
				if resp.fault != "" {
					fault = fmt.Sprintf(`, "fault": {"message": %q}`, resp.fault)
				}

				w.Header().Set("Content-Type", "application/json")
				_, err := fmt.Fprintf(w, `{"instance": {"id": "instance-1", "name": "basic", "status": %q, "flavor": {"id": %q}, "volume": {"size": 10}%s}}`,
					resp.status, resp.flavor, fault)
				assert.NoError(t, err)
			})

			config := &Config{}
			config.OsClient = thclient.ServiceClient(fakeServer).ProviderClient
			config.OsClient.EndpointLocator = func(_ gophercloud.EndpointOpts) (string, error) {
				return fakeServer.Endpoint(), nil
			}

			resource := resourceDatabaseInstanceV1()

			data := schema.TestResourceDataRaw(t, resource.Schema, map[string]any{
				"name":      "basic",
				"flavor_id": "flavor-1",
				"size":      10,
				"datastore": []any{map[string]any{"type": "mysql", "version": "8.0"}},
			})
			data.SetId("instance-1")

			diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
				"flavor_id": {Old: "flavor-1", New: "flavor-2"},
			}}

			if tt.timeout != 0 {
				resource.Timeouts.Update = schema.DefaultTimeout(tt.timeout)
				require.NoError(t, resource.Timeouts.DiffEncode(diff))
			}

			state, diags := resource.Apply(t.Context(), data.State(), diff, config)
			require.NotNil(t, state)
			assert.Equal(t, tt.wantError, diags.HasError(), "%v", diags)
			assert.Equal(t, tt.wantActions, actionCalls.Load())
			assert.Equal(t, tt.wantFlavor, state.Attributes["flavor_id"])

			if tt.wantErrorMsg != "" {
				require.NotEmpty(t, diags)
				assert.Contains(t, diags[0].Summary, tt.wantErrorMsg)
			}
		})
	}
}
