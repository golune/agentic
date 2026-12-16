package supervisor

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/golune/agentic/internal/session"
)

type object = map[string]any
type conversation struct {
	thread, turn, lastTurn  string
	resume                  string
	resuming, loading       bool
	startID                 int
	sessionCall, threadCall int
	streamed                map[string]bool
	seq                     int
	history                 []session.Message
	toolIndex               transcriptIndex
	approvals               []approval
}
type approval struct {
	created     int64
	kind        string
	questions   []session.Question
	id          json.RawMessage
	allow, deny string
	token       string
	text        string
}

func (p *process) writeRPC(msg object) error {
	if p.ACP() {
		msg["jsonrpc"] = "2.0"
	}
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	select {
	case p.in <- string(b) + "\n":
		return nil
	default:
		return errors.New("agent input queue full")
	}
}
func (p *process) call(method string, params object) error {
	next := p.rpc.seq + 1
	if err := p.writeRPC(object{"method": method, "id": next, "params": params}); err != nil {
		return err
	}
	p.rpc.seq = next
	return nil
}

// Inbound notifications have no caller to return a write error to. Stop
// accepting new work until restart and expose the failure in the transcript.
func (p *process) transportFailure(err error) {
	p.Status, p.Detail = "error", err.Error()
	p.Initializing, p.Busy = false, false
	if p.rpc != nil {
		p.expireAll()
	}
	if p.rpc != nil || p.room != nil {
		p.add("Error", "Agent transport · "+err.Error(), false)
	} else {
		p.Phase = "failed"
	}
}
func (p *process) initialize() {
	if p.ACP() {
		if err := p.call("initialize", object{"protocolVersion": 1, "clientCapabilities": object{}, "clientInfo": object{"name": "agentic", "version": "1"}}); err != nil {
			p.transportFailure(err)
			return
		}
		return
	}
	if err := p.call("initialize", object{"clientInfo": object{"name": "agentic", "title": "Agentic", "version": "1.0"}}); err != nil {
		p.transportFailure(err)
		return
	}
}
func prefixed(prefix, text string) string {
	if prefix == "" {
		return text
	}
	return prefix + "\n\n" + text
}

func (p *process) submit(visible, text string) error {
	a := p.rpc
	if a.thread == "" || p.Initializing {
		return errors.New("agent not ready")
	}
	if p.Busy {
		return errors.New("wait for this turn or interrupt it")
	}
	method := "turn/start"
	content := []object{{"type": "text", "text": text}}
	params := object{"threadId": a.thread, "input": content}
	if p.ACP() {
		method = "session/prompt"
		params = object{"sessionId": a.thread, "prompt": content}
	}
	if err := p.call(method, params); err != nil {
		return err
	}
	p.DispatchID = rand.Text()
	p.started = time.Now()
	a.startID = a.seq
	a.streamed = nil
	p.Busy = true
	p.Phase = "working"
	if p.room == nil {
		p.add("You", visible, false)
	}
	return nil
}
func (p *process) interrupt() error {
	p.cancelPlanned()
	p.alternative = ""
	if p.ACP() {
		for _, q := range p.rpc.approvals {
			if err := p.acpReply(q.id, ""); err != nil {
				return err
			}
		}
		p.expireAll()
		return p.writeRPC(object{"method": "session/cancel", "params": object{"sessionId": p.rpc.thread}})
	}
	for len(p.rpc.approvals) > 0 {
		if err := p.decide(p.RequestID, false); err != nil {
			return err
		}
	}
	if p.rpc.turn == "" {
		if p.room != nil && p.Busy {
			return nil
		}
		return errors.New("no active turn")
	}
	return p.call("turn/interrupt", object{"threadId": p.rpc.thread, "turnId": p.rpc.turn})
}
func (p *process) add(role, text string, delta bool) {
	switch role {
	case "Reasoning":
		p.Phase = "reasoning"
	case "Assistant":
		p.Phase = "generating"
	case "Command", "Tool", "Output":
		p.Phase = "executing"
	case "Result":
		p.Phase = "working"
	case "Error":
		p.Phase = "failed"
	}
	msg := session.Message{Role: role, Text: text}
	if p.room != nil {
		msg.Speaker = p.identity()
		msg.Avatar, msg.Color = p.profile.Avatar, p.profile.Color
		msg.Turn, msg.Cycle = p.turn, p.room.cycle
		if role == "Assistant" {
			p.answer += text
			if len(p.answer) > 65536 {
				p.answer = strings.ToValidUTF8(p.answer[len(p.answer)-65536:], "")
			}
		}
		p.room.history = appendMessage(p.room.history, msg, delta)
		p.room.hub.saveRoomHistory(p.room)
		return
	}
	p.rpc.history = appendMessage(p.rpc.history, msg, delta)
	if p.hub != nil {
		p.hub.saveSessionHistory(p)
	}
}

