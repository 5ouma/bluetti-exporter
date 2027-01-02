package bluetti

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testDeviceSerial = "TEST-SERIAL-001"
)

func TestListDevicesSignsRequestAndDecodesEnvelope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != deviceListPath {

			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		for _, header := range []string{"Authorization", "x-app-key", "ETag", "Date"} {
			if r.Header.Get(header) == "" {
				t.Errorf("missing %s", header)
			}
		}
		if r.Header.Get("x-app-key") != "key" {
			t.Errorf("unexpected app key: %q", r.Header.Get("x-app-key"))
		}
		w.Header().Set("Content-Type", "application/json")
		writeBody(t, w, `{"code":200,"msgCode":0,"data":{"content":[{"deviceSn":"TEST-SERIAL-001"}]}}`)
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL, "key", "secret", time.Second)
	devices, err := client.ListDevices(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].SN != testDeviceSerial {
		t.Fatalf("unexpected devices: %+v", devices)
	}
}

func TestAPIEnvelopeAndDecodeErrors(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		want       string
	}{
		{name: "http error", statusCode: http.StatusForbidden, body: "forbidden", want: "403"},
		{name: "api error", statusCode: http.StatusOK, body: `{"code":500,"msgCode":12,"message":"bad"}`, want: "API error"},
		{name: "api error code only", statusCode: http.StatusOK, body: `{"code":500,"msgCode":0,"message":"bad"}`, want: "API error"},
		{name: "api error msgCode only", statusCode: http.StatusOK, body: `{"code":200,"msgCode":12,"message":"bad"}`, want: "API error"},
		{name: "invalid json", statusCode: http.StatusOK, body: "{", want: "decode Bluetti response"},
		{name: "invalid data", statusCode: http.StatusOK, body: `{"code":200,"msgCode":0,"data":"bad"}`, want: "decode Bluetti data"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.statusCode != http.StatusOK {
					w.WriteHeader(tt.statusCode)
				}
				writeBody(t, w, tt.body)
			}))
			defer server.Close()
			_, err := NewClient(server.Client(), server.URL, "key", "secret", time.Second).ListDevices(context.Background())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want substring %q", err, tt.want)
			}
		})
	}

	postErrorTests := []struct {
		name   string
		client *Client
		body   any
		want   string
	}{
		{
			name:   "marshal",
			client: NewClient(httpDoerFunc(func(*http.Request) (*http.Response, error) { return nil, nil }), "https://example.com", "key", "secret", time.Second),
			body:   make(chan int),
			want:   "marshal Bluetti request",
		},
		{
			name:   "create request",
			client: NewClient(httpDoerFunc(func(*http.Request) (*http.Response, error) { return nil, nil }), ":", "key", "secret", time.Second),
			body:   map[string]int{"page": 1},
			want:   "create Bluetti request",
		},
		{
			name: "transport",
			client: NewClient(httpDoerFunc(func(*http.Request) (*http.Response, error) {
				return nil, errors.New("transport failed")
			}), "https://example.com", "key", "secret", time.Second),
			body: map[string]int{"page": 1},
			want: "bluetti request",
		},
		{
			name: "read",
			client: NewClient(httpDoerFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: &errorReadCloser{}}, nil
			}), "https://example.com", "key", "secret", time.Second),
			body: map[string]int{"page": 1},
			want: "read Bluetti response",
		},
		{
			name: "close",
			client: NewClient(httpDoerFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: &closeErrorBody{}}, nil
			}), "https://example.com", "key", "secret", time.Second),
			body: map[string]int{"page": 1},
			want: "close Bluetti response",
		},
	}
	for _, tt := range postErrorTests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.client.post(context.Background(), "/test", tt.body, &map[string]any{})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("post() error = %v, want substring %q", err, tt.want)
			}
		})
	}

	responseBody := `{"code":500,"msgCode":12,"message":"bad"}`
	requests := 0
	backoffClient := NewClient(httpDoerFunc(func(*http.Request) (*http.Response, error) {
		requests++
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(responseBody)),
		}, nil
	}), "https://example.com", "key", "secret", time.Second)
	for i, want := range []time.Duration{
		time.Minute,
		2 * time.Minute,
		4 * time.Minute,
		8 * time.Minute,
		16 * time.Minute,
		32 * time.Minute,
		time.Hour,
		time.Hour,
	} {
		backoffClient.nextRequestAt = time.Time{}
		if err := backoffClient.post(context.Background(), "/test", map[string]int{"page": 1}, &map[string]any{}); err == nil {
			t.Fatalf("failure %d succeeded, want API error", i+1)
		}
		if backoffClient.backoffDelay != want {
			t.Fatalf("backoff delay after failure %d = %s, want %s", i+1, backoffClient.backoffDelay, want)
		}
	}

	responseBody = `{"code":200,"msgCode":0,"data":{}}`
	backoffClient.nextRequestAt = time.Now().Add(time.Millisecond)
	if err := backoffClient.post(context.Background(), "/test", map[string]int{"page": 1}, &map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if backoffClient.backoffDelay != 0 || !backoffClient.nextRequestAt.IsZero() {
		t.Fatalf("backoff not reset after success: delay=%s next=%s", backoffClient.backoffDelay, backoffClient.nextRequestAt)
	}

	responseBody = `{"code":500,"msgCode":12,"message":"bad"}`
	if err := backoffClient.post(context.Background(), "/test", map[string]int{"page": 1}, &map[string]any{}); err == nil {
		t.Fatal("request after successful reset succeeded, want API error")
	}
	if backoffClient.backoffDelay != time.Minute {
		t.Fatalf("backoff after reset = %s, want %s", backoffClient.backoffDelay, time.Minute)
	}

	requestCount := requests
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := backoffClient.ReportedData(ctx, testDeviceSerial, time.Unix(0, 0), time.Unix(1, 0))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("ReportedData() error = %v, want context deadline exceeded", err)
	}
	if requests != requestCount {
		t.Fatalf("request count = %d, want unchanged at %d during shared cooldown", requests, requestCount)
	}

	backoffClient.requestGate <- struct{}{}
	blockedCtx, blockedCancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer blockedCancel()
	_, err = backoffClient.ListDevices(blockedCtx)
	<-backoffClient.requestGate
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("ListDevices() error = %v, want context deadline exceeded", err)
	}

	canceledCtx, canceledCancel := context.WithCancel(context.Background())
	canceledCancel()
	_, err = backoffClient.ListDevices(canceledCtx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ListDevices() error = %v, want context canceled", err)
	}
}

