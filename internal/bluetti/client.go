package bluetti

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
)

const (
	deviceListPath = "/open/bluiotdata/device/telemetry/v1/userTelemetryDeviceList"
	reportedPath   = "/open/bluiotdata/device/telemetry/v1/telemetryDeviceReportedData"
)

// Provides HTTP request execution.
type HTTPDoer interface {
	// Sends an HTTP request and returns its response.
	Do(*http.Request) (*http.Response, error)
}

// Communicates with the BLUETTI Cloud telemetry API.
type Client struct {
	httpClient HTTPDoer
	baseURL    string
	appKey     string
	appSecret  string
	timeout    time.Duration
}

// Identifies a BLUETTI device and provides its serial number.
type Device struct {
	SN string `json:"deviceSn"`
}

type deviceListResponse struct {
	Content []Device `json:"content"`
	Total   int      `json:"total"`
}

// Contains a device telemetry report keyed by BLUETTI field name.
type ReportedData map[string]json.RawMessage

type reportedResponse struct {
	Content []ReportedData `json:"content"`
	Total   int            `json:"total"`
}

type envelope[T any] struct {
	Code    int    `json:"code"`
	MsgCode int    `json:"msgCode"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

// Creates a BLUETTI API client with the supplied credentials and timeout.
func NewClient(httpClient HTTPDoer, baseURL, appKey, appSecret string, timeout time.Duration) *Client {
	return &Client{httpClient: httpClient, baseURL: strings.TrimRight(baseURL, "/"), appKey: appKey, appSecret: appSecret, timeout: timeout}
}

// Retrieves all devices visible to the configured application credentials.
func (c *Client) ListDevices(ctx context.Context) ([]Device, error) {
	const pageSize = 100
	return paginate(pageSize, func(page int) ([]Device, int, error) {
		var result deviceListResponse
		if err := c.post(ctx, deviceListPath, map[string]int{"pageNo": page, "pageSize": pageSize}, &result); err != nil {
			return nil, 0, err
		}
		return result.Content, result.Total, nil
	})
}

// Retrieves paginated telemetry reports for a device in the requested time range.
func (c *Client) ReportedData(ctx context.Context, deviceSN string, begin, end time.Time) ([]ReportedData, error) {
	const pageSize = 100
	return paginate(pageSize, func(page int) ([]ReportedData, int, error) {
		var result reportedResponse
		body := map[string]any{
			"deviceSn": deviceSN, "beginTimestamp": begin.UnixMilli(), "endTimestamp": end.UnixMilli(),
			"pageNo": page, "pageSize": pageSize,
		}
		if err := c.post(ctx, reportedPath, body, &result); err != nil {
			return nil, 0, err
		}
		return result.Content, result.Total, nil
	})
}

func paginate[T any](pageSize int, fetch func(page int) ([]T, int, error)) ([]T, error) {
	var items []T
	for page := 1; ; page++ {
		content, total, err := fetch(page)
		if err != nil {
			return nil, err
		}
		items = append(items, content...)
		if len(content) < pageSize || len(items) >= total {
			return items, nil
		}
	}
}

func (c *Client) post(ctx context.Context, path string, body any, result any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal Bluetti request: %w", err)
	}
	requestCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create Bluetti request: %w", err)
	}
	timestamp := time.Now().Unix()
	nonce := fmt.Sprintf("%016x", rand.Uint64())
	signature := sha256.Sum256([]byte(fmt.Sprintf("appKey=%s&appSecret=%s&nonceStr=%s&timeStamp=%d", c.appKey, c.appSecret, nonce, timestamp)))
	req.Header.Set("Authorization", strings.ToUpper(hex.EncodeToString(signature[:])))
	req.Header.Set("x-app-key", c.appKey)
	req.Header.Set("ETag", nonce)
	req.Header.Set("Date", fmt.Sprintf("%d", timestamp))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Language", "en_US")

	response, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("bluetti request: %w", err)
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	closeErr := response.Body.Close()
	if err != nil {
		return fmt.Errorf("read Bluetti response: %w", err)
	}
	if closeErr != nil {
		return fmt.Errorf("close Bluetti response: %w", closeErr)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("bluetti HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(raw)))
	}
	var responseEnvelope envelope[json.RawMessage]
	if err := json.Unmarshal(raw, &responseEnvelope); err != nil {
		return fmt.Errorf("decode Bluetti response: %w", err)
	}
	if responseEnvelope.MsgCode != 0 && responseEnvelope.Code != 200 {
		return fmt.Errorf("bluetti API error code=%d msgCode=%d: %s", responseEnvelope.Code, responseEnvelope.MsgCode, responseEnvelope.Message)
	}
	if err := json.Unmarshal(responseEnvelope.Data, result); err != nil {
		return fmt.Errorf("decode Bluetti data: %w", err)
	}
	return nil
}
