package ui

func RenderGraphPing(result []PingResult, width int) string {
	if len(result) == 0 {
		return ""
	}

	graphChars := []rune("▁▂▃▄▅▆▇█")
	maxLatency := 1.0

	for _, r := range result {
		if r.OK && r.LatencyMS > maxLatency {
			maxLatency = r.LatencyMS
		}
	}

	start := 0
	if len(result) > width {
		start = len(result) - width
	}

	out := ""
	for _, r := range result[start:] {
		if !r.OK {
			out += "x"
			continue
		}
		index := int((r.LatencyMS / maxLatency) * float64(len(graphChars)-1))
		if index < 0 {
			index = 0
		}
		if index >= len(graphChars) {
			index = len(graphChars) - 1
		}
		out += string(graphChars[index])
	}
	return out

}
