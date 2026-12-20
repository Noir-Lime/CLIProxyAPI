package claude

import (
	"strings"
	"testing"

	"github.com/MoeForge/moego/ojson"
)

// Observed on the Messages endpoint: Chat relay lost the position and ownership of tool images.
func TestToolResultRelayPreservesPositionAndOwnership(t *testing.T) {
	input := []byte(`{"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"a","name":"read","input":{}},{"type":"tool_use","id":"b","name":"read","input":{}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"a","is_error":true,"content":[{"type":"text","text":"A"},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"AAAA"}},{"type":"text","text":"B"}]},{"type":"tool_result","tool_use_id":"b","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"BBBB"}},{"type":"text","text":"C"},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"CCCC"}}]},{"type":"text","text":"steer"}]}]}`)
	out, err := ConvertClaudeRequestToOpenAI("test", input, false)
	if err != nil {
		t.Fatal(err)
	}
	messages := ojson.GetBytesNoCopy(out, "messages").Array()
	if len(messages) != 4 {
		t.Fatalf("got %d messages", len(messages))
	}
	if got := messages[1].Get("content").String(); got != "Error: A\n\n[Tool attachment 1]\n\nB" {
		t.Fatalf("first result = %q", got)
	}
	if got := messages[2].Get("content").String(); got != "[Tool attachment 2]\n\nC\n\n[Tool attachment 3]" {
		t.Fatalf("second result = %q", got)
	}
	if messages[1].Get("tool_call_id").String() != "a" || messages[2].Get("tool_call_id").String() != "b" {
		t.Fatal("tool ownership changed")
	}
	parts := messages[3].Get("content").Array()
	if len(parts) != 5 {
		t.Fatalf("relay has %d parts", len(parts))
	}
	for i, expected := range []string{"AAAA", "BBBB", "CCCC"} {
		if got := parts[i+1].Get("image_url.url").String(); got != "data:image/png;base64,"+expected {
			t.Fatalf("image %d = %q", i, got)
		}
		if strings.Count(string(out), "base64,"+expected) != 1 {
			t.Fatalf("image %d duplicated", i)
		}
	}
	if parts[4].Get("text").String() != "steer" {
		t.Fatal("steering missing or misplaced")
	}
}

// A failed tool result must remain visibly failed in Chat, including empty or already-prefixed text.
func TestToolResultErrorMarkers(t *testing.T) {
	for _, tc := range []struct{ content, flag, want string }{
		{`"broken"`, `true`, "Error: broken"},
		{`"Error: broken"`, `true`, "Error: broken"},
		{`""`, `true`, "Error: tool call failed."},
		{`"unchanged"`, `false`, "unchanged"},
	} {
		input := []byte(`{"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"a","name":"read","input":{}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"a","is_error":` + tc.flag + `,"content":` + tc.content + `}]}]}`)
		out, err := ConvertClaudeRequestToOpenAI("test", input, false)
		if err != nil {
			t.Fatal(err)
		}
		if got := ojson.GetBytesNoCopy(out, "messages.1.content").String(); got != tc.want {
			t.Fatalf("content %s, is_error %s: got %q want %q", tc.content, tc.flag, got, tc.want)
		}
	}
}

// Separate user messages can be realigned into one parallel tool batch.
func TestSeparateToolResultsHaveDistinctRelayReferences(t *testing.T) {
	input := []byte(`{"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"a","name":"read","input":{}},{"type":"tool_use","id":"b","name":"read","input":{}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"a","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"AAAA"}}]}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"b","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"BBBB"}}]}]}]}`)
	out, err := ConvertClaudeRequestToOpenAI("test", input, false)
	if err != nil {
		t.Fatal(err)
	}
	messages := ojson.GetBytesNoCopy(out, "messages").Array()
	if len(messages) != 5 {
		t.Fatalf("got %d messages", len(messages))
	}
	if got := messages[1].Get("content").String(); got != "[Tool attachment 1]" {
		t.Fatalf("first reference %q", got)
	}
	if got := messages[2].Get("content").String(); got != "[Tool attachment 2]" {
		t.Fatalf("second reference %q", got)
	}
	if got := messages[3].Get("content.0.text").String(); got != toolResultImageRelayNotice+" Starting at tool attachment 1." {
		t.Fatalf("first relay %q", got)
	}
	if got := messages[4].Get("content.0.text").String(); got != toolResultImageRelayNotice+" Starting at tool attachment 2." {
		t.Fatalf("second relay %q", got)
	}
}
