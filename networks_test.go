package omada

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetNetworks(t *testing.T) {

	networks, err := testController.GetNetworks()
	if err != nil {
		t.Fatalf("test failure on 'GetNetworks': %v", err)
	}

	// sorted by name
	assert.Len(t, networks, 3)
	assert.Equal(t, "Default", networks[0].Name)
	assert.Equal(t, "Guest", networks[1].Name)
	assert.Equal(t, "Lab", networks[2].Name)

	// legacy: domain in top-level field
	assert.Equal(t, "omada.home", networks[0].Domain)
	assert.Equal(t, "omada.home", networks[0].DomainName())
	assert.Equal(t, "10.0.0.1/24", networks[0].Subnet)
	assert.Empty(t, networks[0].DhcpSettings.Options)

	// no dhcpSettings at all
	assert.Equal(t, "", networks[1].Domain)
	assert.Empty(t, networks[1].DhcpSettings.Options)

	// controller 6.4+: domain moved to DHCP option 15
	assert.Equal(t, "", networks[2].Domain)
	assert.Equal(t, "lab.home", networks[2].DomainName())
	assert.Len(t, networks[2].DhcpSettings.Options, 2)
	assert.Equal(t, 15, networks[2].DhcpSettings.Options[0].Code)
	assert.Equal(t, "Domain Name", networks[2].DhcpSettings.Options[0].Name)
	assert.Equal(t, "lab.home", networks[2].DhcpSettings.Options[0].Value)
	assert.Equal(t, 42, networks[2].DhcpSettings.Options[1].Code)
	assert.Equal(t, "10.0.0.123", networks[2].DhcpSettings.Options[1].Value)
}

func TestNetworkDomainName(t *testing.T) {
	opts := func(o ...DhcpOption) NetworkDhcpSettings { return NetworkDhcpSettings{Options: o} }
	tests := []struct {
		name    string
		network OmadaNetwork
		want    string
	}{
		{"top-level domain", OmadaNetwork{Domain: "omada.home"}, "omada.home"},
		{"top-level wins over option", OmadaNetwork{Domain: "a.lan", DhcpSettings: opts(DhcpOption{Code: 15, Value: "b.lan"})}, "a.lan"},
		{"option 15 fallback", OmadaNetwork{DhcpSettings: opts(DhcpOption{Code: 42, Value: "10.0.0.123"}, DhcpOption{Code: 15, Value: "lab.home"})}, "lab.home"},
		{"whitespace and trailing dot trimmed", OmadaNetwork{DhcpSettings: opts(DhcpOption{Code: 15, Value: " lab.home. "})}, "lab.home"},
		{"non-string option ignored", OmadaNetwork{DhcpSettings: opts(DhcpOption{Code: 15, Value: 12.0})}, ""},
		{"no domain", OmadaNetwork{}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.network.DomainName())
		})
	}
}
