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
	if g.start("r", hookapi.Input{ToolName: "Bash"}, nil, false) != "" {
		t.Fatal("other tools pass")
	}
	if g.start("r", agent, nil, false) != "" || g.start("r", agent, nil, false) != "" {
		t.Fatal("two subagents pass")
	}
	if g.start("r", agent, nil, false) == "" {
		t.Fatal("third must be refused")
	}
	if g.start("other", agent, nil, false) != "" {
		t.Fatal("another run has its own slots")
	}
	g.done("r", "Agent")
	if g.start("r", agent, nil, false) != "" {
		t.Fatal("slot freed")
	}
	if !strings.Contains(g.start("x", hookapi.Input{ToolName: "Task", AgentID: "a1"}, nil, false), "Субагентам") {
		t.Fatal("nested refused")
	}
	old := slowdownOffUntil
	defer func() { slowdownOffUntil = old }()
	slowdownOffUntil = time.Now().Add(time.Hour)
	if g.start("w", agent, []claude.Limit{{Window: "five_hour", Utilization: 99}}, false) != "" {
		t.Fatal("threshold waived for now")
	}
	slowdownOffUntil = time.Now().Add(-time.Hour)
	hot := []claude.Limit{{Window: "five_hour", Utilization: 61}}
	if g.start("y", agent, hot, false) == "" {
		t.Fatal("refused above threshold")
	}
}

func TestAgentGuardFastTopic(t *testing.T) {
	if !fastTopic("Bronda Проверка Правок") || fastTopic("Bronda Research") {
		t.Fatal("fastTopic matches the wrong topics")
	}
	var g agentGuard
	agent := hookapi.Input{ToolName: "Agent"}
	hot := []claude.Limit{{Window: "five_hour", Utilization: 99}}
	for i := 0; i < maxSubagentsFast; i++ {
		if g.start("f", agent, hot, true) != "" {
			t.Fatalf("agent %d refused", i)
		}
	}
	if g.start("f", agent, hot, true) == "" {
		t.Fatal("cap not enforced")
	}
}
