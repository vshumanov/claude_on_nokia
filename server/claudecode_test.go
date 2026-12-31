package main

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeClaude writes an executable stand-in for the `claude` binary that drains
// stdin and prints body on stdout, then exits with code. It lets us exercise
// the whole reply() path (exec, stdin, JSON parse, mapping) with no network.
func fakeClaude(t *testing.T, body string, code int) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "claude")
	script := "#!/bin/sh\ncat >/dev/null\n"
	if body != "" {
		script += "cat <<'JSON'\n" + body + "\nJSON\n"
	}
	script += "exit " + strconv.Itoa(code) + "\n"
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReplySuccess(t *testing.T) {
	body := `{"type":"result","subtype":"success","is_error":false,"result":" PONG ",` +
		`"usage":{"input_tokens":2,"cache_read_input_tokens":9625,"cache_creation_input_tokens":15421,` +
		`"output_tokens":5,"server_tool_use":{"web_search_requests":3}}}`
	m := newClaudeCodeModel(fakeClaude(t, body, 0), "")
	r, err := m.reply(context.Background(), nil, "ping", replyOpts{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.text != "PONG" {
		t.Errorf("text = %q, want trimmed %q", r.text, "PONG")
	}
	if want := int64(2 + 9625 + 15421); r.inputTokens != want {
		t.Errorf("inputTokens = %d, want %d", r.inputTokens, want)
	}
	if r.outputTokens != 5 {
		t.Errorf("outputTokens = %d, want 5", r.outputTokens)
	}
	if r.searches != 3 {
		t.Errorf("searches = %d, want 3", r.searches)
	}
	if r.cutOff {
		t.Error("cutOff = true, want false on success")
	}
}

func TestReplyCountsSearchesFromModelUsage(t *testing.T) {
	// Claude Code's WebSearch runs via a Haiku sub-model: the count lands in
	// modelUsage, not usage.server_tool_use. Both sources must be summed.
	body := `{"type":"result","subtype":"success","is_error":false,"result":"ok",` +
		`"usage":{"output_tokens":9,"server_tool_use":{"web_search_requests":1}},` +
		`"modelUsage":{"claude-opus-4-8":{"webSearchRequests":0},"claude-haiku-5-5":{"webSearchRequests":2}}}`
	m := newClaudeCodeModel(fakeClaude(t, body, 0), "")
	r, err := m.reply(context.Background(), nil, "news?", replyOpts{search: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.searches != 3 { // 1 (server_tool_use) + 2 (haiku sub-model)
		t.Errorf("searches = %d, want 3 (1 server_tool_use + 2 modelUsage)", r.searches)
	}
}

func TestReplyMaxTurnsIsCutOffNotError(t *testing.T) {
	body := `{"type":"result","subtype":"error_max_turns","is_error":true,"result":"partial"}`
	m := newClaudeCodeModel(fakeClaude(t, body, 0), "")
	r, err := m.reply(context.Background(), nil, "ping", replyOpts{})
	if err != nil {
		t.Fatalf("error_max_turns should not be a hard error, got: %v", err)
	}
	if r.text != "partial" || !r.cutOff {
		t.Errorf("got text=%q cutOff=%v, want %q true", r.text, r.cutOff, "partial")
	}
}

func TestReplyResultErrorIsDefinite(t *testing.T) {
	body := `{"type":"result","subtype":"error_during_execution","is_error":true,"result":""}`
	m := newClaudeCodeModel(fakeClaude(t, body, 0), "")
	_, err := m.reply(context.Background(), nil, "ping", replyOpts{})
	ue, ok := err.(*upstreamError)
	if !ok {
		t.Fatalf("want *upstreamError, got %T (%v)", err, err)
	}
	if ue.kind != "definite" {
		t.Errorf("kind = %q, want definite", ue.kind)
	}
}

func TestReplyExecFailureIsDefinite(t *testing.T) {
	m := newClaudeCodeModel(fakeClaude(t, "", 1), "")
	_, err := m.reply(context.Background(), nil, "ping", replyOpts{})
	ue, ok := err.(*upstreamError)
	if !ok {
		t.Fatalf("want *upstreamError, got %T (%v)", err, err)
	}
	if ue.kind != "definite" {
		t.Errorf("kind = %q, want definite", ue.kind)
	}
}

func TestReplyTimeoutIsUncertain(t *testing.T) {
	// A canceled context must map to the "uncertain" class (the call may have run).
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m := newClaudeCodeModel(fakeClaude(t, `{"type":"result","subtype":"success","result":"x"}`, 0), "")
	_, err := m.reply(ctx, nil, "ping", replyOpts{})
	ue, ok := err.(*upstreamError)
	if !ok {
		t.Fatalf("want *upstreamError, got %T (%v)", err, err)
	}
	if ue.kind != "uncertain" {
		t.Errorf("kind = %q, want uncertain", ue.kind)
	}
}

func TestBuildCCPromptEmptyHistory(t *testing.T) {
	if got := buildCCPrompt(nil, "hello"); got != "hello" {
		t.Errorf("first message should pass through as-is, got %q", got)
	}
}

func TestBuildCCPromptWithHistory(t *testing.T) {
	h := []turn{
		{role: "user", content: "hi"},
		{role: "assistant", content: "hello there"},
		{role: "user", content: "", imageID: "img1"}, // a photo-only turn
	}
	got := buildCCPrompt(h, "shorten that")
	for _, want := range []string{"User: hi", "Assistant: hello there", "User: [sent a photo]", "Now the user says:\nshorten that"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt missing %q\n--- got ---\n%s", want, got)
		}
	}
}
