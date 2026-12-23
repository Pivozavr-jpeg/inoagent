package svc

import (
	"strings"
	"testing"
	"time"

	"app/internal/core/claude"
	"app/internal/core/hookapi"
)

func TestAgentGuard(t *testing.T) {
	var g agentGuard
	agent := hookapi.Input{ToolName: "Agent"}
	if g.start("r", hookapi.Input{ToolName: "Bash"}, nil) != "" {
		t.Fatal("other tools pass")
	}
	if g.start("r", agent, nil) != "" || g.start("r", agent, nil) != "" {
		t.Fatal("two subagents pass")
	}
	if g.start("r", agent, nil) == "" {
		t.Fatal("third must be refused")
	}
	if g.start("other", agent, nil) != "" {
		t.Fatal("another run has its own slots")
	}
	g.done("r", "Agent")
	if g.start("r", agent, nil) != "" {
		t.Fatal("slot freed")
	}
	if !strings.Contains(g.start("x", hookapi.Input{ToolName: "Task", AgentID: "a1"}, nil), "Субагентам") {
		t.Fatal("nested refused")
	}
	old := earlyUntil
	defer func() { earlyUntil = old }()
	earlyUntil = time.Now().Add(time.Hour)
	if g.start("w", agent, []claude.Limit{{Window: "five_hour", Utilization: 55}}) == "" {
		t.Fatal("early threshold is 50")
	}
	earlyUntil = time.Now().Add(-time.Hour)
	if g.start("v", agent, []claude.Limit{{Window: "five_hour", Utilization: 55}}) != "" {
		t.Fatal("normal threshold is 60")
	}
	hot := []claude.Limit{{Window: "five_hour", Utilization: 61}}
	if g.start("y", agent, hot) == "" {
		t.Fatal("refused above threshold")
	}
}
