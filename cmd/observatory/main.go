package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ─── Styles ────────────────────────────────────────────

var (
	purple    = lipgloss.Color("#7850C8")
	green     = lipgloss.Color("#00FF41")
	yellow    = lipgloss.Color("#FFD700")
	red       = lipgloss.Color("#FF4444")
	dim       = lipgloss.Color("#666666")
	white     = lipgloss.Color("#FFFFFF")

	titleStyle = lipgloss.NewStyle().
			Foreground(purple).
			Bold(true).
			MarginBottom(1)

	headerStyle = lipgloss.NewStyle().
			Foreground(white).
			Bold(true)

	agentGreen = lipgloss.NewStyle().Foreground(green)
	agentYellow = lipgloss.NewStyle().Foreground(yellow)
	agentRed   = lipgloss.NewStyle().Foreground(red)
	dimStyle   = lipgloss.NewStyle().Foreground(dim)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(purple).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(dim).
			MarginTop(1)
)

// ─── Types ─────────────────────────────────────────────

type agent struct {
	Index    int
	Name     string
	Process  string
	IdleSecs int
	Stuck    bool
}

type memoryStats struct {
	Sessions int
	Events   int
	DBSize   string
}

type model struct {
	agents   []agent
	memory   memoryStats
	skills   int
	session  string
	tick     int
	width    int
	height   int
	quitting bool
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// ─── Data Collection ───────────────────────────────────

func getAgents(session string) []agent {
	out, err := exec.Command("tmux", "list-windows", "-t", session,
		"-F", "#{window_index}|#{window_name}|#{pane_current_command}|#{window_activity}").Output()
	if err != nil {
		return nil
	}

	now := time.Now().Unix()
	var agents []agent

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 4)
		if len(parts) < 4 {
			continue
		}

		idx, _ := strconv.Atoi(parts[0])
		activity, _ := strconv.ParseInt(parts[3], 10, 64)
		idle := int(now - activity)

		agents = append(agents, agent{
			Index:    idx,
			Name:     parts[1],
			Process:  parts[2],
			IdleSecs: idle,
			Stuck:    idle > 1800,
		})
	}
	return agents
}

func getMemoryStats() memoryStats {
	ms := memoryStats{}

	db := os.Getenv("HOME") + "/.claude/sifr/sifr.db"
	if _, err := os.Stat(db); err != nil {
		return ms
	}

	out, err := exec.Command("sqlite3", db,
		"SELECT COUNT(DISTINCT session_id), COUNT(*) FROM events").Output()
	if err == nil {
		parts := strings.Split(strings.TrimSpace(string(out)), "|")
		if len(parts) == 2 {
			ms.Sessions, _ = strconv.Atoi(parts[0])
			ms.Events, _ = strconv.Atoi(parts[1])
		}
	}

	if info, err := os.Stat(db); err == nil {
		size := info.Size()
		if size > 1024*1024 {
			ms.DBSize = fmt.Sprintf("%.1fMB", float64(size)/(1024*1024))
		} else {
			ms.DBSize = fmt.Sprintf("%.0fKB", float64(size)/1024)
		}
	}

	return ms
}

func countSkills() int {
	dir := os.Getenv("HOME") + "/.claude/skills"
	out, err := exec.Command("find", dir, "-name", "SKILL.md",
		"-not", "-name", "*.archived").Output()
	if err != nil {
		return 0
	}
	count := 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

// ─── Model ─────────────────────────────────────────────

func initialModel() model {
	session := os.Getenv("ENIGMA_SESSION")
	if session == "" {
		session = "cc-orch"
	}

	m := model{
		session: session,
		skills:  countSkills(),
	}
	m.agents = getAgents(session)
	m.memory = getMemoryStats()
	return m
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		case "r":
			m.agents = getAgents(m.session)
			m.memory = getMemoryStats()
			return m, nil
		case "n":
			// Nudge first stuck agent
			for _, a := range m.agents {
				if a.Stuck {
					exec.Command("tmux", "send-keys", "-t",
						fmt.Sprintf("%s:%s", m.session, a.Name),
						"stop thinking, write what you have", "Enter").Run()
					break
				}
			}
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		m.tick++
		m.agents = getAgents(m.session)
		if m.tick%6 == 0 { // Update memory stats every 30s
			m.memory = getMemoryStats()
		}
		return m, tickCmd()
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("⬡ ENIGMA Observatory"))
	b.WriteString(dimStyle.Render(fmt.Sprintf("  v0.1.0 — session: %s — tick %d", m.session, m.tick)))
	b.WriteString("\n\n")

	// Agents table
	header := fmt.Sprintf("  %-4s %-18s %-12s %-14s %s",
		"#", "Agent", "Process", "Activity", "Health")
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render("  ─── ────────────────── ──────────── ────────────── ──────"))
	b.WriteString("\n")

	if len(m.agents) == 0 {
		b.WriteString(dimStyle.Render("  No agents running. Use 'enigma spawn' to create one."))
		b.WriteString("\n")
	}

	for _, a := range m.agents {
		var idleStr string
		var style lipgloss.Style
		var health string

		if a.IdleSecs < 60 {
			idleStr = fmt.Sprintf("%ds ago", a.IdleSecs)
			style = agentGreen
			health = "███"
		} else if a.IdleSecs < 300 {
			idleStr = fmt.Sprintf("%dm ago", a.IdleSecs/60)
			style = agentGreen
			health = "██░"
		} else if a.IdleSecs < 1800 {
			idleStr = fmt.Sprintf("%dm ago", a.IdleSecs/60)
			style = agentYellow
			health = "█░░"
		} else {
			idleStr = fmt.Sprintf("%dm ago", a.IdleSecs/60)
			style = agentRed
			health = "░░░ STUCK"
		}

		line := fmt.Sprintf("  %-4d %-18s %-12s %-14s %s",
			a.Index,
			a.Name,
			a.Process,
			idleStr,
			health,
		)
		b.WriteString(style.Render(line))
		b.WriteString("\n")
	}

	b.WriteString("\n")

	// Memory box
	memBox := fmt.Sprintf("Sessions: %d │ Events: %d │ DB: %s",
		m.memory.Sessions, m.memory.Events, m.memory.DBSize)
	b.WriteString(boxStyle.Render("Memory (Sifr)  " + memBox))
	b.WriteString("\n\n")

	// Skills
	b.WriteString(dimStyle.Render(fmt.Sprintf("  Skills: %d loaded", m.skills)))
	b.WriteString("\n")

	// Help
	b.WriteString(helpStyle.Render("  [r]efresh  [n]udge stuck  [q]uit"))

	return b.String()
}

// ─── Main ──────────────────────────────────────────────

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
