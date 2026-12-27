package executor

import (
	"testing"

	"github.com/MoeForge/moego/ojson"
)

func TestClaudeExecutor_ThreadContinuationMatchesFullReplay(t *testing.T) {
	const (
		first = `{"role":"user","content":[{"type":"text","text":"first"}]}`
		reply = `{"role":"assistant","content":[{"type":"tool_use","id":"toolu_1","name":"bash","input":{}}]}`
		next  = `{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"out"},{"type":"text","text":"steer","cache_control":{"type":"ephemeral","ttl":"1h"}}]}`
	)
	prepare := func(thread, messages string) []ojson.Result {
		doc := ojson.NewDocString(`{"thread":` + thread + `,"messages":[` + messages + `]}`)
		injectClaudeCodeCurrentDateInternalDoc(doc, "2026-08-02", true)
		return doc.Get("messages").Array()
	}

	created := prepare(`{"type":"create"}`, first)
	if len(created) != 1 || !isClaudeCodeCurrentDateReminder(created[0].Get("content.0.text").String()) {
		t.Fatalf("thread creation lost its date reminder: %v", created)
	}
	continued := prepare(`{"type":"continue","previous_message_id":"msg_thread_1"}`, next)
	full := prepare(`{"type":"create"}`, first+","+reply+","+next)
	if len(continued) != 1 || len(full) != 3 || continued[0].Raw != full[2].Raw {
		t.Fatalf("continuation and full replay differ: continuation=%v, full=%v", continued, full)
	}
}