var messageID atomic.Uint64

func appendMessage(h []session.Message, msg session.Message, delta bool) []session.Message {
	idx := -1
	if delta {
		for i := len(h) - 1; i >= 0; i-- {
			if h[i].Turn != msg.Turn || h[i].Cycle != msg.Cycle {
				continue
			}
			if h[i].Role == msg.Role && h[i].Speaker == msg.Speaker {
				idx = i
			}
			break
		}
	}
	if idx < 0 {
		if msg.CreatedMs == 0 {
			msg.CreatedMs = time.Now().UnixMilli()
		}
		msg.ID = messageID.Add(1)
		idx = len(h)
		h = append(h, msg)
	} else {
		h[idx].Text += msg.Text
	}
	last := &h[idx]
	if len(last.Text) > 65536 {
		t := last.Text[len(last.Text)-65536:]
		for !utf8.RuneStart(t[0]) {
			t = t[1:]
		}
		last.ID = messageID.Add(1)
		last.Text = "…" + strings.Clone(t)
	}
	start := len(h)
	for n := 0; start > 0 && n < 256*1024 && len(h)-start < 128; {
		start--
		n += messageSize(h[start])
	}
	clear(h[:start])
	return h[start:]
}

func (p *process) nextApproval() {
	p.Permission, p.RequestID = "", ""
	if len(p.rpc.approvals) > 0 {
		q := p.rpc.approvals[0]
		p.Permission, p.RequestID = q.text, q.token
	}
}
func (p *process) decide(token string, allow bool) error {
	op := "deny"
	if allow {
		op = "approve"
	}
	return p.resolve(session.Request{Op: op, Token: token})
}

