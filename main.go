package main

import (
	"fmt"
	"runtime"
	"task_manager_go/internal/app"
	"task_manager_go/internal/ui"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type ClockMsg struct {
	Result time.Time
}

type PingMsg struct {
	Result ui.PingResult
}

type CPUMsg struct {
	Percent float64
}

type RAMMsg struct {
	Result ui.RamResult
}

type model struct {
	width       int
	pingHistory []ui.PingResult
	cpuHistory  []float64
	ramHistory  []ui.RamResult
	lastPing    ui.PingResult
	lastCPU     float64
	lastRam     ui.RamResult

	lastClock time.Time
	clockChan <-chan ClockMsg

	pingChan <-chan PingMsg
	cpuChan  <-chan CPUMsg
	ramChan  <-chan RAMMsg
}

func waitPingCmd(ch <-chan PingMsg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

func waitCPUCmd(ch <-chan CPUMsg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

func waitRamCmd(ch <-chan RAMMsg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

func waitClockCmd(ch <-chan ClockMsg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

func (m model) Init() tea.Cmd {
	return tea.Batch(waitClockCmd(m.clockChan), waitPingCmd(m.pingChan), waitCPUCmd(m.cpuChan), waitRamCmd(m.ramChan))

}

func initialModel() model {
	w := 80
	return model{
		width:       w,
		pingHistory: make([]ui.PingResult, 0, w),
		cpuHistory:  make([]float64, 0, w),
		ramHistory:  make([]ui.RamResult, 0, w),
	}
}

// This For changing the State of the value
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		if msg.Width > 20 {
			m.width = msg.Width - 4
		}

	case ClockMsg:
		m.lastClock = msg.Result
		return m, waitClockCmd(m.clockChan)

	case PingMsg:
		m.lastPing = msg.Result
		m.pingHistory = append(m.pingHistory, msg.Result)
		if len(m.pingHistory) > m.width {
			m.pingHistory = m.pingHistory[len(m.pingHistory)-m.width:]
		}
		return m, waitPingCmd(m.pingChan)

	case CPUMsg:
		m.lastCPU = msg.Percent
		m.cpuHistory = append(m.cpuHistory, msg.Percent)
		if len(m.cpuHistory) > m.width {
			m.cpuHistory = m.cpuHistory[len(m.cpuHistory)-m.width:]
		}
		return m, waitCPUCmd(m.cpuChan)

	case RAMMsg:
		m.lastRam = msg.Result
		m.ramHistory = append(m.ramHistory, msg.Result)
		if len(m.ramHistory) > m.width {
			m.ramHistory = m.ramHistory[len(m.ramHistory)-m.width:]
		}
		return m, waitRamCmd(m.ramChan)

	}

	return m, nil
}

func (m model) View() string {
	pingGraph := ui.RenderGraphPing(m.pingHistory, m.width)
	cpuGraph := ui.RenderGraphCPU(m.cpuHistory, m.width)
	ramGraph := ui.RenderGraphRam(m.ramHistory, m.width)

	out := ""
	out += "Task Manager TUI (press q to quit)\n\n"

	out += fmt.Sprintf("Time : %v \n\n", m.lastClock)
	out += fmt.Sprintf("PING OK:%v bytes:%d ttl:%d time:%.2fms\n",
		m.lastPing.OK, m.lastPing.Byte, m.lastPing.TTL, m.lastPing.LatencyMS)
	out += pingGraph + "\n\n"
	out += fmt.Sprintf("CPU Usage: %.1f%%\n", m.lastCPU)
	out += cpuGraph + "\n\n"
	out += fmt.Sprintf("RAM Usage : %.2f%% (%d / %d)\n", m.lastRam.UsagePercent, m.lastRam.UsedBytes, m.lastRam.TotalBytes)
	out += ramGraph + "\n\n"
	return out
}

func main() {

	osType := runtime.GOOS
	fmt.Println("Operating system : ", osType)

	clockChan := make(chan ClockMsg, 1)
	pingChan := make(chan PingMsg, 1)
	cpuChan := make(chan CPUMsg, 1)
	ramChan := make(chan RAMMsg, 1)

	go func() {
		for {
			clockChan <- ClockMsg{Result: time.Now()}
			time.Sleep(1 * time.Second)
		}
	}()

	go func() {
		for {
			pingChan <- PingMsg{Result: app.PingRun()}
		}
	}()

	go func() {
		for {
			cpuChan <- CPUMsg{Percent: app.CPURun()}
		}
	}()

	go func() {
		for {
			ramChan <- RAMMsg{Result: app.RAMRun()}
		}
	}()

	m := initialModel()
	m.clockChan = clockChan
	m.pingChan = pingChan
	m.cpuChan = cpuChan
	m.ramChan = ramChan

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("error", err)
	}
}
