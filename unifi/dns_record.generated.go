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

type DNSRecord struct {
	ID     string `json:"id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Enabled      bool   `json:"enabled"`
	Domain       string `json:"domain,omitempty"`
	IPv4Address  string `json:"ipv4Address,omitempty"`
	IPv6Address  string `json:"ipv6Address,omitempty"`
	TargetDomain string `json:"targetDomain,omitempty"`
	TTLSeconds   int64  `json:"ttlSeconds,omitempty"`
	Type         string `json:"type,omitempty"` // A_RECORD|AAAA_RECORD|CNAME_RECORD|MX_RECORD|TXT_RECORD|SRV_RECORD|PTR_RECORD
}

func (dst *DNSRecord) UnmarshalJSON(b []byte) error {
	type Alias DNSRecord
	aux := &struct {
		TTLSeconds types.Number `json:"ttlSeconds"`
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if val, err := aux.TTLSeconds.Int64(); err == nil {
		dst.TTLSeconds = val
	}

	return nil
}

func (c *ApiClient) listDNSRecord(
	ctx context.Context,
	site string,
	query ...map[string]string,
) ([]DNSRecord, error) {
	var respBody struct {
		Data []DNSRecord `json:"data"`
	}

	err := c.do(
		ctx,
		http.MethodGet,
		fmt.Sprintf("integration/v1/sites/%s/dns/policies", site),
		nil,
		&respBody,
		query...,
	)
	if err != nil {
		return nil, err
	}
	return respBody.Data, nil
}

func (c *ApiClient) getDNSRecord(
	ctx context.Context,
	site string,
	id string,
) (*DNSRecord, error) {
	respBody, err := c.listDNSRecord(ctx, site)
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

func (c *ApiClient) deleteDNSRecord(
	ctx context.Context,
	site string,
	id string,
) error {
	err := c.do(
		ctx,
		http.MethodDelete,
		fmt.Sprintf("integration/v1/sites/%s/dns/policies/%s", site, id),
		struct{}{},
		nil,
	)
	if err != nil {
		return err
	}
	return nil
}

func (c *ApiClient) createDNSRecord(
	ctx context.Context,
	site string,
	d *DNSRecord,
) (*DNSRecord, error) {
	var respBody DNSRecord

	// Map the DNSRecord to the API format for creation
	requestBody := map[string]interface{}{
		"type":       d.Type,
		"domain":     d.Domain,
		"enabled":    d.Enabled,
		"ttlSeconds": d.TTLSeconds,
	}

	// Add IP address based on type
	if d.Type == "A_RECORD" {
		requestBody["ipv4Address"] = d.IPv4Address
	} else if d.Type == "AAAA_RECORD" {
		requestBody["ipv6Address"] = d.IPv6Address
	} else if d.Type == "CNAME_RECORD" {
		requestBody["targetDomain"] = d.TargetDomain
	}

	err := c.do(
		ctx,
		http.MethodPost,
		fmt.Sprintf("integration/v1/sites/%s/dns/policies", site),
		requestBody,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	return &respBody, nil
}

func (c *ApiClient) updateDNSRecord(
	ctx context.Context,
	site string,
	d *DNSRecord,
) (*DNSRecord, error) {
	var respBody DNSRecord

	// Map the DNSRecord to the API format for update
	requestBody := map[string]interface{}{
		"type":       d.Type,
		"domain":     d.Domain,
		"enabled":    d.Enabled,
		"ttlSeconds": d.TTLSeconds,
	}

	// Add IP address based on type
	if d.Type == "A_RECORD" {
		requestBody["ipv4Address"] = d.IPv4Address
	} else if d.Type == "AAAA_RECORD" {
		requestBody["ipv6Address"] = d.IPv6Address
	} else if d.Type == "CNAME_RECORD" {
		requestBody["targetDomain"] = d.TargetDomain
	}

	err := c.do(
		ctx,
		http.MethodPut,
		fmt.Sprintf("integration/v1/sites/%s/dns/policies/%s", site, d.ID),
		requestBody,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	return &respBody, nil
}
