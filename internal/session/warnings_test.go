// SPDX-License-Identifier: MIT

package session

import (
	"context"
	"strings"
	"testing"

	"github.com/sichkarmg/vaultcrab/internal/model"
	"github.com/sichkarmg/vaultcrab/internal/secret"
)

// warnRemote is a connection with security warnings (connect.Conn.Warnings).
type warnRemote struct{ *fakeRemote }

func (warnRemote) Warnings() []string { return []string{"192.0.2.4:22: 768-bit RSA host key"} }

// The security warnings of a connection are shown in the terminal at every
// connection.
func TestConnectionWarnings(t *testing.T) {
	s := New(model.Host{Name: "pdu", User: "u", Addr: "192.0.2.4"}, Options{
		Cols: 100, Rows: 10,
		Secret: func(context.Context) (secret.Secret, error) { return secret.FromString("pw"), nil },
		Dial: func(context.Context, model.Host, *secret.Secret, int, int) (Remote, error) {
			return warnRemote{newFakeRemote()}, nil
		},
	})
	s.Connect()
	wait(t, s, Connected)
	defer s.Close()
	if txt := s.Term.PlainText(); !strings.Contains(txt, "[vaultcrab] warning: insecure connection: 192.0.2.4:22: 768-bit RSA host key") {
		t.Fatalf("no warning in %q", txt)
	}
}
