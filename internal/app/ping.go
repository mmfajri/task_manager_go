package app

import (
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	sv "task_manager_go/internal"
	"task_manager_go/internal/ui"
	"time"
)

var (
	// Windows: "Reply from 8.8.8.8: bytes=32 time=14ms TTL=117"
	// Linux/macOS: "64 bytes from 8.8.8.8: icmp_seq=1 ttl=117 time=14.2 ms"
	reBytes = regexp.MustCompile(`(?i)\bbytes[=<]?\s*(\d+)\b|\b(\d+)\s+bytes\b`)
	reTTL   = regexp.MustCompile(`(?i)\bttl[=<]?\s*(\d+)\b`)
	reTime  = regexp.MustCompile(`(?i)\btime[=<]?\s*([0-9]+(?:\.[0-9]+)?)\s*ms\b`)
)

func parsedPingOutput(raw string) (ui.PingResult, error) {
	res := ui.PingResult{
		OK: false,
		At: time.Now(),
	}

	text := strings.ToLower(raw)
	if strings.Contains(text, "time out") || strings.Contains(text, "unreachable") || strings.Contains(text, "100% packet loss") || strings.Contains(text, "timed out") {
		return res, errors.New("host unreachable")
	}

	lines := strings.Split(raw, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}

		// NOTE: Need both ttl and time to treat as a valid reply line
		ttlMatch := reTTL.FindStringSubmatch(line)
		timeMatch := reTime.FindStringSubmatch(line)
		if ttlMatch == nil || timeMatch == nil {
			continue
		}

		ttl, _ := strconv.Atoi(ttlMatch[1])
		latency, _ := strconv.ParseFloat(timeMatch[1], 64)

		// bytes can come from "bytes=32" or "64 bytes"
		bytesVal := 0
		if b := reBytes.FindStringSubmatch(line); b != nil {
			if b[1] != "" {
				bytesVal, _ = strconv.Atoi(b[1])
			} else if b[2] != "" {
				bytesVal, _ = strconv.Atoi(b[2])
			}
		}
		res.OK = true
		res.Byte = bytesVal
		res.TTL = ttl
		res.LatencyMS = latency

		return res, nil
	}

	return res, errors.New("no successful ping reply parsed")
}

func PingRun() {

	osType := runtime.GOOS
	fmt.Println("Operating system : ", osType)

	var cOsType string
	switch osType {
	case sv.WINDOWS_OS:
		cOsType = "-n"

	case sv.MAC_OS:
		cOsType = "-c"

	case sv.LINUX_OS:
		cOsType = "-c"
	default:
		cOsType = ""
	}

	history := make([]ui.PingResult, 0, 100)

	for {
		cmd := exec.Command("ping", cOsType, "1", "8.8.8.8")

		output, err := cmd.CombinedOutput()
		if err != nil {
			//still parse output because ping may return non-zero even with partial output
			fmt.Println("Ping failed or host unreachable: ", err)
		}

		sample, err := parsedPingOutput(string(output))
		if err != nil {
			fmt.Println("Parse error :", err)
			sample.OK = false
			sample.At = time.Now()
		}

		history = append(history, sample)
		if len(history) > 30 {
			history = history[len(history)-30:]
		}

		graph := ui.RenderGraphPing(history, 100)

		fmt.Print("\033[2J\033[H") // clear terminal + move cursor top-left
		fmt.Printf("OK: %v | bytes: %d | ttl: %d | time: %.2f ms\n",
			sample.OK, sample.Byte, sample.TTL, sample.LatencyMS)
		fmt.Println(graph)

	}
}
