package chat

import (
	"strings"
	"sync"
	"testing"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/ai/providers"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

func TestEngineStreamsAndCallsReadTool(t *testing.T) {
	env := newTestEnv(t, 0)
	env.registerReadTool()
	env.fc.steps = []fakeStep{
		{deltas: []string{"একটু ", "খুঁজি…"}, calls: []providers.ToolCall{toolCall("call_1", "quran_search", `{"query":"আয়াতুল কুরসি"}`)}},
		{deltas: []string{"আয়াতুল কুরসি হলো ", "২:২৫৫।"}},
	}
	sess, err := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.eng.Send(sess.ID, "আয়াতুল কুরসির অর্থ কী?", "কুরআন ২:২৫৫"); err != nil {
		t.Fatal(err)
	}
	done := env.waitDone(t, sess.ID)
	if done.Status != StatusDone || !strings.Contains(done.Content, "২:২৫৫") || done.MessageID == 0 {
		t.Fatalf("done = %+v", done)
	}
	if len(done.Citations) != 1 || done.Citations[0].Reference != "2:255" {
		t.Fatalf("done citations = %+v", done.Citations)
	}
	deltas := env.eventsNamed(events.AIStreamDelta)
	if len(deltas) != 4 {
		t.Fatalf("deltas = %+v", deltas)
	}
	toolEvts := env.eventsNamed(events.AITool)
	if len(toolEvts) < 2 {
		t.Fatalf("tool events = %+v", toolEvts)
	}
	first, _ := toolEvts[0].(events.AIToolPayload)
	last, _ := toolEvts[1].(events.AIToolPayload)
	if first.Status != "running" || last.Status != "done" || last.ToolName != "quran_search" || last.Kind != "read" {
		t.Fatalf("tool events = %+v / %+v", first, last)
	}
	reqs := env.fc.requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d", len(reqs))
	}
	if reqs[0].Messages[0].Role != "system" || !strings.Contains(reqs[0].Messages[0].Content, "কুরআন ২:২৫৫") {
		t.Fatalf("system prompt = %+v", reqs[0].Messages[0])
	}
	if len(reqs[0].Tools) != 1 || reqs[0].Tools[0].Function.Name != "quran_search" {
		t.Fatalf("tool defs = %+v", reqs[0].Tools)
	}
	lastReq := reqs[1]
	toolMsg := lastReq.Messages[len(lastReq.Messages)-1]
	if toolMsg.Role != "tool" || toolMsg.ToolCallID != "call_1" || !strings.Contains(toolMsg.Content, `"ok":true`) {
		t.Fatalf("tool message = %+v", toolMsg)
	}
	if len(env.eventsNamed(events.AIApprovalReq)) != 0 {
		t.Fatal("read tool must not ask approval")
	}
	detail, _ := env.eng.SessionDetail(sess.ID)
	roles := []string{}
	for _, m := range detail.Messages {
		roles = append(roles, m.Role)
	}
	if strings.Join(roles, ",") != "user,assistant,tool,assistant" {
		t.Fatalf("roles = %v", roles)
	}
	final := detail.Messages[len(detail.Messages)-1]
	if final.Status != StatusDone || len(final.Citations) != 1 || final.Citations[0].Reference != "2:255" {
		t.Fatalf("final message = %+v", final)
	}
	for _, m := range detail.Messages {
		if m.Role == RoleTool && (m.ToolName != "quran_search" || m.ToolCallID != "call_1") {
			t.Fatalf("tool message persisted wrong: %+v", m)
		}
	}
}

func TestWriteToolApprovalApprove(t *testing.T) {
	env := newTestEnv(t, 0)
	calls := env.registerWriteTools()
	env.fc.steps = []fakeStep{
		{calls: []providers.ToolCall{toolCall("call_w", "journal_create", `{"title":"পরীক্ষা"}`)}},
		{content: "জার্নাল এন্ট্রি তৈরি হয়েছে।"},
	}
	sess, _ := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	env.bus.Subscribe(events.AIApprovalReq, func(name string, payload any) {
		p := payload.(events.AIApprovalPayload)
		if p.Title != "জার্নাল এন্ট্রি তৈরি" || !strings.Contains(p.Summary, "পরীক্ষা") || p.Kind != "write" {
			t.Errorf("approval payload = %+v", p)
		}
		if err := env.eng.Approve(p.ID, true); err != nil {
			t.Errorf("approve: %v", err)
		}
	})
	if err := env.eng.Send(sess.ID, "জার্নালে লিখুন", ""); err != nil {
		t.Fatal(err)
	}
	done := env.waitDone(t, sess.ID)
	if done.Status != StatusDone || *calls != 1 {
		t.Fatalf("done=%+v calls=%d", done, *calls)
	}
	resolved := env.eventsNamed(events.AIApprovalDone)
	if len(resolved) != 1 || !resolved[0].(events.AIApprovalResolvedPayload).Approved {
		t.Fatalf("resolved = %+v", resolved)
	}
	rows, err := env.grd.List(10, 0)
	if err != nil || len(rows) != 1 {
		t.Fatalf("audit rows = %+v err=%v", rows, err)
	}
	row := rows[0]
	if row.Actor != guard.ActorAI || row.ToolName != "journal_create" || row.Kind != "write" || row.Status != guard.StatusApplied || row.EntityID != 7 || row.SessionID != sess.ID {
		t.Fatalf("audit row = %+v", row)
	}
	if row.BeforeJSON != nil || row.AfterJSON == nil || !strings.Contains(*row.AfterJSON, "পরীক্ষা") {
		t.Fatalf("audit snapshots = before:%v after:%v", row.BeforeJSON, row.AfterJSON)
	}
	if err := env.eng.Approve("apr_missing", true); err == nil {
		t.Fatal("approving unknown request must fail")
	}
}

