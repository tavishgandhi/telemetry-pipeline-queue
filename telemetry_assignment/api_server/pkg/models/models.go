package models

import "time"

type GPU struct {
	ID                 string    `json:"id"`
	Device             string    `json:"device"`
	UUID               string    `json:"uuid"`
	ModelName          string    `json:"model_name"`
	Hostname           string    `json:"hostname"`
	ProcessedTimestamp time.Time `json:"processed_timestamp"`
}

type Telemetry struct {
	ID                 int       `json:"id"`
	Timestamp          time.Time `json:"timestamp"`
	MetricName         string    `json:"metric_name"`
	GpuID              string    `json:"gpu_id"`
	Device             string    `json:"device"`
	UUID               string    `json:"uuid"`
	ModelName          string    `json:"model_name"`
	Hostname           string    `json:"hostname"`
	Container          string    `json:"container"`
	Pod                string    `json:"pod"`
	Namespace          string    `json:"namespace"`
	Value              float64   `json:"value"`
	LabelsRaw          string    `json:"labels_raw"`
	ProcessedTimestamp time.Time `json:"processed_timestamp"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type TelemetryQueryParams struct {
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
}
