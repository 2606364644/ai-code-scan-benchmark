package model

import "time"

type DiagResult struct {
	ID        string    `json:"id"`
	OpType    string    `json:"op_type"`
	Target    string    `json:"target"`
	Output    string    `json:"output"`
	Duration  int64     `json:"duration_ms"`
	CreatedAt time.Time `json:"created_at"`
}

type NetworkInfo struct {
	Hostname    string   `json:"hostname"`
	IPAddresses []string `json:"ip_addresses"`
	Gateway     string   `json:"gateway"`
	DNS         []string `json:"dns_servers"`
	OpenPorts   []int    `json:"open_ports"`
}
