package parse

import "testing"

func TestParseKiwivmServiceInfo_AppliesMultiplier(t *testing.T) {
	body := []byte(`{
		"error": 0,
		"plan_monthly_data": 1000,
		"data_counter": 250,
		"monthly_data_multiplier": 2,
		"data_next_reset": 1764720000
	}`)

	got, err := ParseKiwivmServiceInfo(body, "bwg-us-2_api")
	if err != nil {
		t.Fatalf("ParseKiwivmServiceInfo() error = %v", err)
	}
	if got.SID != "bwg-us-2_api" || got.DownloadByte != 500 || got.UploadByte != 0 || got.TotalByte != 2000 || got.Expire != 1764720000 {
		t.Fatalf("parsed = %+v", got)
	}
}

func TestParseKiwivmServiceInfo_MissingMultiplierDefaultsToOne(t *testing.T) {
	body := []byte(`{"error":0,"plan_monthly_data":10,"data_counter":0,"data_next_reset":1764720000}`)
	got, err := ParseKiwivmServiceInfo(body, "sid")
	if err != nil {
		t.Fatalf("ParseKiwivmServiceInfo() error = %v", err)
	}
	if got.DownloadByte != 0 || got.TotalByte != 10 {
		t.Fatalf("parsed = %+v", got)
	}
}

func TestParseKiwivmServiceInfo_RejectsAPIError(t *testing.T) {
	body := []byte(`{"error":700005,"message":"Authentication failure"}`)
	if _, err := ParseKiwivmServiceInfo(body, "sid"); err == nil {
		t.Fatal("expected API error")
	}
}

func TestParseKiwivmServiceInfo_RejectsBadQuota(t *testing.T) {
	body := []byte(`{"error":0,"plan_monthly_data":0,"data_counter":1,"data_next_reset":1764720000}`)
	if _, err := ParseKiwivmServiceInfo(body, "sid"); err == nil {
		t.Fatal("expected quota error")
	}
}
