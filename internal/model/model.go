// Package model contains the read-only wire and collector types.
package model

type Process struct {
	User    string `json:"user"`
	Task    string `json:"task"`
	Seconds int    `json:"seconds"`
}
type GPU struct {
	Watts     float64   `json:"watts,omitempty"`
	Processes []Process `json:"processes,omitempty"`
	Index     int       `json:"index"`
	Util      int       `json:"util"`
	Used      int       `json:"usedMiB"`
	Total     int       `json:"totalMiB"`
	User      string    `json:"user,omitempty"`
	Task      string    `json:"task,omitempty"`
	Seconds   int       `json:"seconds"`
	State     string    `json:"state"`
}
type ProbeStats struct {
	Seconds     int     `json:"seconds"`
	Samples     int     `json:"samples"`
	CPU         float64 `json:"cpuPct"`
	Peak        int     `json:"peakKiB"`
	Mean        float64 `json:"meanMs"`
	BytesPerSec int     `json:"bytesPerSec"`
	Done        bool    `json:"done"`
}

// Reconnect describes the latest interruption in this monitoring session.
type Reconnect struct {
	LostAt      int64  `json:"lostAt"`
	Reason      string `json:"reason"`
	Attempts    int    `json:"attempts"`
	NextAt      int64  `json:"nextAt,omitempty"`
	RecoveredAt int64  `json:"recoveredAt,omitempty"`
}

// LastSample is explicitly historical. It has no card states or process data.
type LastSample struct {
	SampledAt int64 `json:"sampledAt"`
	CPU       int   `json:"cpu"`
	RAM       int   `json:"ram"`
	GPUUtil   []int `json:"gpuUtil"`
}

// Power is independent of GPU draw. Only DCMI is classified as a system reading.
type Power struct {
	Source     string  `json:"source,omitempty"`
	Watts      float64 `json:"watts,omitempty"`
	MeasuredAt int64   `json:"measuredAt,omitempty"`
	Reason     string  `json:"reason,omitempty"`
}
type Node struct {
	Power      *Power      `json:"power,omitempty"`
	GPUWatts   float64     `json:"gpuWatts,omitempty"`
	Login      string      `json:"login,omitempty"`
	Auto       bool        `json:"autoConnect,omitempty"`
	NoRetry    bool        `json:"noRetry,omitempty"`
	CanSave    bool        `json:"canSave,omitempty"`
	LoginError string      `json:"loginError,omitempty"`
	Reconnect  *Reconnect  `json:"reconnect,omitempty"`
	LastSample *LastSample `json:"lastSample,omitempty"`
	Probe      *ProbeStats `json:"probe,omitempty"`
	Owner      string      `json:"owner,omitempty"`
	Host       string      `json:"host,omitempty"`
	Port       int         `json:"port,omitempty"`
	Source     string      `json:"source,omitempty"`
	Status     string      `json:"status,omitempty"`
	SampledAt  int64       `json:"sampledAt,omitempty"`
	ID         string      `json:"id"`
	Model      string      `json:"model"`
	Count      int         `json:"count"`
	Online     bool        `json:"online"`
	CPU        int         `json:"cpu"`
	RAM        int         `json:"ram"`
	GPUs       []GPU       `json:"gpus"`
}
type Summary struct {
	Metered     int     `json:"metered"`
	SystemWatts float64 `json:"systemWatts,omitempty"`
	Online      int     `json:"online"`
	Cards       int     `json:"cards"`
	Free        int     `json:"free"`
	Shared      int     `json:"shared"`
	Util        float64 `json:"util"`
	Used        int     `json:"usedMiB"`
	Total       int     `json:"totalMiB"`
}
type Snapshot struct {
	At      int64   `json:"at"`
	Mock    bool    `json:"mock"`
	Owner   string  `json:"owner"`
	Nodes   []Node  `json:"nodes"`
	Summary Summary `json:"summary"`
}
