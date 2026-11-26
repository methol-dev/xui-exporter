package fetch

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetKiwivmServiceInfo_SendsVEIDAndKey(t *testing.T) {
	const (
		veid   = "1968652"
		apiKey = "private_test_key"
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/getServiceInfo" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("veid"); got != veid {
			t.Errorf("veid = %q", got)
		}
		if got := r.URL.Query().Get("api_key"); got != apiKey {
			t.Errorf("api_key = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"error":0}`)
	}))
	defer server.Close()

	original := kiwivmServiceInfoURL
	kiwivmServiceInfoURL = server.URL + "/v1/getServiceInfo"
	t.Cleanup(func() { kiwivmServiceInfoURL = original })

	body, err := GetKiwivmServiceInfo(context.Background(), veid, apiKey)
	if err != nil {
		t.Fatalf("GetKiwivmServiceInfo() error = %v", err)
	}
	if string(body) != `{"error":0}` {
		t.Fatalf("body = %s", body)
	}
}

func TestGetKiwivmServiceInfo_HTTPErrorOmitsKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer server.Close()

	original := kiwivmServiceInfoURL
	kiwivmServiceInfoURL = server.URL + "/v1/getServiceInfo"
	t.Cleanup(func() { kiwivmServiceInfoURL = original })

	const apiKey = "private_secret_value"
	_, err := GetKiwivmServiceInfo(context.Background(), "1", apiKey)
	if err == nil {
		t.Fatal("expected HTTP error")
	}
	if got := err.Error(); strings.Contains(got, apiKey) || strings.Contains(got, "api_key") {
		t.Fatalf("error leaked credentials: %s", got)
	}
}