func TestWriteToolApprovalReject(t *testing.T) {
	env := newTestEnv(t, 0)
	calls := env.registerWriteTools()
	env.fc.steps = []fakeStep{
		{calls: []providers.ToolCall{toolCall("call_w", "journal_create", `{"title":"নাকি"}`)}},
		{content: "ঠিক আছে, তৈরি করা হয়নি।"},
	}
	sess, _ := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto"})
	env.bus.Subscribe(events.AIApprovalReq, func(name string, payload any) {
		p := payload.(events.AIApprovalPayload)
		if err := env.eng.Approve(p.ID, false); err != nil {
			t.Errorf("reject: %v", err)
		}
	})
	if err := env.eng.Send(sess.ID, "লিখুন", ""); err != nil {
		t.Fatal(err)
	}
	done := env.waitDone(t, sess.ID)
	if done.Status != StatusDone || *calls != 0 {
		t.Fatalf("done=%+v calls=%d", done, *calls)
	}
	reqs := env.fc.requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d", len(reqs))
	}
	toolMsg := reqs[1].Messages[len(reqs[1].Messages)-1]
	if toolMsg.Role != "tool" || !strings.Contains(toolMsg.Content, "User rejected this action") || !strings.Contains(toolMsg.Content, `"ok":false`) {
		t.Fatalf("rejected tool message = %+v", toolMsg)
	}
	rows, _ := env.grd.List(10, 0)
	if len(rows) != 1 || rows[0].Status != guard.StatusRejected || rows[0].EntityID != 0 {
		t.Fatalf("audit rows = %+v", rows)
	}
	detail, _ := env.eng.SessionDetail(sess.ID)
	for _, m := range detail.Messages {
		if m.Role == RoleTool && (m.ApprovalStatus != ApprovalRejected || !strings.Contains(m.ToolResult, "User rejected this action")) {
			t.Fatalf("tool message = %+v", m)
		}
	}
}

func TestAutoApproveSkipsWriteApprovalButNeverDelete(t *testing.T) {
	env := newTestEnv(t, 0)
	calls := env.registerWriteTools()
	env.fc.steps = []fakeStep{
		{calls: []providers.ToolCall{toolCall("c1", "journal_create", `{"title":"স্বয়ংক্রিয়"}`)}},
		{calls: []providers.ToolCall{toolCall("c2", "journal_delete", `{"id":7}`)}},
		{content: "সব সম্পন্ন।"},
	}
	sess, _ := env.eng.CreateSession(SessionInput{ProviderID: 1, Model: "auto", AutoApprove: true})
	var approvals []events.AIApprovalPayload
	var mu sync.Mutex
	env.bus.Subscribe(events.AIApprovalReq, func(name string, payload any) {
		p := payload.(events.AIApprovalPayload)
		mu.Lock()
		approvals = append(approvals, p)
		mu.Unlock()
		_ = env.eng.Approve(p.ID, true)
	})
	if err := env.eng.Send(sess.ID, "তৈরি করে মুছে ফেলুন", ""); err != nil {
		t.Fatal(err)
	}
	done := env.waitDone(t, sess.ID)
	if done.Status != StatusDone || *calls != 2 {
		t.Fatalf("done=%+v calls=%d", done, *calls)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(approvals) != 1 || approvals[0].ToolName != "journal_delete" || approvals[0].Kind != "delete" {
		t.Fatalf("approvals = %+v", approvals)
	}
	rows, _ := env.grd.List(10, 0)
	if len(rows) != 2 {
		t.Fatalf("audit rows = %+v", rows)
	}
	var createRow, deleteRow *store.AuditRow
	for i := range rows {
		switch rows[i].ToolName {
		case "journal_create":
			createRow = &rows[i]
		case "journal_delete":
			deleteRow = &rows[i]
		}
	}
	if createRow == nil || deleteRow == nil || deleteRow.EntityID != 7 || createRow.Status != guard.StatusApplied || deleteRow.Status != guard.StatusApplied {
		t.Fatalf("audit rows = %+v", rows)
	}
}
