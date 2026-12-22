package svc

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"app/internal/core/telegram"
	"app/internal/pkg/agent/ent"
)

// alertThread is the topic for reports about stalls and failures: found by
// name, else created once and remembered in the state dir. 0 if alerts are off
// or the topic can't be made.
func (s *AgentService) alertThread(ctx context.Context) int {
	if s.cfg.AlertTopic == "" {
		return 0
	}
	s.alertMu.Lock()
	defer s.alertMu.Unlock()
	file := filepath.Join(s.cfg.StateDir, "alert-thread")
	if b, err := os.ReadFile(file); err == nil {
		if id, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && id > 0 {
			return id
		}
	}
	id := s.repo.ThreadByName(s.cfg.TelegramChatID, s.cfg.AlertTopic)
	if id == 0 {
		var err error
		if id, err = s.msg.Client().CreateTopic(ctx, s.cfg.TelegramChatID, s.cfg.AlertTopic); err != nil {
			s.log.Error("create alert topic", "err", err)
			return 0
		}
	}
	_ = os.WriteFile(file, []byte(strconv.Itoa(id)), 0o666)
	return id
}

// Alert tells the alert topic that work in the topic of m stopped, stalled or
// failed, so nobody has to find out by waiting for an answer that never comes.
func (s *AgentService) Alert(ctx context.Context, m *telegram.Message, task, what string) {
	thread := s.alertThread(ctx)
	if thread == 0 || m.Thread() == thread {
		return
	}
	name := s.repo.TopicName(ent.KeyOf(m))
	if name == "" {
		name = "General"
	}
	task = strings.Join(strings.Fields(strings.TrimPrefix(task, continueNote)), " ")
	text := fmt.Sprintf("%s\nТема: %s\nЗадача: %s", what, name, truncate(task, 120))
	if _, err := s.msg.Client().SendMessage(ctx, telegram.SendMessageParams{
		ChatID: s.cfg.TelegramChatID, MessageThreadID: thread, Text: text,
		LinkPreview: &telegram.LinkPreviewOptions{IsDisabled: true},
	}); err != nil {
		s.log.Error("send alert", "err", err)
	}
}
