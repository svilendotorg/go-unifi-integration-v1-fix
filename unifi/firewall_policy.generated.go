// Code generated from ace.jar fields *.json files
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/ubiquiti-community/go-unifi/unifi/types"
)

// just to fix compile issues with the import.
var (
	_ context.Context
	_ fmt.Formatter
	_ json.Marshaler
	_ types.Number
	_ strconv.NumError
	_ strings.Builder
)

// FirewallPolicyAction defines the action to take when traffic matches the policy
type FirewallPolicyAction struct {
	Type               string `json:"type"`               // ALLOW|BLOCK|REJECT
	AllowReturnTraffic bool   `json:"allowReturnTraffic"` // Only for ALLOW type
}

// FirewallPolicyConnStateFilter filters traffic by connection state
type FirewallPolicyConnStateFilter struct {
	Type   string   `json:"type"`             // ANY|SPECIFIC|LIST
	States []string `json:"states,omitempty"` // NEW|INVALID|ESTABLISHED|RELATED
}

// FirewallPolicyIPProtocolScope defines IP protocol matching
type FirewallPolicyIPProtocolScope struct {
	IPVersion      string                        `json:"ipVersion"` // IPV4|IPV6|BOTH
	ProtocolFilter *FirewallPolicyProtocolFilter `json:"protocolFilter,omitempty"`
}

// FirewallPolicyProtocolFilter filters by protocol
type FirewallPolicyProtocolFilter struct {
	Type            string                       `json:"type"` // ANY|SPECIFIC|LIST
	Protocol        *FirewallPolicyNamedProtocol `json:"protocol,omitempty"`
	ProtocolNumbers []int                        `json:"protocolNumbers,omitempty"`
}

// FirewallPolicyNamedProtocol represents a named protocol
type FirewallPolicyNamedProtocol struct {
	Type string `json:"type"`           // NAMED_PROTOCOL|PROTOCOL_NUMBER
	Name string `json:"name,omitempty"` // TCP|UDP|ICMP|etc.
}

// FirewallPolicyIPSecFilter filters by IPsec status
type FirewallPolicyIPSecFilter struct {
	Type string `json:"type"` // MATCH_ANY|MATCH_ENCRYPTED|MATCH_NOT_ENCRYPTED
}

// FirewallPolicyTrafficFilter filters traffic by various criteria
type FirewallPolicyTrafficFilter struct {
	Type                      string                           `json:"type"` // PORT|NETWORK|IP_ADDRESS|IPV6_IID|REGION|VPN_SERVER|SITE_TO_SITE_VPN_TUNNEL|DOMAIN|APPLICATION|APPLICATION_CATEGORY|MAC_ADDRESS
	PortFilter                *FirewallPolicyPortFilter        `json:"portFilter,omitempty"`
	NetworkFilter             *FirewallPolicyNetworkFilter     `json:"networkFilter,omitempty"`
	IPAddressFilter           *FirewallPolicyIPAddressFilter   `json:"ipAddressFilter,omitempty"`
	IPv6IIDFilter             *FirewallPolicyIPv6IIDFilter     `json:"ipv6IidFilter,omitempty"`
	RegionFilter              *FirewallPolicyRegionFilter      `json:"regionFilter,omitempty"`
	VPNServerFilter           *FirewallPolicyVPNServerFilter   `json:"vpnServerFilter,omitempty"`
	SiteToSiteVPNTunnelFilter *FirewallPolicyVPNTunnelFilter   `json:"siteToSiteVpnTunnelFilter,omitempty"`
	DomainFilter              *FirewallPolicyDomainFilter      `json:"domainFilter,omitempty"`
	ApplicationFilter         *FirewallPolicyApplicationFilter `json:"applicationFilter,omitempty"`
	ApplicationCategoryFilter *FirewallPolicyAppCategoryFilter `json:"applicationCategoryFilter,omitempty"`
	MACAddressFilter          *FirewallPolicyMACAddressFilter  `json:"macAddressFilter,omitempty"`
}

// FirewallPolicyPortFilter filters by port
type FirewallPolicyPortFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	Port          *int64 `json:"port,omitempty"`
	PortGroupID   string `json:"portGroupId,omitempty"`
}

