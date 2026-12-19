package chat

import (
	"context"
	"encoding/json"
	"strings"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/ai/providers"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/tools"
)

const maxStepsMessage = "দুঃখিত, প্রয়োজনীয় তথ্য সংগ্রহের সর্বোচ্চ সীমায় পৌঁছে গেছে, তাই এই মুহূর্তে সম্পূর্ণ উত্তর দেওয়া সম্ভব হচ্ছে না।"

func (e *Engine) toolSpecs() []providers.Tool {
	if e.reg == nil {
		return nil
	}
	all := e.reg.List()
	out := make([]providers.Tool, 0, len(all))
	for _, t := range all {
		out = append(out, providers.Tool{
			Type:     "function",
			Function: providers.ToolSpec{Name: t.Name, Description: t.Description, Parameters: t.Schema},
		})
	}
	return out
}

func (e *Engine) emitTool(payload events.AIToolPayload) {
	e.bus.Emit(events.AITool, payload)
}

func (e *Engine) emitDone(p events.AIDonePayload) {
	if p.Citations == nil {
		p.Citations = []events.AICitation{}
	}
	e.bus.Emit(events.AIDone, p)
}

func (e *Engine) runChat(ctx context.Context, session Session, client Completer, model, screenContext string) {
	msgs, err := e.ListMessages(session.ID)
	if err != nil {
		e.emitDone(events.AIDonePayload{SessionID: session.ID, Status: StatusError, Error: err.Error()})
		return
	}
	history := providerHistory(msgs)
	system := e.SystemPrompt(screenContext)
	toolDefs := e.toolSpecs()
	var citations []events.AICitation

	for step := 0; step < e.maxSteps; step++ {
		if ctx.Err() != nil {
			e.emitDone(events.AIDonePayload{SessionID: session.ID, Status: StatusStopped})
			return
		}
		req := providers.ChatRequest{
			Model:      model,
			Messages:   append([]providers.Message{{Role: "system", Content: system}}, history...),
			Tools:      toolDefs,
			ToolChoice: "auto",
		}
		var streamed strings.Builder
		res, callErr := client.ChatStream(ctx, req, func(delta string) {
			streamed.WriteString(delta)
			e.bus.Emit(events.AIStreamDelta, events.AIDeltaPayload{SessionID: session.ID, Delta: delta})
		})
		if callErr != nil {
			partial := strings.TrimSpace(streamed.String())
			if ctx.Err() != nil || providers.CodeOf(callErr) == providers.CodeCancelled {
				var msgID int64
				if partial != "" {
					if m, aerr := e.AppendMessage(Message{SessionID: session.ID, Role: RoleAssistant, Content: partial, Status: StatusStopped}); aerr == nil {
						msgID = m.ID
					}
				}
				e.emitDone(events.AIDonePayload{SessionID: session.ID, MessageID: msgID, Content: partial, Status: StatusStopped})
				return
			}
			var msgID int64
			if partial != "" {
				if m, aerr := e.AppendMessage(Message{SessionID: session.ID, Role: RoleAssistant, Content: partial, Status: StatusError}); aerr == nil {
					msgID = m.ID
				}
			}
			e.emitDone(events.AIDonePayload{SessionID: session.ID, MessageID: msgID, Content: partial, Status: StatusError, Error: callErr.Error()})
			return
		}
		content := res.Content
		if strings.TrimSpace(content) == "" && streamed.Len() > 0 {
			content = streamed.String()
		}
		if len(res.ToolCalls) == 0 {
			cites := DedupeCitations(citations)
			msg, aerr := e.AppendMessage(Message{SessionID: session.ID, Role: RoleAssistant, Content: content, Status: StatusDone, Citations: cites})
			if aerr != nil {
				e.emitDone(events.AIDonePayload{SessionID: session.ID, Status: StatusError, Error: aerr.Error()})
				return
			}
			e.emitDone(events.AIDonePayload{SessionID: session.ID, MessageID: msg.ID, Content: content, Citations: cites, Status: StatusDone})
			return
		}
		if _, aerr := e.AppendMessage(Message{SessionID: session.ID, Role: RoleAssistant, Content: content, ToolCalls: res.ToolCalls, Status: StatusDone}); aerr != nil {
			e.emitDone(events.AIDonePayload{SessionID: session.ID, Status: StatusError, Error: aerr.Error()})
			return
		}
		history = append(history, providers.Message{Role: "assistant", Content: content, ToolCalls: res.ToolCalls})
		for _, tc := range res.ToolCalls {
			if ctx.Err() != nil {
				e.emitDone(events.AIDonePayload{SessionID: session.ID, Status: StatusStopped})
				return
			}
			toolMsg := e.executeToolCall(ctx, session, tc, &citations)
			history = append(history, providers.Message{Role: "tool", ToolCallID: tc.ID, Name: tc.Function.Name, Content: toolMsg.ToolResult})
		}
	}
	msg, aerr := e.AppendMessage(Message{SessionID: session.ID, Role: RoleAssistant, Content: maxStepsMessage, Status: StatusError, Citations: DedupeCitations(citations)})
	var id int64
	if aerr == nil {
		id = msg.ID
	}
	e.emitDone(events.AIDonePayload{SessionID: session.ID, MessageID: id, Content: maxStepsMessage, Citations: DedupeCitations(citations), Status: StatusError, Error: "max tool steps reached"})
}

