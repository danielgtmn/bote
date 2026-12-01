// Package smtptest is a small SMTP server for tests: STARTTLS or implicit
// TLS with a generated certificate, AUTH PLAIN and LOGIN, and replies that a
// test can change (e.g. a 550 for one recipient).
package smtptest

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"fmt"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// Mail is one received message.
type Mail struct {
	From string
	To   []string
	Data string
	User string // the user who signed in, empty without AUTH
}

// Options configure a Server.
type Options struct {
	// StartTLS offers STARTTLS; ImplicitTLS speaks TLS at once.
	StartTLS    bool
	ImplicitTLS bool
	// Username and Password, if set, are required (AUTH PLAIN or LOGIN).
	Username, Password string
	// RcptReply returns a reply line for RCPT TO:<addr>, e.g.
	// "550 5.1.1 no such user"; empty accepts.
	RcptReply func(addr string) string
	// DataReply is the reply after the data, default "250 OK".
	DataReply string
}

// Server is a running test server.
type Server struct {
	Addr string
	Host string
	Port int
	// RootCAs trusts the server's certificate.
	RootCAs *x509.CertPool

	opts Options
	ln   net.Listener
	tls  *tls.Config
	mu   sync.Mutex
	mail []Mail
	wg   sync.WaitGroup
}

// Start starts a server on 127.0.0.1 and stops it when the test ends.
func Start(t testing.TB, opts Options) *Server {
	t.Helper()
	cert, pool := selfSigned(t)
	s := &Server{opts: opts, RootCAs: pool, tls: &tls.Config{Certificates: []tls.Certificate{cert}}}
	var err error
	if opts.ImplicitTLS {
		s.ln, err = tls.Listen("tcp", "127.0.0.1:0", s.tls)
	} else {
		s.ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		t.Fatal(err)
	}
	s.Addr = s.ln.Addr().String()
	s.Host = "127.0.0.1"
	s.Port = s.ln.Addr().(*net.TCPAddr).Port
	s.wg.Add(1)
	go s.serve()
	t.Cleanup(func() { s.ln.Close(); s.wg.Wait() })
	return s
}

// Mails returns the received messages.
func (s *Server) Mails() []Mail {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Mail(nil), s.mail...)
}

func (s *Server) serve() {
	defer s.wg.Done()
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(30 * time.Second))
			s.session(c)
		}()
	}
}

func (s *Server) session(c net.Conn) {
	r, w := bufio.NewReader(c), bufio.NewWriter(c)
	reply := func(lines ...string) {
		for _, l := range lines {
			_, _ = w.WriteString(l + "\r\n")
		}
		_ = w.Flush()
	}
	secure := s.opts.ImplicitTLS
	var user string
	var cur *Mail
	reply("220 smtptest ready")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		verb, arg, _ := strings.Cut(line, " ")
		switch strings.ToUpper(verb) {
		case "EHLO", "HELO":
			ext := []string{"250-smtptest", "250-8BITMIME", "250-SMTPUTF8"}
			if s.opts.StartTLS && !secure {
				ext = append(ext, "250-STARTTLS")
			}
			if s.opts.Username != "" && secure {
				ext = append(ext, "250-AUTH PLAIN LOGIN")
			}
			ext = append(ext, "250 ENHANCEDSTATUSCODES")
			reply(ext...)
		case "STARTTLS":
			if !s.opts.StartTLS || secure {
				reply("502 5.5.1 not offered")
				continue
			}
			reply("220 2.0.0 go ahead")
			tc := tls.Server(c, s.tls)
			if err := tc.Handshake(); err != nil {
				return
			}
			c, secure = tc, true
			r, w = bufio.NewReader(tc), bufio.NewWriter(tc)
		case "AUTH":
			mech, rest, _ := strings.Cut(arg, " ")
			var u, p string
			switch strings.ToUpper(mech) {
			case "PLAIN":
				if rest == "" {
					reply("334 ")
					rest, _ = r.ReadString('\n')
				}
				raw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(rest))
				parts := strings.Split(string(raw), "\x00")
				if len(parts) == 3 {
					u, p = parts[1], parts[2]
				}
			case "LOGIN":
				reply("334 VXNlcm5hbWU6")
				l1, _ := r.ReadString('\n')
				reply("334 UGFzc3dvcmQ6")
				l2, _ := r.ReadString('\n')
				ub, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(l1))
				pb, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(l2))
				u, p = string(ub), string(pb)
			default:
				reply("504 5.5.4 unknown mechanism")
				continue
			}
			if u == s.opts.Username && p == s.opts.Password {
				user = u
				reply("235 2.7.0 ok")
			} else {
				reply("535 5.7.8 bad credentials")
			}
		case "MAIL":
			if s.opts.Username != "" && user == "" {
				reply("530 5.7.0 authentication required")
				continue
			}
			cur = &Mail{From: addr(arg), User: user}
			reply("250 2.1.0 ok")
		case "RCPT":
			if cur == nil {
				reply("503 5.5.1 MAIL first")
				continue
			}
			a := addr(arg)
			if s.opts.RcptReply != nil {
				if rep := s.opts.RcptReply(a); rep != "" {
					reply(rep)
					continue
				}
			}
			cur.To = append(cur.To, a)
			reply("250 2.1.5 ok")
		case "DATA":
			if cur == nil || len(cur.To) == 0 {
				reply("503 5.5.1 RCPT first")
				continue
			}
			reply("354 go ahead")
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				b.WriteString(strings.TrimPrefix(l, "."))
			}
			cur.Data = b.String()
			rep := s.opts.DataReply
			if rep == "" {
				rep = "250 2.0.0 queued"
			}
			if strings.HasPrefix(rep, "2") {
				s.mu.Lock()
				s.mail = append(s.mail, *cur)
				s.mu.Unlock()
			}
			cur = nil
			reply(rep)
		case "RSET":
			cur = nil
			reply("250 2.0.0 ok")
		case "NOOP":
			reply("250 2.0.0 ok")
		case "QUIT":
			reply("221 2.0.0 bye")
			return
		default:
			reply("502 5.5.2 unknown command")
		}
	}
}

func addr(arg string) string {
	_, a, _ := strings.Cut(arg, ":")
	a = strings.TrimSpace(a)
	if i := strings.IndexByte(a, '>'); i >= 0 {
		a = a[:i]
	}
	return strings.TrimPrefix(a, "<")
}

func selfSigned(t testing.TB) (tls.Certificate, *x509.CertPool) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "smtptest"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pool
}

// String describes the server.
func (s *Server) String() string { return fmt.Sprintf("smtptest at %s", s.Addr) }
