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

func RenderGraphCPU(history []float64, width int) string {
	if len(history) == 0 {
		return ""
	}

	chars := []rune("▁▂▃▄▅▆▇█")
	start := 0
	if len(history) > width {
		start = len(history) - width
	}

	out := ""
	for _, v := range history[start:] {
		idx := int((v / 100.0) * float64(len(chars)-1))
		if idx < 0 {
			idx = 0
		}
		if idx >= len(chars) {
			idx = len(chars) - 1
		}
		out += string(chars[idx])

	}
	return out
}

func RenderGraphRam(result []RamResult, width int) string {
	if len(result) == 0 {
		return ""
	}

	graphChars := []rune("▁▂▃▄▅▆▇█")
	start := 0
	if len(result) > width {
		start = len(result) - width
	}

	out := ""
	for _, r := range result[start:] {
		v := r.UsagePercent
		if v < 0 {
			v = 0
		}

		if v > 100 {
			v = 100
		}

		index := int((v / 100) * float64(len(graphChars)-1))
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
