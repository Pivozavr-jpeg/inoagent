package svc

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"app/internal/core/claude"
	"app/internal/core/hookapi"
)

// maxSubagents is how many subagents one run may have going at once. Every
// subagent rereads its whole context on each request, so a swarm burns the
// subscription fast.
const maxSubagents = 2

// maxSubagentsFast is the cap in the topic that Artem opened up for speed
// (see fastTopic): subagents run on Sonnet and the 5-hour threshold is ignored.
const maxSubagentsFast = 15

// fastTopic tells whether a topic name is the one with the raised cap.
func fastTopic(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "bronda") && strings.Contains(n, "проверка правок")
}

// slowdownPercent is the 5-hour window usage from which new subagents are refused.
const slowdownPercent = 60

// slowdownOffUntil is when the temporary waiver of slowdownPercent ends
// (Thursday 12:00 server time, +05): until then subagents run whatever the
// 5-hour window says, so every topic keeps working.
var slowdownOffUntil = time.Date(2026, 12, 24, 12, 0, 0, 0, time.FixedZone("+05", 5*3600))

// agentGuard limits subagents: at most maxSubagents at a time per run, none
// started by a subagent, none once the 5-hour window is past slowdownPercent.
type agentGuard struct {
	mu      sync.Mutex
	running map[string]int // run id → subagents in flight
}

func isAgentTool(tool string) bool { return tool == "Agent" || tool == "Task" }

// start reserves a slot for a subagent call and returns "" or why it is refused.
// Calls to other tools pass.
func (g *agentGuard) start(runID string, in hookapi.Input, limits []claude.Limit, fast bool) string {
	if !isAgentTool(in.ToolName) {
		return ""
	}
	if in.AgentID != "" {
		return "Субагентам нельзя запускать других субагентов. Делай сам, по порядку."
	}
	max := maxSubagents
	if fast {
		max = maxSubagentsFast
		limits = nil
	}
	for _, l := range limits {
		if time.Now().Before(slowdownOffUntil) {
			break
		}
		if l.Window == "five_hour" && l.Utilization >= slowdownPercent {
			return fmt.Sprintf("Лимит за 5 часов уже %.0f%% (порог %d%%): новых субагентов не запускай. "+
				"Доделывай сам, коротко, или скажи человеку, что нужно подождать сброса.", l.Utilization, slowdownPercent)
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.running == nil {
		g.running = map[string]int{}
	}
	if g.running[runID] >= max {
		return fmt.Sprintf("Уже работает %d субагентов — это максимум. Дождись их, потом запускай следующих; "+
			"или раздели работу на меньшее число агентов.", max)
	}
	g.running[runID]++
	return ""
}

// done frees the slot when a subagent call finishes.
func (g *agentGuard) done(runID, tool string) {
	if !isAgentTool(tool) {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.running[runID] > 1 {
		g.running[runID]--
	} else {
		delete(g.running, runID)
	}
}
