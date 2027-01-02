package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/5ouma/bluetti-exporter/internal/bluetti"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/prometheus/common/expfmt"
)

type fakeSource struct {
	reportedDataFunc func(context.Context, string, time.Time, time.Time) ([]bluetti.ReportedData, error)
}

const (
	testDeviceSerial = "TEST-SERIAL-001"
)

func (fakeSource) ListDevices(context.Context) ([]bluetti.Device, error) {
	return []bluetti.Device{{SN: testDeviceSerial}}, nil
}

func (s fakeSource) ReportedData(ctx context.Context, serial string, begin, end time.Time) ([]bluetti.ReportedData, error) {
	if s.reportedDataFunc != nil {
		return s.reportedDataFunc(ctx, serial, begin, end)
	}
	report := make(bluetti.ReportedData, len(specs)+1)
	for _, spec := range specs {
		report[spec.field] = json.RawMessage("1")
	}
	report["batterySoc"] = json.RawMessage("87")
	report["powerPvIn"] = json.RawMessage(`"123.5"`)
	report["gridFrequency"] = json.RawMessage("50")
	report["gridVoltageL1"] = json.RawMessage("230")
	report["unmappedPower"] = json.RawMessage("12.5")
	return []bluetti.ReportedData{report}, nil
}

type failingSource struct {
	listErr   error
	reportErr error
	devices   []bluetti.Device
	reported  []bluetti.ReportedData
}

func (s failingSource) ListDevices(context.Context) ([]bluetti.Device, error) {
	return s.devices, s.listErr
}

func (s failingSource) ReportedData(context.Context, string, time.Time, time.Time) ([]bluetti.ReportedData, error) {
	return s.reported, s.reportErr
}

func TestCollectorExportsKnownMetricsOnly(t *testing.T) {
	collector := NewCollector(fakeSource{}, time.Hour, slog.Default())
	collector.refresh(context.Background())
	if got, want := testutil.CollectAndCount(collector), len(specs)+len(diagnosticSpecs); got != want {
		t.Fatalf("metric count = %d, want %d", got, want)
	}
	for _, spec := range specs {
		if got := testutil.CollectAndCount(collector, spec.name); got != 1 {
			t.Errorf("%s count = %d, want 1", spec.name, got)
		}
	}
	formatted, err := testutil.CollectAndFormat(collector, expfmt.TypeTextPlain, specs[0].name)
	if err != nil {
		t.Fatal(err)
	}
	formattedText := string(formatted)
	if !strings.Contains(formattedText, `device_serial="`+testDeviceSerial+`"`) ||
		strings.Contains(formattedText, "device_model") {
		t.Fatalf("unexpected device labels: %s", formatted)
	}
	formattedValues, err := testutil.CollectAndFormat(collector, expfmt.TypeTextPlain, scrapeValuesMetric)
	if err != nil {
		t.Fatal(err)
	}
	if want := scrapeValuesMetric + " " + strconv.Itoa(len(specs)); !strings.Contains(string(formattedValues), want) {
		t.Errorf("%s value missing %q in %s", scrapeValuesMetric, want, formattedValues)
	}
	for _, name := range []string{"bluetti_telemetry_value", "bluetti_telemetry_info"} {
		if got := testutil.CollectAndCount(collector, name); got != 0 {
			t.Errorf("%s count = %d, want 0", name, got)
		}
	}

	for _, tt := range []struct {
		name   string
		field  string
		metric string
		raw    string
		value  string
	}{
		{name: "battery current", field: "batteryCurrent", metric: "bluetti_battery_current_amperes", raw: `"2.25"`, value: "2.25"},
		{name: "battery voltage", field: "batteryVoltage", metric: "bluetti_battery_voltage_volts", raw: "50.4", value: "50.4"},
		{name: "AC output power", field: "powerAcOut", metric: "bluetti_ac_output_power_watts", raw: "1200", value: "1200"},
		{name: "DC output power", field: "powerDcOut", metric: "bluetti_dc_output_power_watts", raw: `"42.5"`, value: "42.5"},
		{name: "inverter phase power", field: "inverterOutputPowerL1", metric: "bluetti_inverter_output_power_l1_watts", raw: "321", value: "321"},
		{name: "load current", field: "loadCurrentL1", metric: "bluetti_load_current_l1_amperes", raw: "1.4", value: "1.4"},
		{name: "battery charging status", field: "batteryChargingStatus", metric: "bluetti_battery_charging_status_code", raw: "2", value: "2"},
		{name: "system status", field: "systemOperatingStatus", metric: "bluetti_system_operating_status_code", raw: "3", value: "3"},
		{name: "AC output enabled", field: "setCtrlAc", metric: "bluetti_ac_output_enabled", raw: "1", value: "1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := failingSource{
				devices: []bluetti.Device{{SN: testDeviceSerial}},
				reported: []bluetti.ReportedData{{
					tt.field:            json.RawMessage(tt.raw),
					"unmappedTelemetry": json.RawMessage("12.5"),
				}},
			}
			collector := NewCollector(source, time.Hour, slog.Default())
			collector.refresh(context.Background())
			formatted, err := testutil.CollectAndFormat(collector, expfmt.TypeTextPlain, tt.metric)
			if err != nil {
				t.Fatal(err)
			}
			sample := tt.metric + `{device_serial="` + testDeviceSerial + `"} ` + tt.value
			if !strings.Contains(string(formatted), sample) {
				t.Errorf("metrics output missing %q:\n%s", sample, formatted)
			}
			if strings.Contains(string(formatted), "unmappedTelemetry") {
				t.Errorf("metrics output included an unknown telemetry field: %s", formatted)
			}
		})
	}
}

