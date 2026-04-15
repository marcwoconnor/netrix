package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/moconnor/netrix/internal/ping"
	"github.com/moconnor/netrix/internal/rain"
	"github.com/moconnor/netrix/internal/traceroute"
)

// Messages
type tickMsg time.Time
type pingResultMsg ping.Result
type traceHopMsg traceroute.Hop
type traceDoneMsg struct{}

// Styles
var (
	matrixGreen  = lipgloss.Color("#00FF41")
	matrixDark   = lipgloss.Color("#003B00")
	matrixBright = lipgloss.Color("#00FF41")
	matrixWhite  = lipgloss.Color("#FFFFFF")
	matrixRed    = lipgloss.Color("#FF0040")
	matrixYellow = lipgloss.Color("#FFD700")

	titleStyle = lipgloss.NewStyle().
			Foreground(matrixGreen).
			Bold(true).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(matrixGreen).
			Padding(0, 1)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#005500")).
			Padding(0, 1)

	labelStyle = lipgloss.NewStyle().
			Foreground(matrixGreen).
			Bold(true)

	valueStyle = lipgloss.NewStyle().
			Foreground(matrixWhite)

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#005500"))

	hopStyle = lipgloss.NewStyle().
			Foreground(matrixGreen)

	hopAddrStyle = lipgloss.NewStyle().
			Foreground(matrixWhite)

	lossStyle = lipgloss.NewStyle().
			Foreground(matrixRed).
			Bold(true)

	sparkChars = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
)

type Model struct {
	pinger      *ping.Pinger
	rain        *rain.Rain
	width       int
	height      int
	stats       ping.Stats
	hops        []traceroute.Hop
	tracing     bool
	traceDone   bool
	traceChan   chan traceroute.Hop
	recentPings []ping.Result
	target      string
	quitting    bool
}

func NewModel(target string) (*Model, error) {
	p, err := ping.New(target, time.Second)
	if err != nil {
		return nil, err
	}

	return &Model{
		pinger: p,
		rain:   rain.New(80, 24),
		target: target,
	}, nil
}

func (m *Model) Init() tea.Cmd {
	// start pinger in background
	go m.pinger.Run()

	// start traceroute
	m.tracing = true
	m.traceChan = make(chan traceroute.Hop, 30)
	go func() {
		t, err := traceroute.New(m.target, 30)
		if err != nil {
			close(m.traceChan)
			return
		}
		t.Run(m.traceChan)
	}()

	return tea.Batch(
		tickCmd(),
		listenPing(m.pinger),
		listenTrace(m.traceChan),
	)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			m.pinger.Stop()
			return m, tea.Quit
		case "r":
			// re-run traceroute
			m.hops = nil
			m.tracing = true
			m.traceDone = false
			m.traceChan = make(chan traceroute.Hop, 30)
			go func() {
				t, _ := traceroute.New(m.target, 30)
				if t != nil {
					t.Run(m.traceChan)
				}
			}()
			return m, listenTrace(m.traceChan)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.rain.Resize(msg.Width, msg.Height)

	case tickMsg:
		m.rain.Tick()
		m.stats = m.pinger.Stats()
		return m, tickCmd()

	case pingResultMsg:
		r := ping.Result(msg)
		m.recentPings = append(m.recentPings, r)
		if len(m.recentPings) > 20 {
			m.recentPings = m.recentPings[len(m.recentPings)-20:]
		}
		return m, listenPing(m.pinger)

	case traceHopMsg:
		m.hops = append(m.hops, traceroute.Hop(msg))
		return m, listenTrace(m.traceChan)

	case traceDoneMsg:
		m.tracing = false
		m.traceDone = true
	}

	return m, nil
}

