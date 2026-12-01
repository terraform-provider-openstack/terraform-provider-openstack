package openstack

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/layer3/portforwarding"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

func networkingPortForwardingV2StateRefreshFunc(ctx context.Context, client *gophercloud.ServiceClient, fipID, pfID string) retry.StateRefreshFunc {
	return func() (any, string, error) {
		pf, err := portforwarding.Get(ctx, client, fipID, pfID).Extract()
		if err != nil {
			if gophercloud.ResponseCodeIs(err, http.StatusNotFound) {
				return pf, "DELETED", nil
			}

			return nil, "", err
		}

		return pf, "ACTIVE", nil
	}
}

// validateNetworkingPortForwardingV2PortRange checks that a port range is
// either a single port ("80") or a "min:max" range of ports between 1 and
// 65535, as accepted by Neutron.
func validateNetworkingPortForwardingV2PortRange(v any, k string) ([]string, []error) {
	value, ok := v.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of %q to be string", k)}
	}

	parts := strings.Split(value, ":")
	if len(parts) > 2 {
		return nil, []error{fmt.Errorf("%q must be a port or a \"min:max\" port range, got %q", k, value)}
	}

	ports := make([]int, 0, len(parts))

	for _, part := range parts {
		port, err := strconv.Atoi(part)
		if err != nil || port < 1 || port > 65535 {
			return nil, []error{fmt.Errorf("%q must contain ports between 1 and 65535, got %q", k, value)}
		}

		ports = append(ports, port)
	}

	if len(ports) == 2 && ports[0] > ports[1] {
		return nil, []error{fmt.Errorf("%q must have the lower port first, got %q", k, value)}
	}

	return nil, nil
}
