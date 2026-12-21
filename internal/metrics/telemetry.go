package metrics

import (
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/5ouma/bluetti-exporter/internal/bluetti"
)

func (c *Collector) update(serial string, reports []bluetti.ReportedData) int {
	sort.SliceStable(reports, func(i, j int) bool {
		return reportTimestamp(reports[i]) < reportTimestamp(reports[j])
	})

	c.mu.Lock()
	defer c.mu.Unlock()

	state := c.devices[serial]
	values := make(map[string]float64)
	recognized := 0
	for _, report := range reports {
		for key, raw := range report {
			name, known := canonicalKey(key)
			if !known {
				continue
			}
			value, valid := parseValue(raw)
			if !valid {
				delete(values, name)
				continue
			}
			values[name] = value
			recognized++
		}
	}
	state.values = values
	c.devices[serial] = state
	return recognized
}

func reportTimestamp(report bluetti.ReportedData) int64 {
	raw := report["timestamp"]
	var value string
	if json.Unmarshal(raw, &value) == nil {
		raw = []byte(value)
	}
	timestamp, _ := strconv.ParseInt(string(raw), 10, 64)
	return timestamp
}

func canonicalKey(key string) (string, bool) {
	key = strings.ToLower(strings.NewReplacer("-", "", "_", "", " ", "").Replace(key))
	for _, spec := range specs {
		if key == strings.ToLower(spec.field) {
			return spec.name, true
		}
	}
	return "", false
}

func parseValue(raw json.RawMessage) (float64, bool) {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		raw = []byte(text)
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	return value, true
}
