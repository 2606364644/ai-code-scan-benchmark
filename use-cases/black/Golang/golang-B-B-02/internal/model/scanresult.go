package model

import "time"

type ScanResult struct {
	ID          string    `json:"id"`
	Filename    string    `json:"filename"`
	ScanType    string    `json:"scan_type"`
	ScannedAt   time.Time `json:"scanned_at"`
	ThreatsFound int       `json:"threats_found"`
	RawOutput    string    `json:"raw_output"`
}

type ThreatInfo struct {
	Name        string `json:"name"`
	Severity    string `json:"severity"`
	FilePath    string `json:"file_path"`
	Description string `json:"description"`
}
