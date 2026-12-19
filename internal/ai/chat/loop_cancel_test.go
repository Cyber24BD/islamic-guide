package chat

import (
	"errors"
	"strings"
	"testing"
	"time"

	"islamic-guide/internal/ai/providers"
	"islamic-guide/internal/kernel/events"
)

func TestStopCancelsStreamAndApproval(t *testing.T) {
	env := newTestEnv(t, 0)
	entered := make(chan struct{})
	env.fc.steps = []fakeStep{{entered: entered, wait: make(chan struct{}), deltas: []string{"কখনো নয়"}}}
	sess, _ := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	if err := env.eng.Send(sess.ID, "গল্প বলুন", ""); err != nil {
		t.Fatal(err)
	}
	if err := env.eng.Send(sess.ID, "আবার", ""); !errors.Is(err, ErrBusy) {
		t.Fatalf("busy err = %v", err)
	}
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("stream did not start")
	}
	if !env.eng.Active(sess.ID) {
		t.Fatal("session should be active")
	}
	_ = env.eng.Stop(sess.ID)
	done := env.waitDone(t, sess.ID)
	if done.Status != StatusStopped {
		t.Fatalf("done = %+v", done)
	}
	env.eng.Wait(sess.ID)
	if env.eng.Active(sess.ID) {
		t.Fatal("session should be inactive after stop")
	}

	// Stop while waiting for approval rejects the pending request.
	env2 := newTestEnv(t, 0)
	env2.registerWriteTools()
	env2.fc.steps = []fakeStep{{calls: []providers.ToolCall{toolCall("c1", "journal_create", `{"title":"অপেক্ষা"}`)}}}
	sess2, _ := env2.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	got := make(chan events.AIApprovalPayload, 1)
	env2.bus.Subscribe(events.AIApprovalReq, func(name string, payload any) {
		got <- payload.(events.AIApprovalPayload)
	})
	if err := env2.eng.Send(sess2.ID, "লিখুন", ""); err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-got:
		if len(env2.eng.PendingApprovals(sess2.ID)) != 1 {
			t.Fatal("approval should be pending")
		}
		_ = env2.eng.Stop(sess2.ID)
		_ = p
	case <-time.After(3 * time.Second):
		t.Fatal("approval request not emitted")
	}
	done2 := env2.waitDone(t, sess2.ID)
	if done2.Status != StatusStopped {
		t.Fatalf("cancelled approval done = %+v", done2)
	}
	env2.eng.Wait(sess2.ID)
	if len(env2.eng.PendingApprovals(0)) != 0 {
		t.Fatal("pending approvals should be cleared after stop")
	}
	rows, _ := env2.grd.List(10, 0)
	if len(rows) != 0 {
		t.Fatalf("cancelled tool call must not call handler or audit: %+v", rows)
	}
}

func TestMaxStepsAndProviderError(t *testing.T) {
	env := newTestEnv(t, 3)
	env.registerReadTool()
	for i := 0; i < 5; i++ {
		env.fc.steps = append(env.fc.steps, fakeStep{calls: []providers.ToolCall{toolCall("c", "quran_search", `{"query":"x"}`)}})
	}
	sess, _ := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	if err := env.eng.Send(sess.ID, "সীমাহীন খোঁজ", ""); err != nil {
		t.Fatal(err)
	}
	done := env.waitDone(t, sess.ID)
	if done.Status != StatusError || !strings.Contains(done.Content, "সর্বোচ্চ সীমা") || len(env.fc.requests()) != 3 {
		t.Fatalf("done=%+v requests=%d", done, len(env.fc.requests()))
	}
	detail, _ := env.eng.SessionDetail(sess.ID)
	last := detail.Messages[len(detail.Messages)-1]
	if last.Status != StatusError || !strings.Contains(last.Content, "সর্বোচ্চ সীমা") {
		t.Fatalf("last message = %+v", last)
	}

	env2 := newTestEnv(t, 0)
	env2.fc.steps = []fakeStep{{deltas: []string{"আংশিক"}, err: &providers.Error{Code: providers.CodeServer, Message: "boom"}}}
	sess2, _ := env2.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	if err := env2.eng.Send(sess2.ID, "পরীক্ষা", ""); err != nil {
		t.Fatal(err)
	}
	done2 := env2.waitDone(t, sess2.ID)
	if done2.Status != StatusError || done2.Error == "" || done2.Content != "আংশিক" || done2.MessageID == 0 {
		t.Fatalf("error done = %+v", done2)
	}
}

func TestSendValidationAndProviderErrors(t *testing.T) {
	env := newTestEnv(t, 0)
	sess, _ := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	if err := env.eng.Send(sess.ID, "   ", ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("empty err = %v", err)
	}
	if err := env.eng.Send(sess.ID, strings.Repeat("ক", maxMessageRunes+1), ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("long err = %v", err)
	}
	if err := env.eng.Send(9999, "সালাম", ""); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("missing session err = %v", err)
	}
	disabled, _ := env.eng.CreateSession(SessionInput{ProviderID: 99})
	if err := env.eng.Send(disabled.ID, "সালাম", ""); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("disabled provider err = %v", err)
	}
	noModel, _ := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: ""})
	if err := env.eng.Send(noModel.ID, "সালাম", ""); err != nil {
		t.Fatalf("default model should be used: %v", err)
	}
	env.waitDone(t, noModel.ID)
}

func TestToolArgumentErrorsAreReportedToModel(t *testing.T) {
	env := newTestEnv(t, 0)
	env.registerReadTool()
	env.fc.steps = []fakeStep{
		{calls: []providers.ToolCall{
			toolCall("c1", "quran_search", `{"query":`),
			toolCall("c2", "quran_search", `{}`),
			toolCall("c3", "no_such_tool", `{}`),
		}},
		{content: "দুঃখিত"},
	}
	sess, _ := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	if err := env.eng.Send(sess.ID, "ভুল কল", ""); err != nil {
		t.Fatal(err)
	}
	done := env.waitDone(t, sess.ID)
	if done.Status != StatusDone {
		t.Fatalf("done = %+v", done)
	}
	reqs := env.fc.requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d", len(reqs))
	}
	msgs := reqs[1].Messages
	tail := msgs[len(msgs)-3:]
	for i, want := range []string{"invalid arguments JSON", "invalid arguments", "unknown tool"} {
		if tail[i].Role != "tool" || !strings.Contains(tail[i].Content, want) || !strings.Contains(tail[i].Content, `"ok":false`) {
			t.Fatalf("tool error %d = %s", i, tail[i].Content)
		}
	}
	failed := env.eventsNamed(events.AITool)
	failedCount := 0
	for _, ev := range failed {
		p := ev.(events.AIToolPayload)
		if p.Status == "failed" {
			failedCount++
		} else if p.Status != "running" {
			t.Fatalf("unexpected tool status: %+v", p)
		}
	}
	if failedCount != 3 {
		t.Fatalf("failed tool events = %+v", failed)
	}
}