func (m *Model) View() string {
	if m.quitting {
		return ""
	}

	w := m.width
	h := m.height
	if w == 0 || h == 0 {
		return "Initializing..."
	}

	// render rain background
	rainGrid := m.rain.Render()

	// build overlay panels
	header := m.renderHeader()
	statsPanel := m.renderStats()
	sparkline := m.renderSparkline()
	tracePanel := m.renderTrace()
	logPanel := m.renderLog()
	helpLine := dimStyle.Render("  [q]uit  [r]e-trace")

	// compose left and right columns — fit within terminal
	leftWidth := w*2/5 - 2
	rightWidth := w*3/5 - 3
	if leftWidth < 25 {
		leftWidth = 25
	}
	if rightWidth < 30 {
		rightWidth = 30
	}
	// don't exceed screen width
	if leftWidth+rightWidth+3 > w {
		leftWidth = w/2 - 2
		rightWidth = w/2 - 2
	}

	left := lipgloss.JoinVertical(lipgloss.Left,
		panelStyle.Width(leftWidth).Render(statsPanel),
		panelStyle.Width(leftWidth).Render(sparkline),
		panelStyle.Width(leftWidth).Render(logPanel),
	)

	right := panelStyle.Width(rightWidth).MaxHeight(h - 4).Render(tracePanel)

	content := lipgloss.JoinVertical(lipgloss.Center,
		header,
		lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right),
		helpLine,
	)

	// overlay content on rain
	contentLines := strings.Split(content, "\n")
	var result strings.Builder

	for y := 0; y < h; y++ {
		if y < len(contentLines) && strings.TrimSpace(contentLines[y]) != "" {
			result.WriteString(contentLines[y])
		} else if y < len(rainGrid) {
			for x := 0; x < len(rainGrid[y]) && x < w; x++ {
				result.WriteString(rainGrid[y][x])
			}
		}
		if y < h-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}

func (m *Model) renderHeader() string {
	title := fmt.Sprintf("  N E T R I X  //  %s (%s)  ", m.pinger.Target(), m.pinger.Addr())
	return titleStyle.Render(title)
}

func (m *Model) renderStats() string {
	s := m.stats
	var b strings.Builder

	b.WriteString(labelStyle.Render(">> REALTIME STATS") + "\n")
	b.WriteString(fmt.Sprintf(" %s %s\n",
		labelStyle.Render("SENT:"), valueStyle.Render(fmt.Sprintf("%d", s.Sent))))
	b.WriteString(fmt.Sprintf(" %s %s\n",
		labelStyle.Render("RECV:"), valueStyle.Render(fmt.Sprintf("%d", s.Received))))

	lossStr := fmt.Sprintf("%d (%.1f%%)", s.Lost, s.LossPct)
	if s.LossPct > 0 {
		b.WriteString(fmt.Sprintf(" %s %s\n",
			labelStyle.Render("LOSS:"), lossStyle.Render(lossStr)))
	} else {
		b.WriteString(fmt.Sprintf(" %s %s\n",
			labelStyle.Render("LOSS:"), valueStyle.Render(lossStr)))
	}

	b.WriteString(fmt.Sprintf(" %s %s\n",
		labelStyle.Render("LAST:"), valueStyle.Render(fmtDur(s.Last))))
	b.WriteString(fmt.Sprintf(" %s %s  %s %s\n",
		labelStyle.Render("MIN:"), valueStyle.Render(fmtDur(s.Min)),
		labelStyle.Render("MAX:"), valueStyle.Render(fmtDur(s.Max))))
	b.WriteString(fmt.Sprintf(" %s %s  %s %s",
		labelStyle.Render("AVG:"), valueStyle.Render(fmtDur(s.Avg)),
		labelStyle.Render("JIT:"), valueStyle.Render(fmtDur(s.Jitter))))

	return b.String()
}

func (m *Model) renderSparkline() string {
	var b strings.Builder
	b.WriteString(labelStyle.Render(">> RTT HISTORY") + "\n ")

	hist := m.stats.History
	if len(hist) == 0 {
		b.WriteString(dimStyle.Render("waiting for data..."))
		return b.String()
	}

	// find min/max for scaling
	minRTT := hist[0]
	maxRTT := hist[0]
	for _, r := range hist {
		if r < minRTT {
			minRTT = r
		}
		if r > maxRTT {
			maxRTT = r
		}
	}

	rng := float64(maxRTT - minRTT)
	if rng == 0 {
		rng = 1
	}

	sparkStyle := lipgloss.NewStyle().Foreground(matrixGreen)
	for _, r := range hist {
		idx := int(float64(r-minRTT) / rng * float64(len(sparkChars)-1))
		if idx >= len(sparkChars) {
			idx = len(sparkChars) - 1
		}
		b.WriteString(sparkStyle.Render(string(sparkChars[idx])))
	}

	b.WriteString("\n")
	b.WriteString(fmt.Sprintf(" %s%s%s",
		dimStyle.Render(fmtDur(minRTT)),
		dimStyle.Render(" ── "),
		dimStyle.Render(fmtDur(maxRTT))))

	return b.String()
}

