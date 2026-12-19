package inventory

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNetBoxReadsAllPages(t *testing.T) {
	var token string
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/api/dcim/devices/" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("offset") == "0" {
			fmt.Fprintf(w, `{"count":2,"next":%q,"results":[{"id":10,"name":"sw1","primary_ip4":{"address":"192.0.2.1/24"},"device_type":{"manufacturer":{"name":"Cisco"},"model":"C9300"}}]}`, server.URL+"/api/dcim/devices/?limit=1&offset=1")
			return
		}
		fmt.Fprint(w, `{"count":2,"next":null,"results":[{"id":11,"name":"sw2","primary_ip4":{"address":"192.0.2.2/24"},"device_type":{"manufacturer":{"name":"Cisco"},"model":"C9300"}}]}`)
	}))
	defer server.Close()
	config := SourceConfig{ID: "netbox", MaxRecords: 100, Settings: map[string]any{"url": server.URL, "allow_insecure_http": true, "page_size": 1}}
	records, err := (NetBoxReader{Client: server.Client()}).Read(context.Background(), config, "token")
	if err != nil || len(records) != 2 || records[1].ExternalID != "11" || records[0].Address != "192.0.2.1" {
		t.Fatalf("unexpected records: %v %#v", err, records)
	}
	if token != "Token token" {
		t.Fatal("token header missing")
	}
}

func TestNetBoxRejectsIncompleteResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"count":2,"next":null,"results":[{"id":10,"name":"sw1","primary_ip4":{"address":"192.0.2.1/24"},"device_type":{"manufacturer":{"name":"Cisco"},"model":"C9300"}}]}`)
	}))
	defer server.Close()
	config := SourceConfig{ID: "netbox", Settings: map[string]any{"url": server.URL, "allow_insecure_http": true}}
	if _, err := (NetBoxReader{Client: server.Client()}).Read(context.Background(), config, "token"); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("incomplete response accepted: %v", err)
	}
}

func TestNetBoxRequiresHTTPS(t *testing.T) {
	config := SourceConfig{ID: "netbox", Settings: map[string]any{"url": "http://netbox.example"}}
	if _, err := (NetBoxReader{}).Read(context.Background(), config, "token"); err == nil {
		t.Fatal("insecure HTTP accepted without lab setting")
	}
}

func TestNetBoxV2TokenUsesBearerAuthentication(t *testing.T) {
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		fmt.Fprint(w, `{"count":0,"next":null,"results":[]}`)
	}))
	defer server.Close()
	config := SourceConfig{ID: "netbox", Settings: map[string]any{"url": server.URL, "allow_insecure_http": true}}
	if _, err := (NetBoxReader{Client: server.Client()}).Read(context.Background(), config, "nbt_key.secret"); err != nil {
		t.Fatal(err)
	}
	if authorization != "Bearer nbt_key.secret" {
		t.Fatalf("authorization = %q", authorization)
	}
}
