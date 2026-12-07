package openstack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnitValidateNetworkingPortForwardingV2PortRange(t *testing.T) {
	valid := []string{"80", "1", "65535", "1000:2000", "22:22"}
	invalid := []string{"", "0", "65536", "abc", "1000-2000", "2000:1000", "1:2:3", ":80", "80:", "0:10"}

	for _, v := range valid {
		_, errs := validateNetworkingPortForwardingV2PortRange(v, "internal_port_range")
		assert.Empty(t, errs, v)
	}

	for _, v := range invalid {
		_, errs := validateNetworkingPortForwardingV2PortRange(v, "internal_port_range")
		assert.NotEmpty(t, errs, v)
	}
}
