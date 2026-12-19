package claude

import (
	"encoding/json"
	"testing"
)

func TestBackgroundAgent(t *testing.T) {
	id, d, ok := backgroundAgent("Agent", "t1", json.RawMessage(`{"run_in_background":true,"description":"ресёрч"}`))
	if !ok || id != "t1" || d != "ресёрч" {
		t.Fatalf("got %q %q %v", id, d, ok)
	}
	if _, _, ok := backgroundAgent("Agent", "t2", json.RawMessage(`{"description":"x"}`)); ok {
		t.Fatal("foreground agent counted")
	}
	if _, _, ok := backgroundAgent("Bash", "t3", json.RawMessage(`{"run_in_background":true}`)); ok {
		t.Fatal("bash counted")
	}
}
