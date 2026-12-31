//go:build integration

package main

// Real end-to-end checks against the local `claude` CLI on the subscription.
// Excluded from normal `go test`; run explicitly:
//
//	go test -tags integration -run Integration -v ./...
//
// They make real calls (and use subscription credit), and need `claude` on PATH
// and logged in.

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestIntegrationPlainReply(t *testing.T) {
	m := newClaudeCodeModel("claude", "")
	ctx, cancel := context.WithTimeout(context.Background(), upstreamTimeout)
	defer cancel()

	r, err := m.reply(ctx, nil, "Reply with exactly one word: PONG", replyOpts{})
	if err != nil {
		t.Fatalf("reply error: %v", err)
	}
	if strings.TrimSpace(r.text) == "" {
		t.Fatal("empty reply text")
	}
	if !strings.Contains(strings.ToUpper(r.text), "PONG") {
		t.Errorf("reply %q does not contain PONG", r.text)
	}
	if r.outputTokens == 0 {
		t.Error("expected non-zero outputTokens from usage")
	}
	t.Logf("plain reply: %q (in=%d out=%d)", r.text, r.inputTokens, r.outputTokens)
}

func TestIntegrationWebSearch(t *testing.T) {
	m := newClaudeCodeModel("claude", "")
	ctx, cancel := context.WithTimeout(context.Background(), upstreamTimeout)
	defer cancel()

	// A question the model cannot answer from training alone — forces a search
	// if the WebSearch tool is actually reachable via our --allowedTools.
	r, err := m.reply(ctx, nil,
		"What is today's date and one news headline from today? Use web search.",
		replyOpts{search: true})
	if err != nil {
		t.Fatalf("reply error: %v", err)
	}
	if strings.TrimSpace(r.text) == "" {
		t.Fatal("empty reply text")
	}
	t.Logf("search reply (searches=%d): %q", r.searches, r.text)
	if r.searches == 0 {
		t.Logf("NOTE: searches==0 — model may have answered without searching, "+
			"or WebSearch was not granted; reply was: %q", r.text)
	}
	// A sanity check that today's year shows up somewhere in the answer.
	if !strings.Contains(r.text, time.Now().Format("2006")) {
		t.Logf("NOTE: reply does not mention the current year %s", time.Now().Format("2006"))
	}
}
