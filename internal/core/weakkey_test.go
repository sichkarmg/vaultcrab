// SPDX-License-Identifier: MIT

package core

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sichkarmg/vaultcrab/internal/config"
	"github.com/sichkarmg/vaultcrab/internal/connect"
)

// An insecure host key is asked about with a warning; "Accept and
// remember" writes it to the file weak_host_keys next to known_hosts (not
// to config.yaml, which an older version would refuse), after which it is
// accepted without asking (for that fingerprint only).
func TestAskWeakKey(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Default()
	cfg.Path = filepath.Join(dir, "config.yaml")
	s := New(Options{Config: &cfg, ConfigPoll: -1, SSH: connect.SSHOptions{KnownHosts: filepath.Join(dir, "known_hosts")}})
	if s.opts.SSH.WeakKey == nil {
		t.Fatal("no WeakKey in the SSH options")
	}
	file := filepath.Join(dir, "weak_host_keys")
	q := connect.HostKeyQuestion{Name: "pdu", Host: "192.0.2.4:22", KeyType: "ssh-rsa", Fingerprint: "SHA256:abc", Weak: "768-bit RSA"}
	ask := func(ans connect.HostKeyAnswer) connect.HostKeyAnswer {
		got := make(chan connect.HostKeyAnswer, 1)
		go func() {
			a, _ := s.askWeakKey(context.Background(), q)
			got <- a
		}()
		p := waitPrompt(t, s, PromptHostKey)
		if p.Title != "Insecure host key" || !strings.Contains(p.Text, "pdu (192.0.2.4:22) has an insecure 768-bit RSA host key") ||
			!strings.Contains(p.Warning, "weak_host_keys") {
			t.Fatalf("prompt %q / %q / %q", p.Title, p.Text, p.Warning)
		}
		p.AnswerHostKey(ans)
		return <-got
	}
	if a := ask(connect.HostKeyOnce); a != connect.HostKeyOnce {
		t.Fatalf("answer %v", a)
	}
	if _, err := os.Stat(file); err == nil {
		t.Fatal("remembered after once")
	}
	if a := ask(connect.HostKeyForever); a != connect.HostKeyForever {
		t.Fatalf("answer %v", a)
	}
	if got := readWeakKeys(file); !slices.Equal(got, []string{"192.0.2.4:22 SHA256:abc"}) {
		t.Fatalf("weak_host_keys %q", got)
	}
	if _, err := os.Stat(cfg.Path); err == nil {
		t.Error("config.yaml written")
	}
	// remembered: no question
	if a, err := s.askWeakKey(context.Background(), q); err != nil || a == connect.HostKeyReject || s.Prompt() != nil {
		t.Fatalf("remembered key: %v %v", a, err)
	}
	// another key of the same host: asked again
	q.Fingerprint = "SHA256:other"
	if a := ask(connect.HostKeyReject); a != connect.HostKeyReject {
		t.Fatalf("answer %v", a)
	}
}
