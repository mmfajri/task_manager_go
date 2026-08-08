package ui

import "time"

type PingResult struct {
	Byte      int
	TTL       int
	LatencyMS float64
	OK        bool
	At        time.Time
}