func (p *process) receive(b []byte) {
	if p.ACP() {
		p.receiveACP(b)
		return
	}
	var m struct {
		ID     json.RawMessage
		Method string
		Error  *struct{ Message string }
		Result struct {
			Model, ModelProvider string
			Thread, Turn         struct{ ID string }
			Data                 []struct{ ID, Model string }
		}
		Params struct {
			RateLimits                               session.LimitsSnapshot
			Delta, Message, ThreadID, TurnID, ItemID string
			TokenUsage                               struct {
				Last, Total        struct{ TotalTokens, InputTokens, OutputTokens int64 }
				ModelContextWindow int64
			}
			Questions []session.Question
			RequestID json.RawMessage
			Turn      struct {
				ID, Status string
				Error      *struct{ Message string }
			}
			Item struct {
				ID, Type, Command, AggregatedOutput, Text string
				ExitCode                                  *int
			}
		}
	}
	if json.Unmarshal(b, &m) != nil {
		return
	}
	a := p.rpc
	if string(m.ID) == `"catalog"` && m.Method == "" {
		var models []string
		for _, v := range m.Result.Data {
			if v.Model != "" {
				models = append(models, v.Model)
			} else if v.ID != "" {
				models = append(models, v.ID)
			}
		}
		p.Models = models
		return
	}
	if p.room != nil && m.Method == "" && !p.Initializing && (!p.Busy || string(m.ID) != fmt.Sprint(a.startID)) {
		return
	}
	if m.Error != nil {
		if a.resuming && a.threadCall > 0 && string(m.ID) == fmt.Sprint(a.threadCall) {
			a.resuming, a.threadCall = false, 0
			a.thread, a.resume = "", ""
			p.setAgentSession("")
			params := object{"cwd": p.CWD}
			if p.Model != "" {
				params["model"] = p.Model
			}
			if err := p.call("thread/start", params); err != nil {
				p.transportFailure(err)
				return
			}
			a.threadCall = a.seq
			return
		}
		a.turn = ""
		p.expireAll()
		if p.Initializing {
			p.Initializing = false
			p.Status = "error"
		}
		p.add("Error", m.Error.Message, false)
		p.Busy = false
		return
	}
	if m.Method == "" {
		switch string(m.ID) {
		case "1":
			if err := p.writeRPC(object{"method": "initialized"}); err != nil {
				p.transportFailure(err)
				return
			}
			if a.resuming && a.resume != "" {
				params := object{"threadId": a.resume, "cwd": p.CWD}
				if p.Model != "" {
					params["model"] = p.Model
				}
				if err := p.call("thread/resume", params); err != nil {
					p.transportFailure(err)
					return
				}
			} else {
				params := object{"cwd": p.CWD}
				if p.Model != "" {
					params["model"] = p.Model
				}
				if err := p.call("thread/start", params); err != nil {
					p.transportFailure(err)
					return
				}
			}
			a.threadCall = a.seq
		default:
			if a.threadCall > 0 && string(m.ID) == fmt.Sprint(a.threadCall) {
				a.thread = m.Result.Thread.ID
				if a.thread == "" && a.resuming {
					a.thread = a.resume
				}
				a.resuming, a.resume = false, ""
				if a.thread != "" {
					p.setAgentSession(a.thread)
				}
				p.reportedModel = m.Result.Model
				if p.room != nil && p.profile.Provider == "" {
					p.profile.Provider = m.Result.ModelProvider
				}
				p.Initializing = a.thread == ""
				if err := p.writeRPC(object{"id": "catalog", "method": "model/list", "params": object{}}); err != nil {
					p.transportFailure(err)
					return
				}
			}
		}
		if m.Result.Turn.ID != "" && a.turn == "" {
			a.turn = m.Result.Turn.ID
			if p.room != nil && p.room.stopReason != "" {
				if err := p.interrupt(); err != nil {
					p.transportFailure(err)
					return
				}
			}
		}
		return
	}
	v := m.Params
	if m.Method == "account/rateLimits/updated" {
		p.Limits = v.RateLimits
		return
	}
	if p.room != nil {
		turn := v.TurnID
		if turn == "" {
			turn = v.Turn.ID
		}
		if !p.Busy || turn != "" && turn == a.lastTurn || v.ThreadID != "" && v.ThreadID != a.thread || a.turn != "" && turn != "" && turn != a.turn {
			if m.ID != nil {
				if err := p.writeRPC(object{"id": m.ID, "error": object{"code": -32600, "message": "inactive turn"}}); err != nil {
					p.transportFailure(err)
					return
				}
			}
			return
		}
	}
	p.Activity = time.Now()
	switch m.Method {
	case "thread/tokenUsage/updated":
		if p.Busy && v.TokenUsage.Total.TotalTokens > p.Tokens {
			p.usage += v.TokenUsage.Total.TotalTokens - p.Tokens
		}
		if p.room == nil {
			p.Desk.Input = max(0, v.TokenUsage.Total.InputTokens)
			p.Desk.Output = max(0, v.TokenUsage.Total.OutputTokens)
			p.Desk.Reported = max(0, v.TokenUsage.Total.TotalTokens)
		}
		p.Tokens = v.TokenUsage.Total.TotalTokens
		p.Used = v.TokenUsage.Last.TotalTokens
		p.Window = v.TokenUsage.ModelContextWindow
	case "turn/started":
		p.Busy = true
		if a.turn == "" {
			a.turn = v.Turn.ID
			if p.room != nil && p.room.stopReason != "" {
				if err := p.interrupt(); err != nil {
					p.transportFailure(err)
					return
				}
			}
		}
	case "turn/completed":
		a.lastTurn = v.Turn.ID
		if a.lastTurn == "" {
			a.lastTurn = a.turn
		}
		p.Phase = "completed"
		if v.Turn.Status == "interrupted" {
			p.Phase = "interrupted"
		}
		if v.Turn.Status == "failed" || v.Turn.Error != nil {
			p.Phase = "failed"
		}
		p.Busy = false
		p.finishUsage()
		a.turn = ""
		p.finishRequests()
		p.nextApproval()
		if v.Turn.Error != nil {
			p.add("Error", v.Turn.Error.Message, false)
		}
	case "item/agentMessage/delta":
		if v.Delta == "" {
			return
		}
		if a.streamed == nil {
			a.streamed = map[string]bool{}
		}
		a.streamed["agentMessage/"+v.ItemID] = true
		p.add("Assistant", v.Delta, true)
	case "item/commandExecution/outputDelta":
		if v.Delta == "" {
			return
		}
		if a.streamed == nil {
			a.streamed = map[string]bool{}
		}
		a.streamed["commandExecution/"+v.ItemID] = true
		p.add("Output", v.Delta, true)
	case "item/started":
		switch v.Item.Type {
		case "reasoning":
			p.add("Reasoning", "Thinking…", false)
		case "commandExecution":
			p.add("Command", v.Item.Command, false)
		case "fileChange", "mcpToolCall", "webSearch":
			p.add("Tool", v.Item.Type, false)
		}
	case "item/completed":
		key := v.Item.Type + "/" + v.Item.ID
		streamed := a.streamed[key]
		delete(a.streamed, key)
		if v.Item.Type == "commandExecution" {
			if v.Item.AggregatedOutput != "" && !streamed {
				p.add("Output", v.Item.AggregatedOutput, false)
			}
			if v.Item.ExitCode != nil {
				role := "Result"
				if *v.Item.ExitCode != 0 {
					role = "Error"
				}
				p.add(role, fmt.Sprintf("Exit %d", *v.Item.ExitCode), false)
			}
		}
		if v.Item.Type == "agentMessage" && v.Item.Text != "" && !streamed {
			p.add("Assistant", v.Item.Text, false)
		}
	case "item/tool/requestUserInput":
		if v.ThreadID != "" && v.ThreadID != a.thread || v.TurnID != "" && a.turn != "" && a.turn != v.TurnID || !p.Busy {
			if err := p.writeRPC(object{"id": m.ID, "result": object{"answers": object{}}}); err != nil {
				p.transportFailure(err)
			}
			return
		}
		p.question(m.ID, v.Questions, rand.Text())
	case "item/commandExecution/requestApproval", "item/fileChange/requestApproval":
		// Keep the full request visible. Never infer consent from composer input.
		var raw struct{ Params json.RawMessage }
		if err := json.Unmarshal(b, &raw); err != nil {
			return
		}
		if p.room != nil && (p.profile.Permission == "deny" || p.room.stopReason != "") {
			if err := p.writeRPC(object{"id": m.ID, "result": object{"decision": "decline"}}); err != nil {
				p.transportFailure(err)
				return
			}
			return
		}
		if (v.ThreadID != "" && v.ThreadID != a.thread) || (v.TurnID != "" && a.turn != "" && a.turn != v.TurnID) || len(raw.Params) > 8192 || len(a.approvals) >= 16 {
			if err := p.writeRPC(object{"id": m.ID, "result": object{"decision": "decline"}}); err != nil {
				p.transportFailure(err)
				return
			}
			p.add("Error", "Approval too large or queue full. Declined.", false)
			return
		}
		var detail bytes.Buffer
		if err := json.Indent(&detail, raw.Params, "", "  "); err != nil {
			p.transportFailure(err)
			return
		}
		p.enqueue(approval{id: m.ID, token: rand.Text(), kind: m.Method, text: m.Method + "\n" + detail.String()})
	case "serverRequest/resolved":
		for i, q := range a.approvals {
			if string(q.id) == string(v.RequestID) {
				p.record(q.kind, "expired")
				a.approvals = append(a.approvals[:i], a.approvals[i+1:]...)
				break
			}
		}
		p.nextApproval()
	default:
		if m.ID != nil {
			if err := p.writeRPC(object{"id": m.ID, "error": object{"code": -32601, "message": "unsupported client request"}}); err != nil {
				p.transportFailure(err)
				return
			}
			p.add("Error", "Unsupported request "+m.Method+" · use the native Codex terminal", false)
		}
	}
}
