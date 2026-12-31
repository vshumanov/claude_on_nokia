package main

// Claude Code backend: instead of calling the Anthropic API with a key, shell
// out to the local `claude` CLI in print mode (`claude -p`), which runs on the
// user's Claude Code subscription. This implements the same `model` interface
// as anthropic.go / responses.go (reply), so the chat pipeline is unchanged.
//
// Multi-turn is free: the chat service already replays the stored conversation
// (chat.go) and hands it in as `history`, so each call is stateless — we fold
// history + the new message into one prompt. Like the other providers we never
// retry: a retried call is a second (credited) run.
//
// This backend must run where the `claude` CLI and its subscription login live
// (the host), not inside a sealed container.

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"time"
)

type claudeCodeModel struct {
	bin         string // path/name of the claude binary ("claude")
	model       string // --model, "" = whatever the CLI defaults to
	name        string // how the model is introduced in the system prompt
	allowSearch bool   // offer Claude Code's built-in WebSearch tool
	workDir     string // cwd for the subprocess: an empty dir, nothing to read
	now         func() time.Time
}

func newClaudeCodeModel(bin, model string) *claudeCodeModel {
	if bin == "" {
		bin = "claude"
	}
	return &claudeCodeModel{
		bin:         bin,
		model:       model,
		name:        "Claude",
		allowSearch: true,
		workDir:     os.TempDir(),
		now:         time.Now,
	}
}

// ccResult: the fields we read from `claude -p --output-format json`.
// (The object carries much more — cost, timings, modelUsage — unused here.)
type ccResult struct {
	Type    string `json:"type"`    // "result"
	Subtype string `json:"subtype"` // "success" | "error_max_turns" | ...
	IsError bool   `json:"is_error"`
	Result  string `json:"result"` // the final assistant text
	Usage   struct {
		InputTokens              int64 `json:"input_tokens"`
		CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
		CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
		OutputTokens             int64 `json:"output_tokens"`
		ServerToolUse            struct {
			WebSearchRequests int64 `json:"web_search_requests"`
		} `json:"server_tool_use"`
	} `json:"usage"`
	// Claude Code runs its WebSearch tool through a Haiku sub-model, so the
	// search count shows up here (per model), not in usage.server_tool_use.
	ModelUsage map[string]struct {
		WebSearchRequests int64 `json:"webSearchRequests"`
	} `json:"modelUsage"`
}

// webSearches: total web searches, wherever the CLI accounted them —
// usage.server_tool_use (direct API tool) plus every sub-model in modelUsage.
func (r ccResult) webSearches() int64 {
	n := r.Usage.ServerToolUse.WebSearchRequests
	for _, mu := range r.ModelUsage {
		n += mu.WebSearchRequests
	}
	return n
}

func (m *claudeCodeModel) reply(ctx context.Context, history []turn, message string, o replyOpts) (reply, error) {
	// Same system prompt as the API backend: plain text, short, small-screen
	// rules, and (when o.search) the "you can search the web" instructions.
	sys := systemPrompt(m.name, o, m.now())

	args := []string{"-p", "--output-format", "json", "--append-system-prompt", sys}
	if m.model != "" {
		args = append(args, "--model", m.model)
	}
	// Tool policy: in print mode, any tool not whitelisted and needing
	// permission is denied (no interactive prompt), so a bare run is text-only.
	// When search is on we whitelist exactly WebSearch (and WebFetch for the
	// pages it opens); nothing can touch the filesystem or shell either way.
	if o.search && m.allowSearch {
		args = append(args, "--allowedTools", "WebSearch WebFetch")
	}

	cmd := exec.CommandContext(ctx, m.bin, args...)
	cmd.Dir = m.workDir
	cmd.Stdin = strings.NewReader(buildCCPrompt(history, message)) // prompt via stdin: no ARG_MAX limit
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	if err := cmd.Run(); err != nil {
		// Context deadline/cancel: the run may or may not have happened —
		// uncertain, same class the API backend uses for a timeout.
		if ctx.Err() == context.DeadlineExceeded || ctx.Err() == context.Canceled {
			logJSON(map[string]any{"evt": "upstream_error", "backend": "claude-code", "kind": "timeout"})
			return reply{}, &upstreamError{"uncertain", "uncertain"}
		}
		logJSON(map[string]any{
			"evt": "upstream_error", "backend": "claude-code", "kind": "exec",
			"message": truncate(strings.TrimSpace(stderr.String()), 300),
		})
		return reply{}, &upstreamError{"definite", "upstream_error"}
	}

	var res ccResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		logJSON(map[string]any{"evt": "upstream_error", "backend": "claude-code", "kind": "bad_json",
			"message": truncate(err.Error(), 300)})
		return reply{}, &upstreamError{"definite", "upstream_error"}
	}
	// error_max_turns is special: the CLI sets is_error but there may still be
	// usable text — treat it as a cut-off answer below, not a hard failure.
	// Every other is_error is a definite upstream failure.
	if res.IsError && res.Subtype != "error_max_turns" {
		logJSON(map[string]any{"evt": "upstream_error", "backend": "claude-code", "kind": "result_error",
			"subtype": res.Subtype})
		return reply{}, &upstreamError{"definite", "upstream_error"}
	}

	// A turn capped by the CLI's own turn limit is a partial answer: flag it
	// cut off (the phone shows the "…" marker) rather than pretend it's whole.
	// Token counts feed Heimdall's meter the same way the API backend does
	// (input + cache read + cache creation); searches come from server_tool_use.
	return reply{
		text:         strings.TrimSpace(res.Result),
		cutOff:       res.Subtype == "error_max_turns",
		inputTokens:  res.Usage.InputTokens + res.Usage.CacheReadInputTokens + res.Usage.CacheCreationInputTokens,
		outputTokens: res.Usage.OutputTokens,
		searches:     res.webSearches(),
	}, nil
}

// buildCCPrompt folds the replayed history and the new message into one prompt.
// A first message goes through as-is; otherwise the prior turns are labelled so
// the model can honour "shorten/expand my last answer" and keep context.
func buildCCPrompt(history []turn, message string) string {
	if len(history) == 0 {
		return message
	}
	var b strings.Builder
	b.WriteString("This is an ongoing conversation. Earlier turns:\n\n")
	for _, t := range history {
		who := "User"
		if t.role == "assistant" {
			who = "Assistant"
		}
		content := t.content
		if content == "" && (t.imageID != "" || len(t.image) > 0) {
			content = "[sent a photo]"
		}
		b.WriteString(who)
		b.WriteString(": ")
		b.WriteString(content)
		b.WriteString("\n\n")
	}
	b.WriteString("Now the user says:\n")
	b.WriteString(message)
	return b.String()
}