func TestListDevicesPaginates(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			content := make([]Device, 100)
			content[0] = Device{SN: "TEST-SERIAL-001"}
			body, _ := json.Marshal(envelope[deviceListResponse]{Code: 200, Data: deviceListResponse{Content: content, Total: 101}})
			writeBody(t, w, string(body))
			return
		}
		writeBody(t, w, `{"code":200,"msgCode":0,"data":{"total":101,"content":[{"deviceSn":"TEST-SERIAL-002"}]}}`)
	}))
	defer server.Close()
	devices, err := NewClient(server.Client(), server.URL, "key", "secret", time.Second).ListDevices(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 101 || devices[0].SN != "TEST-SERIAL-001" || devices[100].SN != "TEST-SERIAL-002" || requests != 2 {
		t.Fatalf("devices=%d requests=%d", len(devices), requests)
	}

	wantFetchErr := errors.New("fetch failed")
	_, err = paginate[Device](100, func(int) ([]Device, int, error) {
		return nil, 0, wantFetchErr
	})
	if !errors.Is(err, wantFetchErr) {
		t.Fatalf("paginate() error = %v, want %v", err, wantFetchErr)
	}
}

func TestReportedDataPaginates(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			content := make([]ReportedData, 100)
			content[0] = ReportedData{"deviceSn": json.RawMessage(`"TEST-SERIAL-001"`)}
			body, _ := json.Marshal(envelope[reportedResponse]{Code: 200, Data: reportedResponse{Content: content, Total: 101}})
			writeBody(t, w, string(body))
			return
		}
		writeBody(t, w, `{"code":200,"msgCode":0,"data":{"total":101,"content":[{"deviceSn":"TEST-SERIAL-001","timestamp":2,"batterySoc":87,"powerPvIn":"123.5","gridFrequency":50.0,"systemOperatingStatus":"running","faultAlarmList":[]}]}}`)
	}))
	defer server.Close()

	reports, err := NewClient(server.Client(), server.URL, "key", "secret", time.Second).ReportedData(
		context.Background(), testDeviceSerial, time.Unix(0, 0), time.Unix(1, 0),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 101 || string(reports[0]["deviceSn"]) != `"TEST-SERIAL-001"` || string(reports[100]["timestamp"]) != "2" || requests != 2 {
		t.Fatalf("reports=%d requests=%d", len(reports), requests)
	}

	want := map[string]string{
		"batterySoc":            "87",
		"powerPvIn":             `"123.5"`,
		"gridFrequency":         "50.0",
		"systemOperatingStatus": `"running"`,
		"faultAlarmList":        "[]",
	}
	for field, value := range want {
		if got := string(reports[100][field]); got != value {
			t.Errorf("%s = %s, want %s", field, got, value)
		}
	}

	reportClient := NewClient(httpDoerFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("transport failed")
	}), "https://example.com", "key", "secret", time.Second)
	_, err = reportClient.ReportedData(context.Background(), testDeviceSerial, time.Unix(0, 0), time.Unix(1, 0))
	if err == nil || !strings.Contains(err.Error(), "bluetti request") {
		t.Fatalf("ReportedData() error = %v, want transport error", err)
	}
}

func writeBody(t *testing.T, writer http.ResponseWriter, body string) {
	t.Helper()
	if _, err := writer.Write([]byte(body)); err != nil {
		t.Fatalf("write response body: %v", err)
	}
}

type httpDoerFunc func(*http.Request) (*http.Response, error)

func (f httpDoerFunc) Do(request *http.Request) (*http.Response, error) {
	return f(request)
}

type errorReadCloser struct {
	closeErr error
}

func (*errorReadCloser) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func (b *errorReadCloser) Close() error {
	return b.closeErr
}

type closeErrorBody struct{}

func (*closeErrorBody) Read([]byte) (int, error) {
	return 0, io.EOF
}

func (*closeErrorBody) Close() error {
	return errors.New("close failed")
}
