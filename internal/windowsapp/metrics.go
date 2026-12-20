package windowsapp

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type MetricSnapshot struct {
	Version             string
	Mode                string
	UptimeSeconds       float64
	LastConnect         int64
	ConnectionsTotal    int64
	ConnectionsActive   int64
	ConnectionsFailed   int64
	BytesSent           int64
	BytesReceived       int64
	PacketsSent         int64
	PacketsReceived     int64
	CurrentStrategyID   string
	CurrentStrategyName string
	Strategies          []StrategyMetric
}

var metricLabelRe = regexp.MustCompile(`([a-zA-Z_][a-zA-Z0-9_]*)="((?:\\.|[^"\\])*)"`)

func parseMetricLabels(raw string) map[string]string {
	labels := map[string]string{}
	for _, m := range metricLabelRe.FindAllStringSubmatch(raw, -1) {
		labels[m[1]] = strings.ReplaceAll(m[2], `\"`, `"`)
	}
	return labels
}

func parseMetricValue(raw string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func parseMetrics(text string) MetricSnapshot {
	snap := MetricSnapshot{}
	strategies := map[string]*StrategyMetric{}
	getStrategy := func(id string) *StrategyMetric {
		s := strategies[id]
		if s == nil {
			s = &StrategyMetric{ID: id, Name: id}
			strategies[id] = s
		}
		return s
	}

	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var name, labelsRaw, valueRaw string
		if i := strings.IndexByte(line, '{'); i >= 0 {
			j := strings.LastIndex(line, "}")
			if j < i {
				continue
			}
			name = line[:i]
			labelsRaw = line[i+1 : j]
			valueRaw = strings.TrimSpace(line[j+1:])
		} else {
			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}
			name, valueRaw = parts[0], parts[1]
		}
		value, ok := parseMetricValue(valueRaw)
		if !ok {
			continue
		}
		labels := parseMetricLabels(labelsRaw)
		switch name {
		case "tiredvpn_local_info":
			snap.Version = labels["version"]
			snap.Mode = labels["mode"]
		case "tiredvpn_local_uptime_seconds":
			snap.UptimeSeconds = value
		case "tiredvpn_local_last_connect_timestamp_seconds":
			snap.LastConnect = int64(value)
		case "tiredvpn_local_connections_total":
			snap.ConnectionsTotal = int64(value)
		case "tiredvpn_local_connections_active":
			snap.ConnectionsActive = int64(value)
		case "tiredvpn_local_connections_failed_total":
			snap.ConnectionsFailed = int64(value)
		case "tiredvpn_local_bytes_sent_total":
			snap.BytesSent = int64(value)
		case "tiredvpn_local_bytes_received_total":
			snap.BytesReceived = int64(value)
		case "tiredvpn_local_packets_sent_total":
			snap.PacketsSent = int64(value)
		case "tiredvpn_local_packets_received_total":
			snap.PacketsReceived = int64(value)
		case "tiredvpn_local_strategy_current":
			snap.CurrentStrategyID = labels["id"]
			snap.CurrentStrategyName = labels["name"]
		case "tiredvpn_local_strategy_available":
			s := getStrategy(labels["id"])
			if labels["name"] != "" {
				s.Name = labels["name"]
			}
			s.Available = value != 0
		case "tiredvpn_local_strategy_confidence":
			getStrategy(labels["id"]).Confidence = value
		case "tiredvpn_local_strategy_success_total":
			getStrategy(labels["id"]).Success = int64(value)
		case "tiredvpn_local_strategy_failure_total":
			getStrategy(labels["id"]).Failure = int64(value)
		case "tiredvpn_local_strategy_latency_seconds":
			getStrategy(labels["id"]).LatencyMs = value * 1000
		case "tiredvpn_local_circuit_state":
			s := getStrategy(labels["id"])
			switch int(value) {
			case 1:
				s.State = "open"
			case 2:
				s.State = "half-open"
			default:
				s.State = "closed"
			}
		}
	}

	ids := make([]string, 0, len(strategies))
	for id := range strategies {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := strategies[ids[i]], strategies[ids[j]]
		if a.Success+a.Failure != b.Success+b.Failure {
			return a.Success+a.Failure > b.Success+b.Failure
		}
		return a.ID < b.ID
	})
	snap.Strategies = make([]StrategyMetric, 0, len(ids))
	for _, id := range ids {
		snap.Strategies = append(snap.Strategies, *strategies[id])
	}
	return snap
}

func fetchMetrics(ctx context.Context, addr string) (MetricSnapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/metrics", nil)
	if err != nil {
		return MetricSnapshot{}, err
	}
	client := &http.Client{Timeout: 900 * time.Millisecond}
	resp, err := client.Do(req)
	if err != nil {
		return MetricSnapshot{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return MetricSnapshot{}, err
	}
	return parseMetrics(string(body)), nil
}
