package app_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"islamic-guide/internal/ai/chat"
	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/features/journal"
	"islamic-guide/internal/kernel/events"
)

func TestAIChatWithRealToolsApprovalCitationsUndo(t *testing.T) {
	rt := startTestRuntime(t)
	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	rt.SetNow(func() time.Time { return now })
	mock := &mockLLM{responses: []string{
		sseTool("call_q", "quran_get_ayah", map[string]any{"surah": 2, "ayah": 255}),
		sseTool("call_j", "journal_create", map[string]any{"title": "AI জার্নাল", "body": "বিষয়বস্তু", "entryDate": "2026-12-20"}),
		sseText("আয়াতুল কুরসি ", "পাওয়া গেছে এবং জার্নাল তৈরি হয়েছে।"),
	}}
	srv := httptest.NewServer(http.HandlerFunc(mock.handler))
	defer srv.Close()
	prov := newMockProvider(t, rt.AI, srv.URL+"/v1", "sk-mock", "test-model")
	sess, err := rt.AI.CreateSession(chat.SessionInput{ProviderID: prov.ID, Model: "test-model"})
	if err != nil {
		t.Fatal(err)
	}
	var approvals []events.AIApprovalPayload
	approvalCh := make(chan events.AIApprovalPayload, 4)
	doneCh := make(chan events.AIDonePayload, 4)
	toolCh := make(chan events.AIToolPayload, 16)
	rt.Bus.Subscribe(events.AIApprovalReq, func(name string, payload any) {
		p := payload.(events.AIApprovalPayload)
		approvals = append(approvals, p)
		approvalCh <- p
		if err := rt.AI.Approve(p.ID, true); err != nil {
			t.Errorf("approve: %v", err)
		}
	})
	rt.Bus.Subscribe(events.AIDone, func(name string, payload any) {
		doneCh <- payload.(events.AIDonePayload)
	})
	rt.Bus.Subscribe(events.AITool, func(name string, payload any) {
		toolCh <- payload.(events.AIToolPayload)
	})

	if err := rt.AI.Send(sess.ID, "আয়াতুল কুরসি দেখে জার্নালে লিখুন", "কুরআন ২:২৫৫"); err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-approvalCh:
		if p.ToolName != "journal_create" || p.Kind != "write" || p.Title == "" || p.Summary == "" || p.SessionID != sess.ID {
			t.Fatalf("approval payload = %+v", p)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("approval request not received")
	}
	select {
	case done := <-doneCh:
		if done.SessionID != sess.ID || done.Status != chat.StatusDone || done.MessageID == 0 || len(done.Citations) == 0 {
			t.Fatalf("done = %+v", done)
		}
		if done.Citations[0].Kind != "quran" || done.Citations[0].Reference != "2:255" {
			t.Fatalf("done citations = %+v", done.Citations)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("done event not received")
	}
	rt.AI.Wait(sess.ID)
	if mock.callCount() != 3 {
		t.Fatalf("provider calls = %d", mock.callCount())
	}
	if len(approvals) != 1 {
		t.Fatalf("approvals = %+v", approvals)
	}
	// The third request must contain the grounded tool output for the model.
	third := mock.request(2)
	if third == nil {
		t.Fatal("missing third provider request")
	}
	msgs, _ := third["messages"].([]any)
	foundTool := false
	for _, raw := range msgs {
		m, _ := raw.(map[string]any)
		if m["role"] == "tool" {
			content, _ := m["content"].(string)
			if strings.Contains(content, `"ok":true`) && strings.Contains(content, "জার্নাল") {
				foundTool = true
			}
		}
	}
	if !foundTool {
		t.Fatalf("third request lacks tool result: %+v", msgs)
	}
	sys, _ := msgs[0].(map[string]any)
	if sys["role"] != "system" || !strings.Contains(fmt.Sprint(sys["content"]), "কুরআন ২:২৫৫") {
		t.Fatalf("system message missing context: %+v", sys)
	}

	detail, err := rt.AI.GetSession(sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Messages) != 6 || detail.Messages[5].Role != chat.RoleAssistant || detail.Messages[5].Content != "আয়াতুল কুরসি পাওয়া গেছে এবং জার্নাল তৈরি হয়েছে।" {
		t.Fatalf("detail messages = %d", len(detail.Messages))
	}
	if len(detail.Messages[5].Citations) != 1 || detail.Messages[5].Citations[0].Reference != "2:255" {
		t.Fatalf("final citations = %+v", detail.Messages[5].Citations)
	}
	if detail.Messages[4].ApprovalStatus != chat.ApprovalApproved || detail.Messages[4].ToolName != "journal_create" || detail.Messages[2].ToolName != "quran_get_ayah" {
		t.Fatalf("tool messages = %+v / %+v", detail.Messages[2], detail.Messages[4])
	}

	page, err := rt.Journal.List(journal.Filter{Page: 1, PageSize: 10})
	if err != nil || len(page.Items) != 1 || page.Items[0].Title != "AI জার্নাল" {
		t.Fatalf("journal page = %+v err=%v", page, err)
	}
	entryID := page.Items[0].ID
	rows, err := rt.AI.ListAudit(20, 0)
	if err != nil || len(rows) != 1 {
		t.Fatalf("audit rows = %+v err=%v", rows, err)
	}
	row := rows[0]
	if row.Actor != guard.ActorAI || row.Kind != "write" || row.Module != "journal" || row.Status != guard.StatusApplied || row.EntityID != entryID || row.SessionID != sess.ID {
		t.Fatalf("audit row = %+v", row)
	}
	// Tool events include the quran read and the journal write.
	var readDone, writeDone bool
	for len(toolCh) > 0 {
		ev := <-toolCh
		if ev.Status == "done" && ev.Kind == "read" && ev.ToolName == "quran_get_ayah" {
			readDone = true
		}
		if ev.Status == "done" && ev.Kind == "write" && ev.ToolName == "journal_create" && ev.AuditID == row.ID {
			writeDone = true
		}
	}
	if !readDone || !writeDone {
		t.Fatalf("tool events read=%v write=%v", readDone, writeDone)
	}

	// Undo removes the created entry and logs an undo audit row.
	if err := rt.AI.UndoAudit(row.ID); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if _, err := rt.Journal.Get(entryID); !errors.Is(err, journal.ErrNotFound) {
		t.Fatalf("entry should be deleted after undo, err=%v", err)
	}
	rows, _ = rt.AI.ListAudit(20, 0)
	if len(rows) != 2 {
		t.Fatalf("audit after undo = %+v", rows)
	}
	if rows[1].Status != guard.StatusUndone || rows[1].UndoneAt == nil {
		t.Fatalf("undone row = %+v", rows[1])
	}
	if rows[0].Actor != guard.ActorUser || rows[0].Kind != guard.KindUndo || rows[0].ToolName != "journal_create" {
		t.Fatalf("undo audit row = %+v", rows[0])
	}
	if err := rt.AI.UndoAudit(row.ID); err == nil {
		t.Fatal("second undo should fail")
	}
	if _, err := rt.AI.GetAudit(999999); err == nil {
		t.Fatal("missing audit row should fail")
	}
}

func TestAIDeleteRejectedThroughFacadeAlwaysAsks(t *testing.T) {
	rt := startTestRuntime(t)
	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	rt.SetNow(func() time.Time { return now })
	rt.Journal.SetClock(func() time.Time { return now })
	entry, err := rt.Journal.Create(journal.EntryInput{Title: "মুছবেন না", Body: "গুরুত্বপূর্ণ", EntryDate: "2026-12-20"})
	if err != nil {
		t.Fatal(err)
	}
	mock := &mockLLM{responses: []string{
		sseTool("call_d", "journal_delete", map[string]any{"id": entry.ID}),
		sseText("ঠিক আছে, মুছিনি।"),
	}}
	srv := httptest.NewServer(http.HandlerFunc(mock.handler))
	defer srv.Close()
	prov := newMockProvider(t, rt.AI, srv.URL+"/v1", "sk-mock", "test-model")
	// Auto-approve never bypasses delete approval.
	sess, err := rt.AI.CreateSession(chat.SessionInput{ProviderID: prov.ID, Model: "test-model", AutoApprove: true})
	if err != nil {
		t.Fatal(err)
	}
	approvalCh := make(chan events.AIApprovalPayload, 2)
	rt.Bus.Subscribe(events.AIApprovalReq, func(name string, payload any) {
		p := payload.(events.AIApprovalPayload)
		approvalCh <- p
		if err := rt.AI.Approve(p.ID, false); err != nil {
			t.Errorf("reject: %v", err)
		}
	})
	doneCh := make(chan events.AIDonePayload, 2)
	rt.Bus.Subscribe(events.AIDone, func(name string, payload any) {
		doneCh <- payload.(events.AIDonePayload)
	})
	if err := rt.AI.Send(sess.ID, "জার্নাল এন্ট্রিটি মুছে ফেলুন", ""); err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-approvalCh:
		if p.ToolName != "journal_delete" || p.Kind != "delete" || p.Title == "" {
			t.Fatalf("approval = %+v", p)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("delete approval not requested")
	}
	select {
	case done := <-doneCh:
		if done.Status != chat.StatusDone || done.Content != "ঠিক আছে, মুছিনি।" {
			t.Fatalf("done = %+v", done)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("done not received")
	}
	rt.AI.Wait(sess.ID)
	if _, err := rt.Journal.Get(entry.ID); err != nil {
		t.Fatalf("entry must still exist: %v", err)
	}
	second := mock.request(1)
	if second == nil {
		t.Fatal("missing second request")
	}
	msgs, _ := second["messages"].([]any)
	last, _ := msgs[len(msgs)-1].(map[string]any)
	content, _ := last["content"].(string)
	if last["role"] != "tool" || !strings.Contains(content, "User rejected this action") || !strings.Contains(content, `"ok":false`) {
		t.Fatalf("tool message to model = %+v", last)
	}
	rows, _ := rt.AI.ListAudit(10, 0)
	if len(rows) != 1 || rows[0].Status != guard.StatusRejected || rows[0].Kind != "delete" || rows[0].Actor != guard.ActorAI || rows[0].SessionID != sess.ID {
		t.Fatalf("audit rows = %+v", rows)
	}
	if entries, _ := rt.Journal.List(journal.Filter{Page: 1, PageSize: 10}); len(entries.Items) != 1 {
		t.Fatalf("journal entries = %+v", entries)
	}
}
