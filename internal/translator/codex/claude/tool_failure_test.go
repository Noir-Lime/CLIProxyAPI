package claude

import (
	"testing"

	"github.com/MoeForge/moego/ojson"
)

// #6472: the upstream could not distinguish success from failure with the same body.
func TestClaudeFailedToolOutput(t *testing.T) {
	input := []byte(`{"messages":[{"role":"user","content":[
		{"type":"tool_result","tool_use_id":"a","content":"done","is_error":true},
		{"type":"tool_result","tool_use_id":"b","content":"done","is_error":false},
		{"type":"tool_result","tool_use_id":"c","content":[{"type":"text","text":"Error: done"}],"is_error":true},
		{"type":"tool_result","tool_use_id":"d","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"YQ=="}},{"type":"text","text":"details"}],"is_error":true},
		{"type":"tool_result","tool_use_id":"e","is_error":true}
	]}]}`)
	for _, convert := range []func(string, []byte, bool) ([]byte, error){ConvertClaudeRequestToCodex, ConvertClaudeRequestToResponses} {
		out, err := convert("gpt-5", input, true)
		if err != nil {
			t.Fatal(err)
		}
		items := ojson.GetBytes(out, "input")
		if items.Get("0.output").String() != "Error: done" || items.Get("1.output").String() != "done" ||
			items.Get("2.output.0.text").String() != "Error: done" || items.Get("3.output.0.text").String() != "Error: tool call failed." ||
			items.Get("3.output.1.image_url").String() != "data:image/png;base64,YQ==" || items.Get("3.output.2.text").String() != "details" ||
			items.Get("4.output").String() != "Error: tool call failed." {
			t.Fatalf("unexpected converted tool results: %s", items.Raw)
		}
	}
}
