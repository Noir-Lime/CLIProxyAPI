package executor

import (
	"net/http"
	"testing"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

// A thread continuation must add only the caller's new content to the stored conversation. An extra currentDate
// reminder made every later full replay differ from it and miss the prompt cache (observed 2026-12-27).
func TestClaudeExecutor_ThreadContinuationMatchesFullReplay(t *testing.T) {
	const model = "claude-sonnet-5-6"
	exec := NewClaudeExecutor(&config.Config{})
	auth := &cliproxyauth.Auth{
		ID: "thread-continue", Provider: "claude",
		Attributes: map[string]string{"api_key": "sk-ant-oat01-test"},
		Metadata:   map[string]any{"access_token": "sk-ant-oat01-test", "account_uuid": "11111111-2222-4333-8444-555555555555"},
	}
	headers := http.Header{"Anthropic-Beta": {claudeMessageThreadsBeta}}
	run := func(thread, messages string) []ojson.Result {
		prefix := `{"model":"` + model + `","max_tokens":100,"thinking":{"type":"adaptive"},`
		if thread == `{"type":"create"}` {
			prefix += `"tools":[{"name":"bash","description":"run","input_schema":{"type":"object","properties":{}}}],"system":[{"type":"text","text":"rules"}],`
		}
		body, _ := runClaudeIssue8737RequestWithExecutor(t, exec, auth, model, []byte(prefix+`"thread":`+thread+`,"messages":[`+messages+`]}`), headers, false)
		return ojson.GetBytes(body, "messages").Array()
	}
	first := `{"role":"user","content":[{"type":"text","text":"first"}]}`
	reply := `{"role":"assistant","content":[{"type":"tool_use","id":"toolu_1","name":"bash","input":{}}]}`
	next := `{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"out"},{"type":"text","text":"steer","cache_control":{"type":"ephemeral","ttl":"1h"}}]}`

	created := run(`{"type":"create"}`, first)
	if !isClaudeCodeCurrentDateReminder(created[0].Get("content.0.text").String()) {
		t.Fatalf("the first request lost its reminder: %s", created[0].Raw)
	}
	continued := run(`{"type":"continue","previous_message_id":"msg_8737"}`, next)
	full := run(`{"type":"create"}`, first+","+reply+","+next)
	if len(continued) != 1 || continued[0].Raw != full[len(full)-1].Raw {
		t.Fatalf("continuation and full replay differ:\n%v\n%s", continued, full[len(full)-1].Raw)
	}
}
