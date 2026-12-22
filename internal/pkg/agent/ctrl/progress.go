package ctrl

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"app/internal/pkg/agent/ent"
)

// "че как?" while the agent is busy: answered right away from what the run
// has done so far, without interrupting it or waiting for the queue.
var statusRe = regexp.MustCompile(`(?i)(^|[^\p{L}])(че|чё|что)\s+(как|там|по|с)|как\s+(дела|там|оно|успехи|продвиж\p{L}*|прогресс|идёт|идет|поживаешь)|ну\s+(что|как)|(^|[^\p{L}-])(статус|прогресс|скоро|готово)([^\p{L}-]|$)|(^|[^\p{L}])(делаешь|работаешь|занимаешься|продолжаешь|жив|живой|завис\p{L}*|молчишь|игнор\p{L}*)([^\p{L}-]|$)|ты\s+(тут|здесь|там|на\s+месте|идёшь|идешь)|идёт\s+(ли\s+)?(процесс|работа)|идет\s+(ли\s+)?(процесс|работа)|долго\s+ещ[её]|ещ[её]\s+долго|how('s|\s+is)?\s+it\s+going|status|progress|^\s*(ну|и|эй|алло|\?+)\s*\?*\s*$`)

const maxStatusWords = 7

func isStatusQuestion(text string) bool {
	n := len(strings.Fields(text))
	return n > 0 && n <= maxStatusWords && statusRe.MatchString(text)
}

const maxQuestionWords = 12

// isShortQuestion is a brief message ending in "?": while the agent is busy it
// gets the progress as a courtesy, even if it is not a status question.
func isShortQuestion(text string) bool {
	n := len(strings.Fields(text))
	return n > 0 && n <= maxQuestionWords && strings.HasSuffix(strings.TrimSpace(text), "?")
}

func progressText(p ent.Progress) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Работаю над «%s» уже %s", truncateRunes(oneLine(p.Task), 80), p.Elapsed.Round(time.Second))
	if p.Steps > 0 {
		fmt.Fprintf(&b, ", шагов: %d", p.Steps)
	}
	b.WriteString(".")
	if p.Tool != "" {
		last := p.Tool
		if p.Summary != "" {
			last += ": " + p.Summary
		}
		fmt.Fprintf(&b, "\nСейчас: `%s`", strings.ReplaceAll(truncateRunes(last, 120), "`", "'"))
	}
	if p.Said != "" {
		fmt.Fprintf(&b, "\nПоследнее, что отметил: %s", truncateRunes(oneLine(p.Said), 300))
	}
	if p.Queued > 0 {
		fmt.Fprintf(&b, "\nВ очереди ещё: %d.", p.Queued)
	}
	return b.String()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// isBareStatus is the single word "статус" (or status): the same as /status.
func isBareStatus(text string) bool {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(text), "?!.")) {
	case "статус", "status":
		return true
	}
	return false
}

// statusReply is the answer to /status, the status button and the word
// "статус": what the run is doing if busy, else the general status.
func (c *AgentController) statusReply(key ent.TopicKey) string {
	if p := c.svc.Progress(key); p.Busy {
		return c.progressReply(context.Background(), p)
	}
	return c.status(key)
}

// progressReply is the answer to "how is it going": a plain-words summary of
// the recent steps, with the numbers; the raw step if the model is unavailable.
func (c *AgentController) progressReply(ctx context.Context, p ent.Progress) string {
	why := c.svc.Explain(ctx, p)
	if why == "" {
		return progressText(p)
	}
	var b strings.Builder
	b.WriteString(why)
	fmt.Fprintf(&b, "\n\nВ работе %s, шагов: %d.", p.Elapsed.Round(time.Second), p.Steps)
	if p.Queued > 0 {
		fmt.Fprintf(&b, " В очереди ещё: %d.", p.Queued)
	}
	return b.String()
}