// FirewallPolicyNetworkFilter filters by network
type FirewallPolicyNetworkFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	NetworkID     string `json:"networkId,omitempty"`
}

// FirewallPolicyIPAddressFilter filters by IP address
type FirewallPolicyIPAddressFilter struct {
	Type          string                              `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool                                `json:"matchOpposite"`
	Items         []FirewallPolicyIPAddressFilterItem `json:"items,omitempty"`
}

// FirewallPolicyIPAddressFilterItem represents a single IP address filter item
type FirewallPolicyIPAddressFilterItem struct {
	Type  string `json:"type"`            // IP_ADDRESS|IP_RANGE
	Value string `json:"value,omitempty"` // IP address
	Start string `json:"start,omitempty"` // For IP_RANGE
	End   string `json:"end,omitempty"`   // For IP_RANGE
}

// FirewallPolicyIPv6IIDFilter filters by IPv6 interface identifier
type FirewallPolicyIPv6IIDFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	IID           string `json:"iid,omitempty"`
	IIDGroupID    string `json:"iidGroupId,omitempty"`
}

// FirewallPolicyRegionFilter filters by region
type FirewallPolicyRegionFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	Region        string `json:"region,omitempty"`
	RegionGroupID string `json:"regionGroupId,omitempty"`
}

// FirewallPolicyVPNServerFilter filters by VPN server
type FirewallPolicyVPNServerFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	VPNServerID   string `json:"vpnServerId,omitempty"`
}

// FirewallPolicyVPNTunnelFilter filters by site-to-site VPN tunnel
type FirewallPolicyVPNTunnelFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	TunnelID      string `json:"tunnelId,omitempty"`
}

// FirewallPolicyDomainFilter filters by domain
type FirewallPolicyDomainFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	Domain        string `json:"domain,omitempty"`
	DomainGroupID string `json:"domainGroupId,omitempty"`
}

// FirewallPolicyApplicationFilter filters by application
type FirewallPolicyApplicationFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	ApplicationID string `json:"applicationId,omitempty"`
}

// FirewallPolicyAppCategoryFilter filters by application category
type FirewallPolicyAppCategoryFilter struct {
	Type             string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite    bool   `json:"matchOpposite"`
	ApplicationCatID string `json:"applicationCatId,omitempty"`
}

// FirewallPolicyMACAddressFilter filters by MAC address
type FirewallPolicyMACAddressFilter struct {
	Type          string `json:"type"` // ANY|SPECIFIC|LIST|OBJECT
	MatchOpposite bool   `json:"matchOpposite"`
	MACAddress    string `json:"macAddress,omitempty"`
	MACGroupID    string `json:"macGroupId,omitempty"`
}

// FirewallPolicy defines a firewall policy (integration/v1 API)
type FirewallPolicy struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Action                *FirewallPolicyAction          `json:"action,omitempty"`
	ConnectionStateFilter *FirewallPolicyConnStateFilter `json:"connectionStateFilter,omitempty"`
	Description           string                         `json:"description,omitempty"`
	Destination           *FirewallPolicyDestination     `json:"destination,omitempty"`
	Enabled               bool                           `json:"enabled"`
	IPProtocolScope       *FirewallPolicyIPProtocolScope `json:"ipProtocolScope,omitempty"`
	IPSecFilter           *FirewallPolicyIPSecFilter     `json:"ipsecFilter,omitempty"`
	LoggingEnabled        bool                           `json:"loggingEnabled"`
	Name                  string                         `json:"name,omitempty"`
	Predefined            bool                           `json:"predefined"`
	Schedule              *FirewallPolicySchedule        `json:"schedule,omitempty"`
	Source                *FirewallPolicySource          `json:"source,omitempty"`
}

func (dst *FirewallPolicy) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicy
	aux := &struct {
		Index *types.Number `json:"index"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Index != nil {
		if val, err := aux.Index.Int64(); err == nil {
			dst.Index = &val
		} else if string(*aux.Index) == "" {
			var zero int64
			dst.Index = &zero
		}
	}

	return nil
}

