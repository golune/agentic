package supervisor

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"strconv"
	"time"
)

// ACP v1 over stdio. Advertise no client filesystem or terminal capabilities.
// Execution and authentication remain with the selected agent.
func (p *process) acpReply(id json.RawMessage, option string) error {
	outcome := object{"outcome": "cancelled"}
	if option != "" {
		outcome = object{"outcome": "selected", "optionId": option}
	}
	return p.writeRPC(object{"id": id, "result": object{"outcome": outcome}})
}
func (p *process) receiveACP(b []byte) {
	var m struct {
		ID     json.RawMessage
		Method string
		Error  *struct{ Message string }
		Result struct {
			ProtocolVersion int
			Models          struct{ CurrentModelID string }
			ConfigOptions   []struct {
				ID           string
				CurrentValue json.RawMessage
				Options      []struct{ Value string }
			}
			Usage                 struct{ TotalTokens, InputTokens, OutputTokens int64 }
			SessionID, StopReason string
		}
		Params struct {
			SessionID string
			Options   []struct{ OptionID, Kind string }
			ToolCall  json.RawMessage
			Update    struct {
				SessionUpdate       string
				ToolCallID          string `json:"toolCallId"`
				Title, Kind, Status *string
				Used, Size          int64
				Content             json.RawMessage
				Locations           json.RawMessage
				RawInput            json.RawMessage `json:"rawInput"`
				RawOutput           json.RawMessage `json:"rawOutput"`
			}
		}
	}
	if json.Unmarshal(b, &m) != nil {
		return
	}
	a := p.rpc
	// Only the outstanding request can complete a turn or advance a room.
	if m.Method == "" && string(m.ID) != strconv.Itoa(a.seq) {
		return
	}
	if m.Error != nil {
		if a.resuming && a.sessionCall > 0 && string(m.ID) == strconv.Itoa(a.sessionCall) {
			a.resuming, a.loading, a.sessionCall = false, false, 0
			a.thread, a.resume = "", ""
			p.setAgentSession("")
			if err := p.call("session/new", object{"cwd": p.CWD, "mcpServers": []object{}}); err != nil {
				p.transportFailure(err)
				return
			}
			a.sessionCall = a.seq
			return
		}
		p.add("Error", m.Error.Message, false)
		if p.Initializing {
			p.Status = "error"
			p.Initializing = false
		}
		p.Busy = false
		a.approvals = nil
		p.nextApproval()
		return
	}
	switch m.Method {
	case "":
		switch string(m.ID) {
		case "1":
			if m.Result.ProtocolVersion != 1 {
				p.Status = "error"
				p.Initializing = false
				p.add("Error", "Unsupported ACP version", false)
				return
			}
			if a.resuming && a.resume != "" {
				a.loading = true
				a.thread = a.resume
				if err := p.call("session/load", object{"sessionId": a.resume, "cwd": p.CWD, "mcpServers": []object{}}); err != nil {
					p.transportFailure(err)
					return
				}
			} else {
				if err := p.call("session/new", object{"cwd": p.CWD, "mcpServers": []object{}}); err != nil {
					p.transportFailure(err)
					return
				}
			}
			a.sessionCall = a.seq
		default:
			if a.sessionCall > 0 && string(m.ID) == strconv.Itoa(a.sessionCall) {
				a.loading = false
				if a.resuming {
					a.thread = a.resume
					if m.Result.SessionID != "" {
						a.thread = m.Result.SessionID
					}
					a.resuming, a.resume = false, ""
				} else {
					a.thread = m.Result.SessionID
				}
				if a.thread != "" {
					p.setAgentSession(a.thread)
				}
				p.reportedModel = m.Result.Models.CurrentModelID
				var models []string
				for _, cfg := range m.Result.ConfigOptions {
					if cfg.ID == "model" {
						if p.Model == "" {
							_ = json.Unmarshal(cfg.CurrentValue, &p.reportedModel)
						}
						for _, o := range cfg.Options {
							if o.Value != "" {
								models = append(models, o.Value)
							}
						}
					}
				}
				p.Models = models
				if p.Model != "" {
					if err := p.call("session/set_config_option", object{"sessionId": a.thread, "configId": "model", "value": p.Model}); err != nil {
						p.transportFailure(err)
						return
					}
				} else {
					p.Initializing = false
				}
				return
			}
			if m.Result.StopReason != "" {
				switch m.Result.StopReason {
				case "end_turn":
					p.Phase = "completed"
				case "cancelled":
					p.Phase = "interrupted"
				default:
					p.Phase = "failed"
					p.add("Error", m.Result.StopReason, false)
				}
			}
			if m.Result.Usage.TotalTokens > 0 {
				p.Tokens = min(m.Result.Usage.TotalTokens, 1000000000)
				p.usage = p.Tokens
				if p.room == nil {
					p.Desk.Reported += p.Tokens
					p.Desk.Input += max(0, m.Result.Usage.InputTokens)
					p.Desk.Output += max(0, m.Result.Usage.OutputTokens)
				}
			}
			p.finishUsage()
			p.Initializing = false
			p.Busy = false
			a.approvals = nil
			p.nextApproval()
		}
	case "session/update":
		if m.Params.SessionID != a.thread || a.loading {
			return
		}
		p.Activity = time.Now()
		v := m.Params.Update
		switch v.SessionUpdate {
		case "usage_update":
			p.Used = v.Used
			p.Window = v.Size
		case "agent_message_chunk":
			var block struct{ Type, Text string }
			if json.Unmarshal(v.Content, &block) == nil && block.Type == "text" {
				p.add("Assistant", block.Text, true)
			}
		case "agent_thought_chunk":
			if p.Phase != "reasoning" {
				p.add("Reasoning", "Thinking…", false)
			}
		case "tool_call", "tool_call_update":
			p.handleACPTool(v.SessionUpdate, acpToolUpdate{
				ToolCallID: v.ToolCallID, Title: v.Title, Kind: v.Kind, Status: v.Status,
				Content: v.Content, Locations: v.Locations,
				RawInput: v.RawInput, RawOutput: v.RawOutput,
			})
		}
	case "session/request_permission":
		// Only one-shot choices may be selected. Never turn a one-time decision
		// into a persistent policy, even if the agent offers only persistent options.
		if p.room != nil && (p.profile.Permission == "deny" || p.room.stopReason != "") {
			if err := p.acpReply(m.ID, ""); err != nil {
				p.transportFailure(err)
				return
			}
			p.room.note(p.Title + " · permission denied")
			return
		}
		q := approval{id: m.ID, token: rand.Text()}
		for _, o := range m.Params.Options {
			switch o.Kind {
			case "allow_once":
				q.allow = o.OptionID
			case "reject_once":
				q.deny = o.OptionID
			}
		}
		if m.Params.SessionID != a.thread || len(m.Params.ToolCall) == 0 || len(m.Params.ToolCall) > 8192 || len(a.approvals) >= 16 || q.allow == "" {
			if err := p.acpReply(m.ID, ""); err != nil {
				p.transportFailure(err)
				return
			}
			p.add("Error", "Cannot review this request safely. Cancelled.", false)
			return
		}
		var detail bytes.Buffer
		if err := json.Indent(&detail, m.Params.ToolCall, "", "  "); err != nil {
			p.transportFailure(err)
			return
		}
		q.text = detail.String()
		a.approvals = append(a.approvals, q)
		p.nextApproval()
	default:
		if m.ID != nil {
			if err := p.writeRPC(object{"id": m.ID, "error": object{"code": -32601, "message": "unsupported client request"}}); err != nil {
				p.transportFailure(err)
				return
			}
		}
	}
}