func (e *Engine) executeToolCall(ctx context.Context, session Session, tc providers.ToolCall, citations *[]events.AICitation) Message {
	name := tc.Function.Name
	args := map[string]any{}
	if raw := strings.TrimSpace(tc.Function.Arguments); raw != "" && raw != "null" {
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			env := tools.Envelope{OK: false, Error: "invalid arguments JSON: " + err.Error()}
			e.emitTool(events.AIToolPayload{SessionID: session.ID, ToolName: name, Kind: string(tools.KindRead), Status: "failed", Error: env.Error})
			return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: raw, ToolResult: envJSON(env), ApprovalStatus: ApprovalNone, Status: StatusDone})
		}
	}
	if args == nil {
		args = map[string]any{}
	}
	if e.reg == nil {
		env := tools.Envelope{OK: false, Error: "tool registry is not configured"}
		return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: jsonOf(args), ToolResult: envJSON(env), ApprovalStatus: ApprovalNone, Status: StatusDone})
	}
	t, err := e.reg.Get(name)
	if err != nil {
		env := tools.Envelope{OK: false, Error: "unknown tool: " + name}
		e.emitTool(events.AIToolPayload{SessionID: session.ID, ToolName: name, Kind: string(tools.KindRead), Status: "failed", Args: args, Error: env.Error})
		return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: jsonOf(args), ToolResult: envJSON(env), ApprovalStatus: ApprovalNone, Status: StatusDone})
	}
	kind := string(t.Kind)
	e.emitTool(events.AIToolPayload{SessionID: session.ID, ToolName: name, Kind: kind, Status: "running", Args: args})
	if verr := tools.Validate(t.Schema, args); verr != nil {
		env := tools.Envelope{OK: false, Error: "invalid arguments: " + verr.Error()}
		e.emitTool(events.AIToolPayload{SessionID: session.ID, ToolName: name, Kind: kind, Status: "failed", Args: args, Error: env.Error})
		return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: jsonOf(args), ToolResult: envJSON(env), ApprovalStatus: ApprovalNone, Status: StatusDone})
	}

	var env tools.Envelope
	var auditID int64
	approval := ApprovalNone
	if t.Kind == tools.KindRead {
		env = e.reg.Call(ctx, name, args)
	} else {
		needsApproval := t.Kind == tools.KindDelete || !session.AutoApprove
		if needsApproval {
			title, summary := name, t.Description
			if e.guard != nil {
				title, summary = e.guard.Describe(name, args)
			}
			reqID, ch := e.approvals.Request(events.AIApprovalPayload{
				SessionID: session.ID, ToolName: name, Kind: kind, Title: title, Summary: summary, Args: args,
			})
			e.bus.Emit(events.AIApprovalReq, events.AIApprovalPayload{
				ID: reqID, SessionID: session.ID, ToolName: name, Kind: kind, Title: title, Summary: summary, Args: args,
			})
			approved := false
			select {
			case approved = <-ch:
				if ctx.Err() != nil {
					// The run was stopped while the decision was in flight;
					// treat it as cancelled rather than rejected.
					e.bus.Emit(events.AIApprovalDone, events.AIApprovalResolvedPayload{ID: reqID, SessionID: session.ID, Approved: false})
					env = tools.Envelope{OK: false, Error: "action cancelled by user"}
					e.emitTool(events.AIToolPayload{SessionID: session.ID, ToolName: name, Kind: kind, Status: "cancelled", Args: args, Error: env.Error})
					return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: jsonOf(args), ToolResult: envJSON(env), ApprovalStatus: ApprovalRejected, Status: StatusStopped})
				}
				e.bus.Emit(events.AIApprovalDone, events.AIApprovalResolvedPayload{ID: reqID, SessionID: session.ID, Approved: approved})
			case <-ctx.Done():
				e.approvals.Forget(reqID)
				e.bus.Emit(events.AIApprovalDone, events.AIApprovalResolvedPayload{ID: reqID, SessionID: session.ID, Approved: false})
				env = tools.Envelope{OK: false, Error: "action cancelled by user"}
				e.emitTool(events.AIToolPayload{SessionID: session.ID, ToolName: name, Kind: kind, Status: "cancelled", Args: args, Error: env.Error})
				return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: jsonOf(args), ToolResult: envJSON(env), ApprovalStatus: ApprovalRejected, Status: StatusStopped})
			}
			if !approved {
				if e.guard != nil {
					_, _ = e.guard.Reject(context.Background(), guard.ActorAI, session.ID, name, args)
				}
				env = tools.Envelope{OK: false, Error: "User rejected this action"}
				e.emitTool(events.AIToolPayload{SessionID: session.ID, ToolName: name, Kind: kind, Status: "rejected", Args: args, Error: env.Error})
				return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: jsonOf(args), ToolResult: envJSON(env), ApprovalStatus: ApprovalRejected, Status: StatusDone})
			}
			approval = ApprovalApproved
		}
		if e.guard != nil {
			env, auditID = e.guard.Run(ctx, guard.ActorAI, session.ID, name, args)
		} else {
			env = e.reg.Call(ctx, name, args)
		}
	}
	toolStatus := "done"
	if !env.OK {
		toolStatus = "failed"
	}
	e.emitTool(events.AIToolPayload{SessionID: session.ID, ToolName: name, Kind: kind, Status: toolStatus, Args: args, Result: env.Data, Error: env.Error, AuditID: auditID})
	if env.OK {
		*citations = MergeCitations(*citations, ExtractCitations(name, env.Data))
	}
	if approval == ApprovalApproved {
		// Keep approved status visible on the persisted tool message.
		return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: jsonOf(args), ToolResult: envJSON(env), ApprovalStatus: ApprovalApproved, Status: StatusDone})
	}
	return e.saveToolMessage(Message{SessionID: session.ID, Role: RoleTool, ToolCallID: tc.ID, ToolName: name, ToolArgs: jsonOf(args), ToolResult: envJSON(env), ApprovalStatus: approval, Status: StatusDone})
}

func (e *Engine) saveToolMessage(m Message) Message {
	if m.ApprovalStatus == "" {
		m.ApprovalStatus = ApprovalNone
	}
	if m.Status == "" {
		m.Status = StatusDone
	}
	saved, err := e.AppendMessage(m)
	if err != nil {
		return m
	}
	return saved
}

func envJSON(env tools.Envelope) string {
	b, err := json.Marshal(env)
	if err != nil {
		return `{"ok":false,"error":"cannot encode result"}`
	}
	return string(b)
}

func jsonOf(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