type FirewallPolicyDestination struct {
	ZoneID        string                       `json:"zoneId,omitempty"`
	TrafficFilter *FirewallPolicyTrafficFilter `json:"trafficFilter,omitempty"`
}

func (dst *FirewallPolicyDestination) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicyDestination
	aux := &struct {
		Port *types.Number `json:"port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Port != nil {
		if val, err := aux.Port.Int64(); err == nil {
			dst.Port = &val
		} else if string(*aux.Port) == "" {
			var zero int64
			dst.Port = &zero
		}
	}

	return nil
}

type FirewallPolicySchedule struct {
	Mode      string   `json:"mode,omitempty"` // EVERY_DAY|EVERY_WEEK|ONE_TIME_ONLY|CUSTOM
	Date      string   `json:"date,omitempty"`
	StartTime string   `json:"startTime,omitempty"` // HH:MM format (24-hour)
	StopTime  string   `json:"stopTime,omitempty"`  // HH:MM format (24-hour)
	RepeatOn  []string `json:"repeatOn,omitempty"`  // mon|tue|wed|thu|fri|sat|sun
}

func (dst *FirewallPolicySchedule) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicySchedule
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type FirewallPolicySource struct {
	ZoneID        string                       `json:"zoneId,omitempty"`
	TrafficFilter *FirewallPolicyTrafficFilter `json:"trafficFilter,omitempty"`
}

func (dst *FirewallPolicySource) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicySource
	aux := &struct {
		Port *types.Number `json:"port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Port != nil {
		if val, err := aux.Port.Int64(); err == nil {
			dst.Port = &val
		} else if string(*aux.Port) == "" {
			var zero int64
			dst.Port = &zero
		}
	}

	return nil
}

func (c *ApiClient) listFirewallPolicy(
	ctx context.Context,
	site string,
	query ...map[string]string,
) ([]FirewallPolicy, error) {
	var respBody []FirewallPolicy

	err := c.do(
		ctx,
		http.MethodGet,
		fmt.Sprintf("integration/v1/sites/%s/firewall/policies", site),
		nil,
		&respBody,
		query...,
	)
	if err != nil {
		return nil, err
	}
	return respBody, nil
}

func (c *ApiClient) getFirewallPolicy(
	ctx context.Context,
	site string,
	id string,
) (*FirewallPolicy, error) {
	respBody, err := c.listFirewallPolicy(ctx, site)
	if err != nil {
		return nil, err
	}

	if len(respBody) == 0 {
		return nil, &NotFoundError{}
	}

	for _, val := range respBody {
		if val.ID == id {
			return &val, nil
		}
	}

	return nil, &NotFoundError{}
}

func (c *ApiClient) deleteFirewallPolicy(
	ctx context.Context,
	site string,
	id string,
) error {
	err := c.do(
		ctx,
		http.MethodDelete,
		fmt.Sprintf("integration/v1/sites/%s/firewall/policies/%s", site, id),
		struct{}{},
		nil,
	)
	if err != nil {
		return err
	}
	return nil
}

func (c *ApiClient) createFirewallPolicy(
	ctx context.Context,
	site string,
	d *FirewallPolicy,
) (*FirewallPolicy, error) {
	var respBody FirewallPolicy

	err := c.do(
		ctx,
		http.MethodPost,
		fmt.Sprintf("integration/v1/sites/%s/firewall/policies", site),
		d,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	return &respBody, nil
}

func (c *ApiClient) updateFirewallPolicy(
	ctx context.Context,
	site string,
	d *FirewallPolicy,
) (*FirewallPolicy, error) {
	var respBody FirewallPolicy
	err := c.do(
		ctx,
		http.MethodPut,
		fmt.Sprintf("integration/v1/sites/%s/firewall/policies/%s", site, d.ID),
		d,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	return &respBody, nil
}

func (c *ApiClient) patchFirewallPolicy(
	ctx context.Context,
	site string,
	d *FirewallPolicy,
) (*FirewallPolicy, error) {
	var respBody FirewallPolicy
	err := c.do(
		ctx,
		http.MethodPatch,
		fmt.Sprintf("integration/v1/sites/%s/firewall/policies/%s", site, d.ID),
		d,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	return &respBody, nil
}
