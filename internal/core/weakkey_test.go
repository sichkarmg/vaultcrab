// SPDX-License-Identifier: MIT

package core

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sichkarmg/vaultcrab/internal/config"
	"github.com/sichkarmg/vaultcrab/internal/connect"
)

// An insecure host key is asked about with a warning; "Accept and
// remember" writes it to ssh.weak_host_keys, after which it is accepted
// without asking (for that fingerprint only).
func TestAskWeakKey(t *testing.T) {
	cfg := config.Default()
	cfg.Path = filepath.Join(t.TempDir(), "config.yaml")
	s := New(Options{Config: &cfg, ConfigPoll: -1})
	if s.opts.SSH.WeakKey == nil {
		t.Fatal("no WeakKey in the SSH options")
	}
	q := connect.HostKeyQuestion{Name: "pdu", Host: "192.0.2.4:22", KeyType: "ssh-rsa", Fingerprint: "SHA256:abc", Weak: "768-bit RSA"}
	ask := func(ans connect.HostKeyAnswer) connect.HostKeyAnswer {
		got := make(chan connect.HostKeyAnswer, 1)
		go func() {
			a, _ := s.askWeakKey(context.Background(), q)
			got <- a
		}()
		p := waitPrompt(t, s, PromptHostKey)
		if p.Title != "Insecure host key" || !strings.Contains(p.Text, "pdu (192.0.2.4:22) has an insecure 768-bit RSA host key") ||
			!strings.Contains(p.Warning, "ssh.weak_host_keys") {
			t.Fatalf("prompt %q / %q / %q", p.Title, p.Text, p.Warning)
		}
		p.AnswerHostKey(ans)
		return <-got
	}
	if a := ask(connect.HostKeyOnce); a != connect.HostKeyOnce {
		t.Fatalf("answer %v", a)
	}
	if len(s.Config().SSH.WeakHostKeys) != 0 {
		t.Fatal("remembered after once")
	}
	if a := ask(connect.HostKeyForever); a != connect.HostKeyForever {
		t.Fatalf("answer %v", a)
	}
	if got := s.Config().SSH.WeakHostKeys; !slices.Equal(got, []string{"192.0.2.4:22 SHA256:abc"}) {
		t.Fatalf("ssh.weak_host_keys %q", got)
	}
	loaded, err := config.Load(cfg.Path)
	if err != nil || len(loaded.SSH.WeakHostKeys) != 1 {
		t.Fatalf("config file: %v %q", err, loaded.SSH.WeakHostKeys)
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
