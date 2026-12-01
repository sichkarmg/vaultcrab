// SPDX-License-Identifier: MIT

package connect

import (
	"context"
	"crypto/rsa"
	"fmt"
	"slices"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
)

// Old devices (network gear, UPS and PDU cards) may have host keys so short
// that they can be broken, such as 768-bit RSA. Go refuses RSA keys under
// 1024 bits altogether; the binary turns that check off (godebug
// rsa1024min=0 in go.mod) and Vaultcrab checks the host key itself: a weak
// key is used only when the user accepts it (HostKeyPolicy.Weak), and every
// connection that uses one, or weak algorithms, shows a warning.

// MinRSABits is the shortest RSA host key accepted without asking.
const MinRSABits = 1024

// weakHostKey describes why key is too weak to be trusted ("768-bit RSA"),
// "" if it is not.
func weakHostKey(key ssh.PublicKey) string {
	ck, ok := key.(ssh.CryptoPublicKey)
	if !ok {
		return ""
	}
	if k, ok := ck.CryptoPublicKey().(*rsa.PublicKey); ok && k.N.BitLen() < MinRSABits {
		return fmt.Sprintf("%d-bit RSA", k.N.BitLen())
	}
	return ""
}

// WeakHostKeyError: a weak host key was not accepted.
type WeakHostKeyError struct {
	Host, Fingerprint string
	Weak              string // "768-bit RSA"
	Reason            string // why it was refused ("" = the user refused it)
}

func (e *WeakHostKeyError) Error() string {
	why := "refused"
	if e.Reason != "" {
		why = "refused: " + e.Reason
	}
	return fmt.Sprintf("host key of %s is an insecure %s key (%s), %s; to connect anyway accept it in the dialog or add the line %q to the file weak_host_keys next to known_hosts",
		e.Host, e.Weak, e.Fingerprint, why, e.Host+" "+e.Fingerprint)
}

// weakAlgorithms returns the algorithms of a that are insecure (offered
// with ssh.legacy_algorithms only).
func weakAlgorithms(a ssh.NegotiatedAlgorithms) []string {
	ins := ssh.InsecureAlgorithms()
	var out []string
	add := func(name string, list []string) {
		if name != "" && slices.Contains(list, name) && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	add(a.KeyExchange, ins.KeyExchanges)
	add(a.HostKey, ins.HostKeys)
	for _, d := range []ssh.DirectionAlgorithms{a.Write, a.Read} {
		add(d.Cipher, ins.Ciphers)
		add(d.MAC, ins.MACs)
	}
	return out
}

// warnings collects the security warnings of a connection (all its hops).
type warnings struct {
	mu   sync.Mutex
	list []string
}

type warningsKey struct{}

// withWarnings returns ctx with a collector of warnings (the one already in
// ctx, if any: the hops of one connection share it).
func withWarnings(ctx context.Context) (context.Context, *warnings) {
	if w, ok := ctx.Value(warningsKey{}).(*warnings); ok {
		return ctx, w
	}
	w := &warnings{}
	return context.WithValue(ctx, warningsKey{}, w), w
}

// warnf records a warning of the connection in ctx (and in its trace).
func warnf(ctx context.Context, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	tracef(ctx, "warning: %s", msg)
	if w, ok := ctx.Value(warningsKey{}).(*warnings); ok {
		w.mu.Lock()
		w.list = append(w.list, msg)
		w.mu.Unlock()
	}
}

func (w *warnings) get() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.list)
}

// warnWeakAlgorithms records the insecure algorithms negotiated with addr.
func warnWeakAlgorithms(ctx context.Context, addr string, c ssh.Conn) {
	am, ok := c.(ssh.AlgorithmsConnMetadata)
	if !ok {
		return
	}
	if weak := weakAlgorithms(am.Algorithms()); len(weak) > 0 {
		warnf(ctx, "%s: weak algorithms %s (ssh.legacy_algorithms)", addr, strings.Join(weak, ", "))
	}
}

// Warnings returns the security warnings of the connection: a weak host key
// accepted by the user, weak algorithms negotiated.
func (c *Conn) Warnings() []string { return c.warnings }