func TestCollectorUsesLatestValidSample(t *testing.T) {
	collector := NewCollector(fakeSource{}, time.Hour, slog.Default())
	collector.refresh(context.Background())
	reports := []bluetti.ReportedData{
		{"timestamp": json.RawMessage(`"1"`), "batterySoc": json.RawMessage("87")},
		{"timestamp": json.RawMessage("2"), "batterySoc": json.RawMessage(`"unavailable"`)},
	}
	if got := collector.update(testDeviceSerial, reports); got != 1 {
		t.Fatalf("recognized values = %d, want 1", got)
	}
	if got := testutil.CollectAndCount(collector, "bluetti_battery_state_of_charge_percent"); got != 0 {
		t.Fatalf("stale battery metric count = %d, want 0", got)
	}
}

func TestCollectorExportsDiagnosticsWithoutDevices(t *testing.T) {
	collector := NewCollector(failingSource{}, time.Hour, slog.Default())
	collector.refresh(context.Background())
	if collector.LastSuccess().IsZero() {
		t.Fatal("collector should be ready after a successful refresh with no devices")
	}
	if got := testutil.CollectAndCount(collector); got != len(diagnosticSpecs) {
		t.Fatalf("metric count = %d, want %d diagnostics", got, len(diagnosticSpecs))
	}
	if got := testutil.CollectAndCount(collector, discoveredDevicesMetric); got != 1 {
		t.Fatalf("discovered-device metric count = %d, want 1", got)
	}
	if got := testutil.CollectAndCount(collector, scrapeSuccessMetric); got != 1 {
		t.Fatalf("scrape-success metric count = %d, want 1", got)
	}
}

