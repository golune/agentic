package supervisor

import (
	"fmt"
	"hash/fnv"

	"github.com/kilocode/agentic/internal/acptrace"
)

func payloadFingerprint(s string) string {
	if s == "" {
		return "0"
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return fmt.Sprintf("%016x", h.Sum64())
}

func traceToken(s string, limit int) string {
	if len(s) > limit {
		s = s[:limit]
	}
	return fmt.Sprintf("%q", s)
}

func traceACPEvent(seq uint64, event, agent, session, call, status, input, output string) {
	if !acptrace.Enabled() {
		return
	}
	acptrace.Log(fmt.Sprintf(
		"seq=%d layer=acp event=%s agent=%s session=%s call=%s status=%s input_len=%d input_hash=%s output_len=%d output_hash=%s",
		seq, traceToken(event, 32), traceToken(agent, 64), traceToken(session, 64), traceToken(call, 96),
		traceToken(status, 24), len(input), payloadFingerprint(input), len(output), payloadFingerprint(output),
	))
}

func traceToolAction(seq uint64, layer, action, subsystem string, entry uint64, agent, session, call, status string, count, inputLen, outputLen int) {
	if !acptrace.Enabled() {
		return
	}
	acptrace.Log(fmt.Sprintf(
		"seq=%d layer=%s action=%s subsystem=%s entry=%d agent=%s session=%s call=%s status=%s history=%d input_len=%d output_len=%d",
		seq, layer, action, subsystem, entry, traceToken(agent, 64), traceToken(session, 64), traceToken(call, 96),
		traceToken(status, 24), count, inputLen, outputLen,
	))
}
