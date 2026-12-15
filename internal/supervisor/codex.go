package supervisor

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kilocode/agentic/internal/session"
)

type object = map[string]any
type conversation struct {
	thread, turn string
	seq          int
	history      []session.Message
	approvals    []approval
}
type approval struct {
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
	p.rpc.seq++
	return p.writeRPC(object{"method": method, "id": p.rpc.seq, "params": params})
}
func (p *process) initialize() {
	if p.ACP() {
		p.call("initialize", object{"protocolVersion": 1, "clientCapabilities": object{}, "clientInfo": object{"name": "agentic", "version": "1"}})
		return
	}
	p.call("initialize", object{"clientInfo": object{"name": "agentic", "title": "Agentic", "version": "1.0"}})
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
	p.Busy = true
	p.Phase = "working"
	if p.room == nil {
		p.add("You", visible, false)
	}
	return nil
}
func (p *process) interrupt() error {
	if p.ACP() {
		for _, q := range p.rpc.approvals {
			if err := p.acpReply(q.id, ""); err != nil {
				return err
			}
		}
		p.rpc.approvals = nil
		p.nextApproval()
		return p.writeRPC(object{"method": "session/cancel", "params": object{"sessionId": p.rpc.thread}})
	}
	if p.rpc.turn == "" {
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
		return
	}
	p.rpc.history = appendMessage(p.rpc.history, msg, delta)
}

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
		last.Text = "…" + strings.Clone(t)
	}
	start := len(h)
	for n := 0; start > 0 && n < 256*1024 && len(h)-start < 128; {
		start--
		n += len(h[start].Text)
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
	if token == "" || token != p.RequestID {
		return errors.New("approval expired")
	}
	d := "decline"
	if allow {
		d = "accept"
	}
	q := p.rpc.approvals[0]
	var err error
	if p.ACP() {
		opt := q.deny
		if allow {
			opt = q.allow
		}
		err = p.acpReply(q.id, opt)
	} else {
		err = p.writeRPC(object{"id": q.id, "result": object{"decision": d}})
	}
	if err != nil {
		return err
	}
	p.rpc.approvals = p.rpc.approvals[1:]
	p.nextApproval()
	return nil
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
			Thread, Turn struct{ ID string }
			Data         []struct{ ID, Model string }
		}
		Params struct {
			Delta, Message string
			TokenUsage     struct {
				Last, Total        struct{ TotalTokens int64 }
				ModelContextWindow int64
			}
			RequestID json.RawMessage
			Turn      struct {
				ID, Status string
				Error      *struct{ Message string }
			}
			Item struct {
				Type, Command, AggregatedOutput, Text string
				ExitCode                              *int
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
	if m.Error != nil {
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
			p.writeRPC(object{"method": "initialized"})
			params := object{"cwd": p.CWD}
			if p.Model != "" {
				params["model"] = p.Model
			}
			p.call("thread/start", params)
		case "2":
			a.thread = m.Result.Thread.ID
			p.Initializing = a.thread == ""
			p.writeRPC(object{"id": "catalog", "method": "model/list", "params": object{}})
		}
		if m.Result.Turn.ID != "" {
			a.turn = m.Result.Turn.ID
		}
		return
	}
	v := m.Params
	p.Activity = time.Now()
	switch m.Method {
	case "thread/tokenUsage/updated":
		p.Tokens = v.TokenUsage.Total.TotalTokens
		p.Used = v.TokenUsage.Last.TotalTokens
		p.Window = v.TokenUsage.ModelContextWindow
	case "turn/started":
		p.Busy = true
		a.turn = v.Turn.ID
	case "turn/completed":
		p.Phase = "completed"
		if v.Turn.Status == "interrupted" {
			p.Phase = "interrupted"
		}
		if v.Turn.Status == "failed" {
			p.Phase = "failed"
		}
		p.Busy = false
		a.turn = ""
		a.approvals = nil
		p.nextApproval()
		if v.Turn.Error != nil {
			p.add("Error", v.Turn.Error.Message, false)
		}
	case "item/agentMessage/delta":
		p.add("Assistant", v.Delta, true)
	case "item/commandExecution/outputDelta":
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
		if v.Item.Type == "commandExecution" {
			if v.Item.AggregatedOutput != "" && (len(a.history) == 0 || a.history[len(a.history)-1].Role != "Output") {
				p.add("Output", v.Item.AggregatedOutput, false)
			}
			if v.Item.ExitCode != nil {
				p.add("Result", fmt.Sprintf("Exit %d", *v.Item.ExitCode), false)
			}
		}
		if v.Item.Type == "agentMessage" && v.Item.Text != "" && (len(a.history) == 0 || a.history[len(a.history)-1].Role != "Assistant") {
			p.add("Assistant", v.Item.Text, false)
		}
	case "item/commandExecution/requestApproval", "item/fileChange/requestApproval":
		// Keep the full request visible. Never infer consent from composer input.
		var raw struct{ Params json.RawMessage }
		json.Unmarshal(b, &raw)
		if len(raw.Params) > 8192 || len(a.approvals) >= 16 {
			p.writeRPC(object{"id": m.ID, "result": object{"decision": "decline"}})
			p.add("Error", "Approval too large or queue full. Declined.", false)
			return
		}
		var detail bytes.Buffer
		json.Indent(&detail, raw.Params, "", "  ")
		a.approvals = append(a.approvals, approval{id: m.ID, token: rand.Text(), text: m.Method + "\n" + detail.String()})
		p.nextApproval()
	case "serverRequest/resolved":
		for i, q := range a.approvals {
			if string(q.id) == string(v.RequestID) {
				a.approvals = append(a.approvals[:i], a.approvals[i+1:]...)
				break
			}
		}
		p.nextApproval()
	default:
		if m.ID != nil {
			p.writeRPC(object{"id": m.ID, "error": object{"code": -32601, "message": "unsupported client request"}})
			p.add("Error", "Unsupported request "+m.Method+" · use the native Codex terminal", false)
		}
	}
}
