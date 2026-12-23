package svc

import (
	"fmt"
	"sync"
	"time"

	"app/internal/core/claude"
	"app/internal/core/hookapi"
)

// maxSubagents is how many subagents one run may have going at once. Every
// subagent rereads its whole context on each request, so a swarm burns the
// subscription fast.
const maxSubagents = 2

// slowdownPercent is the 5-hour window usage from which new subagents are refused.
const slowdownPercent = 60

// earlyPercent is the stricter threshold used until earlyUntil, so that about
// half of the 5-hour window is left for the owner by then.
const earlyPercent = 50

// earlyUntil is when the stricter earlyPercent ends (Thursday 10:00 server time, +05).
var earlyUntil = time.Date(2026, 12, 24, 10, 0, 0, 0, time.FixedZone("+05", 5*3600))

// slowdownLimit returns the 5-hour window percent from which new subagents are refused.
func slowdownLimit(now time.Time) float64 {
	if now.Before(earlyUntil) {
		return earlyPercent
	}
	return slowdownPercent
}

// agentGuard limits subagents: at most maxSubagents at a time per run, none
// started by a subagent, none once the 5-hour window is past slowdownPercent.
type agentGuard struct {
	mu      sync.Mutex
	running map[string]int // run id → subagents in flight
}

func isAgentTool(tool string) bool { return tool == "Agent" || tool == "Task" }

// start reserves a slot for a subagent call and returns "" or why it is refused.
// Calls to other tools pass.
func (g *agentGuard) start(runID string, in hookapi.Input, limits []claude.Limit) string {
	if !isAgentTool(in.ToolName) {
		return ""
	}
	if in.AgentID != "" {
		return "Субагентам нельзя запускать других субагентов. Делай сам, по порядку."
	}
	for _, l := range limits {
		limit := slowdownLimit(time.Now())
		if l.Window == "five_hour" && l.Utilization >= limit {
			return fmt.Sprintf("Лимит за 5 часов уже %.0f%% (порог %.0f%%): новых субагентов не запускай. "+
				"Доделывай сам, коротко, или скажи человеку, что нужно подождать сброса.", l.Utilization, limit)
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.running == nil {
		g.running = map[string]int{}
	}
	if g.running[runID] >= maxSubagents {
		return fmt.Sprintf("Уже работает %d субагента — это максимум. Дождись их, потом запускай следующего; "+
			"или раздели работу на меньшее число агентов.", maxSubagents)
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
