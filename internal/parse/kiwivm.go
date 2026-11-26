package parse

import (
	"encoding/json"
	"fmt"
	"math"
)

// kiwivmServiceInfo is the subset of getServiceInfo used for traffic.
// Bandwidth fields are float64 because KiwiVM sometimes emits whole numbers
// with a fractional part. Values here are still exact for quota sizes we see.
type kiwivmServiceInfo struct {
	Error                 int     `json:"error"`
	Message               string  `json:"message"`
	PlanMonthlyData       float64 `json:"plan_monthly_data"`
	DataCounter           float64 `json:"data_counter"`
	MonthlyDataMultiplier float64 `json:"monthly_data_multiplier"`
	DataNextReset         float64 `json:"data_next_reset"`
}

// ParseKiwivmServiceInfo converts a KiwiVM getServiceInfo body into the
// exporter's subscription model. The provider reports one combined counter,
// so it is stored as download and upload stays 0. Both the counter and the
// quota are multiplied by monthly_data_multiplier when that field is present.
func ParseKiwivmServiceInfo(jsonData []byte, sid string) (ParsedSubscription, error) {
	var info kiwivmServiceInfo
	if err := json.Unmarshal(jsonData, &info); err != nil {
		return ParsedSubscription{}, fmt.Errorf("kiwivm: parse JSON: %w", err)
	}
	if info.Error != 0 {
		return ParsedSubscription{}, fmt.Errorf("kiwivm: API error %d: %s", info.Error, info.Message)
	}

	multiplier := info.MonthlyDataMultiplier
	if multiplier == 0 {
		multiplier = 1
	}
	if multiplier < 0 || math.IsNaN(multiplier) || math.IsInf(multiplier, 0) {
		return ParsedSubscription{}, fmt.Errorf("kiwivm: invalid monthly_data_multiplier")
	}

	used, err := scaleKiwivmBytes(info.DataCounter, multiplier)
	if err != nil {
		return ParsedSubscription{}, fmt.Errorf("kiwivm: data_counter: %w", err)
	}
	quota, err := scaleKiwivmBytes(info.PlanMonthlyData, multiplier)
	if err != nil {
		return ParsedSubscription{}, fmt.Errorf("kiwivm: plan_monthly_data: %w", err)
	}
	if quota <= 0 {
		return ParsedSubscription{}, fmt.Errorf("kiwivm: plan_monthly_data must be positive")
	}
	if info.DataNextReset <= 0 || math.Trunc(info.DataNextReset) != info.DataNextReset {
		return ParsedSubscription{}, fmt.Errorf("kiwivm: data_next_reset must be a positive unix timestamp")
	}

	return ParsedSubscription{
		SID:          sid,
		DownloadByte: used,
		UploadByte:   0,
		TotalByte:    quota,
		Expire:       int64(info.DataNextReset),
	}, nil
}

func scaleKiwivmBytes(raw, multiplier float64) (int64, error) {
	if math.IsNaN(raw) || math.IsInf(raw, 0) || raw < 0 {
		return 0, fmt.Errorf("invalid byte count")
	}
	scaled := raw * multiplier
	if math.IsNaN(scaled) || math.IsInf(scaled, 0) || scaled > float64(math.MaxInt64) {
		return 0, fmt.Errorf("scaled byte count overflows")
	}
	rounded := math.Round(scaled)
	if math.Abs(scaled-rounded) > 0.01 {
		return 0, fmt.Errorf("scaled byte count is not an integer")
	}
	return int64(rounded), nil
}