func TestCollectorErrorsAndStaleTelemetry(t *testing.T) {
	tests := []struct {
		name   string
		source failingSource
	}{
		{name: "discovery", source: failingSource{listErr: errors.New("list failed")}},
		{
			name: "report",
			source: failingSource{
				devices:   []bluetti.Device{{SN: testDeviceSerial}},
				reportErr: errors.New("report failed"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			collector := NewCollector(tt.source, time.Hour, slog.Default())
			collector.refresh(context.Background())
			testutil.CollectAndCount(collector)
			if !collector.LastSuccess().IsZero() || collector.lastScrapeSuccess {
				t.Fatal("collector should not report success after an API error")
			}
		})
	}

	for _, tt := range []struct {
		name        string
		elapsed     time.Duration
		refreshErr  error
		wantCalls   int
		wantValue   float64
		wantSuccess bool
	}{
		{name: "window still overlaps", elapsed: 4 * time.Minute, wantCalls: 1, wantValue: 88, wantSuccess: true},
		{name: "window elapsed", elapsed: 5 * time.Minute, wantCalls: 2, wantValue: 90, wantSuccess: true},
		{name: "refresh failed", elapsed: 8 * time.Minute, refreshErr: errors.New("refresh failed"), wantCalls: 2, wantValue: 42},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Unix(1_000, 0)
			var ranges [][2]time.Time
			source := fakeSource{reportedDataFunc: func(_ context.Context, _ string, begin, end time.Time) ([]bluetti.ReportedData, error) {
				ranges = append(ranges, [2]time.Time{begin, end})
				if len(ranges) == 1 {
					now = now.Add(tt.elapsed)
					return []bluetti.ReportedData{{"batterySoc": json.RawMessage("88")}}, nil
				}
				if tt.refreshErr != nil {
					return nil, tt.refreshErr
				}
				return []bluetti.ReportedData{{"batterySoc": json.RawMessage("90")}}, nil
			}}
			collector := NewCollector(source, time.Hour, slog.Default())
			collector.now = func() time.Time { return now }
			metric, _ := canonicalKey("batterySoc")
			collector.devices[testDeviceSerial] = deviceState{
				device: bluetti.Device{SN: testDeviceSerial},
				values: map[string]float64{metric: 42},
			}

			collector.refresh(context.Background())

			if len(ranges) != tt.wantCalls {
				t.Fatalf("ReportedData calls = %d, want %d", len(ranges), tt.wantCalls)
			}
			if got := collector.devices[testDeviceSerial].values[metric]; got != tt.wantValue {
				t.Errorf("battery value = %v, want %v", got, tt.wantValue)
			}
			if collector.lastScrapeSuccess != tt.wantSuccess {
				t.Errorf("lastScrapeSuccess = %t, want %t", collector.lastScrapeSuccess, tt.wantSuccess)
			}
			if tt.wantCalls == 2 {
				if got, want := ranges[1][1], now; !got.Equal(want) {
					t.Errorf("refreshed range end = %v, want %v", got, want)
				}
				if got, want := ranges[1][0], now.Add(-5*time.Minute); !got.Equal(want) {
					t.Errorf("refreshed range begin = %v, want %v", got, want)
				}
			}
		})
	}
}

func TestCollectorRunStopsOnContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(5*time.Millisecond, cancel)
	NewCollector(fakeSource{}, time.Millisecond, slog.Default()).Run(ctx)
}

func TestCanonicalKeyAndParseValue(t *testing.T) {
	if got := boolGauge(false); got != 0 {
		t.Errorf("boolGauge(false) = %v, want 0", got)
	}
	for _, tt := range []struct {
		raw  string
		want string
		ok   bool
	}{
		{raw: "Grid-Frequency", want: "bluetti_grid_frequency_hertz", ok: true},
		{raw: "unknown"},
	} {
		got, ok := canonicalKey(tt.raw)
		if got != tt.want || ok != tt.ok {
			t.Errorf("canonicalKey(%q) = %q, %t; want %q, %t", tt.raw, got, ok, tt.want, tt.ok)
		}
	}

	for _, tt := range []struct {
		name string
		raw  string
		want string
		ok   bool
	}{
		{name: "number", raw: " 42.5 ", want: "42.5", ok: true},
		{name: "quoted number", raw: `"42.5"`, want: "42.5", ok: true},
		{name: "invalid number", raw: `"not-a-number"`},
		{name: "non-finite number", raw: "NaN"},
		{name: "null", raw: "null"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			value, ok := parseValue(json.RawMessage(tt.raw))
			formatted := strconv.FormatFloat(value, 'f', -1, 64)
			if ok != tt.ok || (ok && formatted != tt.want) {
				t.Fatalf("parseValue(%q) = %v, %v; want %q, %v", tt.raw, value, ok, tt.want, tt.ok)
			}
		})
	}
}
