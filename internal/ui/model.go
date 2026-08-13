package ui

import "time"

//NOTE: PING Features
type PingResult struct {
	Byte      int
	TTL       int
	LatencyMS float64
	OK        bool
	At        time.Time
	Error     string
}

//NOTE: CPU Features
type Filetime struct {
	LowDateTime  uint32
	HighDateTime uint32
}

//NOTE: RAM Features
type RamResult struct {
	UsagePercent float64
	UsedBytes    uint64
	TotalBytes   uint64
}
