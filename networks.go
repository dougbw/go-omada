package omada

import (
	"fmt"
	"sort"
	"strings"
)

type GetNetworksResponse struct {
	ErrorCode int    `json:"errorCode"`
	Msg       string `json:"msg"`
	Result    struct {
		TotalRows   int            `json:"totalRows"`
		CurrentPage int            `json:"currentPage"`
		CurrentSize int            `json:"currentSize"`
		Data        []OmadaNetwork `json:"data"`
	} `json:"result"`
}

type OmadaNetwork struct {
	Id      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Domain  string `json:"domain,omitempty"`
	Purpose string `json:"purpose"`
	Subnet  string `json:"gatewaySubnet"`

	DhcpSettings NetworkDhcpSettings `json:"dhcpSettings"`
}

// NetworkDhcpSettings holds the subset of a network's DHCP settings we use.
type NetworkDhcpSettings struct {
	Options []DhcpOption `json:"options"`
}

// DhcpOption is a DHCP option configured on a network. Value is usually a
// string but is decoded as any so unexpected types don't break decoding.
type DhcpOption struct {
	Code  int    `json:"code"`
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// DhcpOptionDomainName is DHCP option 15 (Domain Name, RFC 2132).
const DhcpOptionDomainName = 15

// DomainName returns the network's DNS domain. Older controllers expose it
// as the top-level "domain" field. Controller 6.4+ drops that field once a
// network is edited and stores the domain as DHCP option 15 instead.
func (n OmadaNetwork) DomainName() string {
	if d := strings.TrimSuffix(strings.TrimSpace(n.Domain), "."); d != "" {
		return d
	}
	for _, opt := range n.DhcpSettings.Options {
		if opt.Code != DhcpOptionDomainName {
			continue
		}
		if v, ok := opt.Value.(string); ok {
			if d := strings.TrimSuffix(strings.TrimSpace(v), "."); d != "" {
				return d
			}
		}
	}
	return ""
}

func (c *Controller) GetNetworks() ([]OmadaNetwork, error) {

	path := fmt.Sprintf("api/v2/sites/%s/setting/lan/networks", c.siteId)
	queryParams := map[string]string{
		"currentPage":     "1",
		"currentPageSize": "999",
	}
	res, err := invokeRequest[GetNetworksResponse](c, path, queryParams)
	if err != nil {
		return nil, err
	}

	if res.ErrorCode != 0 {
		err = fmt.Errorf("failed to get list of networks: code='%d', message='%s'", res.ErrorCode, res.Msg)
		return nil, err
	}

	networks := res.Result.Data
	sort.Slice(networks, func(i, j int) bool {
		return networks[i].Name < networks[j].Name
	})

	return networks, nil

}
