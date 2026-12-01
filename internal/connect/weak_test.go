// SPDX-License-Identifier: MIT

package connect

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/sichkarmg/vaultcrab/internal/secret"
)

// weakServer is a server of an old device: a 768-bit RSA host key (ssh-rsa)
// and weak algorithms only.
func weakServer(t *testing.T) *testServer {
	t.Helper()
	rk, err := rsa.GenerateKey(rand.Reader, 768) // needs godebug rsa1024min=0 (go.mod)
	if err != nil {
		t.Fatal(err)
	}
	rs, _ := ssh.NewSignerFromKey(rk)
	hk, _ := ssh.NewSignerWithAlgorithms(rs.(ssh.AlgorithmSigner), []string{ssh.KeyAlgoRSA})
	return startTestServerCfg(t, hk, nil, func(c *ssh.ServerConfig) {
		c.KeyExchanges = []string{"diffie-hellman-group1-sha1"}
		c.Ciphers = []string{"aes128-cbc"}
		c.MACs = []string{"hmac-sha1"}
	})
}

// A host key under 1024 bits is refused unless the user accepts it; an
// accepted one connects with warnings about the key and the algorithms.
func TestWeakHostKey(t *testing.T) {
	srv := weakServer(t)
	kh := filepath.Join(t.TempDir(), "known_hosts")
	dial := func(ans HostKeyAnswer, asked *[]HostKeyQuestion) (*Conn, error) {
		sec := secret.New([]byte("pw"))
		h := srv.host("u")
		h.Name = "pdu"
		return DialSSH(context.Background(), h, &sec, 80, 24, SSHOptions{KnownHosts: kh, Legacy: true,
			WeakKey: func(_ context.Context, q HostKeyQuestion) (HostKeyAnswer, error) {
				*asked = append(*asked, q)
				return ans, nil
			}})
	}

	// nobody to ask: refused, with a hint
	sec := secret.New([]byte("pw"))
	_, err := DialSSH(context.Background(), srv.host("u"), &sec, 80, 24, SSHOptions{KnownHosts: kh, Legacy: true})
	var we *WeakHostKeyError
	if !errors.As(err, &we) || we.Weak != "768-bit RSA" || !strings.Contains(err.Error(), "weak_host_keys") {
		t.Fatalf("err %v", err)
	}

	var asked []HostKeyQuestion
	if _, err := dial(HostKeyReject, &asked); !errors.As(err, &we) {
		t.Fatalf("rejected: err %v", err)
	}
	if len(asked) != 1 || asked[0].Weak != "768-bit RSA" || asked[0].Name != "pdu" || asked[0].Host != srv.addr {
		t.Fatalf("question %+v", asked)
	}

	asked = nil
	c, err := dial(HostKeyOnce, &asked)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	if b, _ := os.ReadFile(kh); len(b) > 0 {
		t.Errorf("accepted once but remembered: %q", b)
	}
	w := strings.Join(c.Warnings(), "\n")
	for _, want := range []string{"768-bit RSA host key", "diffie-hellman-group1-sha1", "ssh-rsa", "aes128-cbc"} {
		if !strings.Contains(w, want) {
			t.Errorf("warnings %q lack %q", w, want)
		}
	}

	c, err = dial(HostKeyForever, &asked)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	if b, _ := os.ReadFile(kh); !strings.Contains(string(b), "ssh-rsa") {
		t.Errorf("not remembered: %q", b)
	}
	// known now, still asked: the weakness does not go away
	asked = nil
	if _, err := dial(HostKeyReject, &asked); !errors.As(err, &we) || len(asked) != 1 {
		t.Fatalf("known weak key: err %v, asked %d", err, len(asked))
	}
}

// A strong host key with strong algorithms gives no warning and no question.
func TestNoWarnings(t *testing.T) {
	srv := newTestServer(t, nil)
	sec := secret.New([]byte("pw"))
	c, err := DialSSH(context.Background(), srv.host("u"), &sec, 80, 24, SSHOptions{Legacy: true,
		WeakKey: func(context.Context, HostKeyQuestion) (HostKeyAnswer, error) {
			t.Error("asked")
			return HostKeyReject, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	if len(c.Warnings()) != 0 {
		t.Errorf("warnings %q", c.Warnings())
	}
}

// A connection that drops after the shell started records why in the trace
// of its attempt.
func TestDropTrace(t *testing.T) {
	srv := newTestServer(t, nil)
	tr := NewTrace()
	sec := secret.New([]byte("pw"))
	c, err := DialSSH(WithTrace(context.Background(), tr), srv.host("u"), &sec, 80, 24, SSHOptions{})
	if err != nil {
		t.Fatal(err)
	}
	readUntil(t, c, "welcome")
	if err := c.Resize(100, 30); err != nil {
		t.Fatal(err)
	}
	c.Write([]byte("drop"))
	<-c.Done()
	if c.Err() == nil || c.Err().Error() != "connection lost" {
		t.Fatalf("err %v", c.Err())
	}
	txt := tr.String()
	for _, want := range []string{"first output from the server", "window-change 100x30 sent", "session channel closed", "bytes of output"} {
		if !strings.Contains(txt, want) {
			t.Errorf("trace lacks %q:\n%s", want, txt)
		}
	}
}

// A server that closes the session right after the shell started, without
// output (APC cards with a wrong login), is reported as such, not as a lost
// connection.
func TestClosedAfterLogin(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.silent.Store(true)
	sec := secret.New([]byte("pw"))
	c, err := DialSSH(context.Background(), srv.host("u"), &sec, 80, 24, SSHOptions{})
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 64)
	for {
		if _, err := c.Read(buf); err != nil {
			break
		}
	}
	<-c.Done()
	if !errors.Is(c.Err(), ErrClosedAfterLogin) {
		t.Fatalf("err %v", c.Err())
	}
}
