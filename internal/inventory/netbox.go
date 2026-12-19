package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type NetBoxReader struct {
	Client *http.Client
}

type netBoxPage struct {
	Count   int            `json:"count"`
	Next    *string        `json:"next"`
	Results []netBoxDevice `json:"results"`
}

type netBoxDevice struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	PrimaryIP4 *struct {
		Address string `json:"address"`
	} `json:"primary_ip4"`
	PrimaryIP6 *struct {
		Address string `json:"address"`
	} `json:"primary_ip6"`
	DeviceType struct {
		Manufacturer struct {
			Name string `json:"name"`
		} `json:"manufacturer"`
		Model string `json:"model"`
	} `json:"device_type"`
}

func (r NetBoxReader) Read(ctx context.Context, config SourceConfig, token string) ([]SourceRecord, error) {
	base := settingString(config, "url")
	parsed, err := url.Parse(base)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && !(parsed.Scheme == "http" && config.Settings["allow_insecure_http"] == true)) {
		return nil, errors.New("NetBox requires a valid HTTPS URL")
	}
	parsed.Path = strings.TrimSuffix(parsed.Path, "/") + "/api/dcim/devices/"
	query := parsed.Query()
	pageSize := 100
	if value, ok := config.Settings["page_size"].(float64); ok && value > 0 {
		pageSize = int(value)
	}
	query.Set("limit", strconv.Itoa(pageSize))
	query.Set("offset", "0")
	if filters, ok := config.Settings["filters"].(map[string]any); ok {
		for key, value := range filters {
			if text, ok := value.(string); ok {
				query.Set(key, text)
			}
		}
	}
	parsed.RawQuery = query.Encode()
	client := r.Client
	if client == nil {
		client = &http.Client{}
	}
	if config.TimeoutSeconds > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(config.TimeoutSeconds)*time.Second)
		defer cancel()
	}
	visited := map[string]bool{}
	seen := map[string]bool{}
	var records []SourceRecord
	expected := -1
	for parsed != nil {
		if visited[parsed.String()] {
			return nil, errors.New("NetBox pagination loop detected")
		}
		visited[parsed.String()] = true
		request, requestErr := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
		if requestErr != nil {
			return nil, errors.New("cannot create NetBox request")
		}
		if strings.HasPrefix(token, "nbt_") {
			request.Header.Set("Authorization", "Bearer "+token)
		} else {
			request.Header.Set("Authorization", "Token "+token)
		}
		request.Header.Set("Accept", "application/json")
		response, requestErr := client.Do(request)
		if requestErr != nil {
			return nil, errors.New("NetBox request failed")
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			response.Body.Close()
			return nil, fmt.Errorf("NetBox returned HTTP %d", response.StatusCode)
		}
		var page netBoxPage
		decodeErr := json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&page)
		response.Body.Close()
		if decodeErr != nil {
			return nil, errors.New("NetBox returned an invalid response")
		}
		if expected < 0 {
			expected = page.Count
		} else if page.Count != expected {
			return nil, errors.New("NetBox inventory changed during pagination")
		}
		for _, device := range page.Results {
			address := ""
			if device.PrimaryIP4 != nil {
				address = device.PrimaryIP4.Address
			} else if device.PrimaryIP6 != nil {
				address = device.PrimaryIP6.Address
			}
			if prefix, parseErr := netip.ParsePrefix(address); parseErr == nil {
				address = prefix.Addr().String()
			} else if net.ParseIP(address) == nil {
				return nil, errors.New("NetBox device has no valid primary IP")
			}
			record := SourceRecord{SourceID: config.ID, ExternalID: strconv.FormatInt(device.ID, 10), Hostname: strings.TrimSpace(device.Name), Address: address, Vendor: strings.TrimSpace(device.DeviceType.Manufacturer.Name), Model: strings.TrimSpace(device.DeviceType.Model)}
			if record.Hostname == "" {
				return nil, errors.New("NetBox device has no hostname")
			}
			if seen[record.ExternalID] {
				return nil, errors.New("duplicate external ID in NetBox source")
			}
			seen[record.ExternalID] = true
			records = append(records, record)
			if config.MaxRecords > 0 && len(records) > config.MaxRecords {
				return nil, errors.New("NetBox source exceeds the record limit")
			}
		}
		if page.Next == nil {
			break
		}
		next, parseErr := url.Parse(*page.Next)
		if parseErr != nil || next.Scheme != parsed.Scheme || next.Host != parsed.Host {
			return nil, errors.New("NetBox returned an unsafe pagination URL")
		}
		parsed = next
	}
	if len(records) != expected {
		return nil, errors.New("incomplete NetBox response")
	}
	return records, nil
}