func (m *Model) renderTrace() string {
	var b strings.Builder

	status := "COMPLETE"
	if m.tracing {
		status = "SCANNING..."
	}
	b.WriteString(labelStyle.Render(">> TRACEROUTE") + " " + dimStyle.Render(status) + "\n")

	if len(m.hops) == 0 {
		b.WriteString(dimStyle.Render(" initiating trace..."))
		return b.String()
	}

	// cap visible hops to fit terminal — reserve rows for header/border/help
	maxHops := m.height - 6
	if maxHops < 5 {
		maxHops = 5
	}

	// find where destination was reached so we stop there
	displayHops := m.hops
	for i, h := range displayHops {
		if h.Reached {
			displayHops = displayHops[:i+1]
			break
		}
	}

	// if too many, show first few + last few with ellipsis
	truncated := false
	if len(displayHops) > maxHops {
		truncated = true
	}

	hostWidth := 28
	renderHop := func(h traceroute.Hop) {
		ttlStr := fmt.Sprintf(" %2d ", h.TTL)
		if h.Err != nil || h.Addr == "*" {
			b.WriteString(hopStyle.Render(ttlStr) + dimStyle.Render("* * *") + "\n")
			return
		}

		host := h.Host
		if len(host) > hostWidth {
			host = host[:hostWidth-3] + "..."
		}

		rttStr := fmtDur(h.RTT)
		var rttStyled string
		ms := h.RTT.Milliseconds()
		switch {
		case ms < 10:
			rttStyled = lipgloss.NewStyle().Foreground(matrixGreen).Render(rttStr)
		case ms < 50:
			rttStyled = lipgloss.NewStyle().Foreground(matrixYellow).Render(rttStr)
		default:
			rttStyled = lipgloss.NewStyle().Foreground(matrixRed).Render(rttStr)
		}

		marker := "│"
		if h.Reached {
			marker = "╰"
		}

		b.WriteString(fmt.Sprintf("%s%s %-*s %s\n",
			hopStyle.Render(ttlStr),
			dimStyle.Render(marker),
			hostWidth, hopAddrStyle.Render(host),
			rttStyled))
	}

	if !truncated {
		for _, h := range displayHops {
			renderHop(h)
		}
	} else {
		// show first (maxHops-3) + ellipsis + last 2
		showTop := maxHops - 3
		for _, h := range displayHops[:showTop] {
			renderHop(h)
		}
		b.WriteString(dimStyle.Render(fmt.Sprintf("      ... %d more hops ...\n", len(displayHops)-maxHops+1)))
		for _, h := range displayHops[len(displayHops)-2:] {
			renderHop(h)
		}
	}

	return b.String()
}

func (m *Model) renderLog() string {
	var b strings.Builder
	b.WriteString(labelStyle.Render(">> PING LOG") + "\n")

	start := 0
	if len(m.recentPings) > 8 {
		start = len(m.recentPings) - 8
	}

	for _, r := range m.recentPings[start:] {
		if r.Err != nil {
			b.WriteString(lossStyle.Render(fmt.Sprintf(" seq=%d TIMEOUT\n", r.Seq)))
		} else {
			rttStr := fmtDur(r.RTT)
			b.WriteString(fmt.Sprintf(" %s seq=%d %s %s\n",
				dimStyle.Render("◈"),
				r.Seq,
				labelStyle.Render("rtt="),
				valueStyle.Render(rttStr)))
		}
	}

	return b.String()
}

// Commands

func tickCmd() tea.Cmd {
	return tea.Tick(66*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func listenPing(p *ping.Pinger) tea.Cmd {
	return func() tea.Msg {
		r := <-p.Results()
		return pingResultMsg(r)
	}
}

func listenTrace(ch <-chan traceroute.Hop) tea.Cmd {
	return func() tea.Msg {
		h, ok := <-ch
		if !ok {
			return traceDoneMsg{}
		}
		return traceHopMsg(h)
	}
}

func fmtDur(d time.Duration) string {
	if d == 0 {
		return "—"
	}
	if d < time.Millisecond {
		return fmt.Sprintf("%.0fµs", float64(d.Microseconds()))
	}
	return fmt.Sprintf("%.1fms", float64(d.Microseconds())/1000)
}
