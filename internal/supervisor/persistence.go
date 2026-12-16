package supervisor

import (
	"sync/atomic"

	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/store"
)

func (h *hub) close() {
	if h.store != nil {
		h.store.Close()
	}
}

func (p *process) owner() *hub {
	if p.hub != nil {
		return p.hub
	}
	if p.room != nil {
		return p.room.hub
	}
	return nil
}

func (h *hub) loadSessions() {
	if h.store == nil {
		return
	}
	records, err := h.store.LoadSessions(2147483647)
	if err != nil {
		h.storeErr = err
		return
	}
	prefs, e := h.store.Workspaces()
	if e != nil {
		h.storeErr = e
	}
	h.decisions, e = h.store.Decisions()
	if e != nil {
		h.storeErr = e
	}
	for _, r := range records {
		p := &process{
			hub:          h,
			agentSession: r.AgentSession,
			ptySession:   r.PTYSession,
			Session: session.Session{
				Desk: prefs[r.ID], ID: r.ID, UUID: r.UUID, Title: r.Title, Untitled: r.Untitled,
				AgentID: r.AgentID, AgentName: r.AgentName, Executable: r.Executable,
				CWD: r.CWD, Model: r.Model, Status: "stopped",
			},
		}
		h.sessions = append(h.sessions, p)
	}
	changed := false
	for _, p := range h.sessions {
		if p.UUID == "" {
			p.UUID = h.uniqueUUID()
			changed = true
		}
	}
	if changed {
		h.saveSessionRecords()
	}
}

func observeMessageIDs(messages []session.Message) {
	var maxID uint64
	for _, m := range messages {
		if m.ID > maxID {
			maxID = m.ID
		}
	}
	for maxID > 0 {
		current := messageID.Load()
		if current >= maxID || messageID.CompareAndSwap(current, maxID) {
			return
		}
	}
}

func (h *hub) loadStoredHistory(kind, id string) []session.Message {
	if h.store == nil {
		return nil
	}
	messages, err := h.store.LoadHistory(kind, id)
	if err != nil {
		h.historyErr = err
		return nil
	}
	messages = reconcileStoredHistory(messages)
	observeMessageIDs(messages)
	return messages
}

// ensureHistory lazily restores only the selected session transcript.
func (h *hub) ensureHistory(p *process) {
	if p.historyLoaded {
		if p.rpc == nil {
			p.rpc = &conversation{thread: p.agentSession}
		}
		return
	}
	p.historyLoaded = true
	if p.rpc == nil {
		p.rpc = &conversation{thread: p.agentSession}
	}
	if h.store != nil {
		p.rpc.history = h.loadStoredHistory("session", p.ID)
		p.rpc.toolIndex.reset()
	}
}

func (h *hub) ensureRoomHistory(r *room) {
	if r.historyLoaded {
		return
	}
	r.historyLoaded = true
	if h.store != nil {
		r.history = h.loadStoredHistory("room", r.ID)
		r.toolIndex.reset()
	}
}

func (h *hub) saveSessionHistory(p *process) {
	if h == nil || h.store == nil || p.rpc == nil {
		return
	}
	if err := h.store.SaveHistory("session", p.ID, p.rpc.history); err != nil {
		h.historyErr = err
	}
}

func (h *hub) saveRoomHistory(r *room) {
	if h == nil || h.store == nil || r == nil {
		return
	}
	if err := h.store.SaveHistory("room", r.ID, r.history); err != nil {
		h.historyErr = err
	}
}

func (h *hub) deleteHistory(kind, id string) {
	if h == nil || h.store == nil {
		return
	}
	if err := h.store.DeleteHistory(kind, id); err != nil {
		h.historyErr = err
	}
}

// persistProcessMeta saves launch metadata after a session or thread identity
// changes. Room members live in the room recipe.
func (h *hub) persistProcessMeta(p *process) {
	if h == nil {
		return
	}
	if p.room != nil {
		_ = h.saveRooms()
		return
	}
	h.save()
}

func (p *process) setAgentSession(id string) {
	if p.agentSession == id {
		return
	}
	p.agentSession = id
	if h := p.owner(); h != nil {
		h.persistProcessMeta(p)
	}
}

func (p *process) setPTYSession(id string) {
	if id == "" {
		p.ptyProposal, p.ptyInferred, p.resumeConfirm = nil, false, nil
	}
	if p.ptySession == id {
		return
	}
	p.ptySession = id
	if h := p.owner(); h != nil {
		h.persistProcessMeta(p)
	}
}

func (h *hub) saveSessionRecords() {
	if h.store == nil {
		return
	}
	records := make([]store.SessionRecord, 0, len(h.sessions))
	for _, p := range h.sessions {
		records = append(records, store.SessionRecord{
			ID: p.ID, UUID: p.UUID, Title: p.Title, AgentID: p.AgentID,
			AgentName: p.AgentName, Executable: p.Executable, CWD: p.CWD,
			Model: p.Model, Untitled: p.Untitled, AgentSession: p.agentSession,
			PTYSession: p.ptySession,
		})
	}
	if err := h.store.SaveSessions(records); err != nil {
		h.storeErr = err
	}
}

// resetConversation clears visible history and resumable agent identity.
func (h *hub) resetConversation(p *process) {
	if p.rpc != nil {
		p.rpc.history = nil
		p.rpc.toolIndex.reset()
	}
	p.historyLoaded = true
	p.agentSession, p.ptySession = "", ""
	p.ptyProposal, p.ptyInferred, p.ptyTranscript, p.resumeConfirm = nil, false, "", nil
	if p.room != nil {
		h.saveRoomHistory(p.room)
	} else {
		h.deleteHistory("session", p.ID)
	}
	h.persistProcessMeta(p)
}

// addMessageID only exists so tests and future imports can advance IDs safely.
var _ = atomic.AddUint64
