package mail

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http/httptest"
	"net/mail"
	"strings"
	"testing"
	"time"
)

// smtpServer is a small SMTP server for one message. With a certificate it
// offers STARTTLS.
type smtpServer struct {
	port        string
	certificate *tls.Certificate
	commands    []string
	data        string
	done        chan struct{}
}

func startSMTP(t *testing.T, certificate *tls.Certificate) *smtpServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	s := &smtpServer{port: port, certificate: certificate, done: make(chan struct{})}
	go func() {
		defer close(s.done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		s.serve(conn)
	}()
	return s
}

func (s *smtpServer) serve(conn net.Conn) {
	defer func() { conn.Close() }()
	reader := bufio.NewReader(conn)
	say := func(line string) { io.WriteString(conn, line+"\r\n") }
	say("220 test")
	secure := false
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		s.commands = append(s.commands, line)
		switch strings.ToUpper(strings.Fields(line)[0]) {
		case "EHLO":
			if s.certificate != nil && !secure {
				say("250-test")
				say("250 STARTTLS")
			} else {
				say("250-test")
				say("250 AUTH PLAIN")
			}
		case "STARTTLS":
			say("220 ready")
			conn = tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{*s.certificate}})
			reader, secure = bufio.NewReader(conn), true
		case "AUTH":
			say("235 ok")
		case "DATA":
			say("354 go")
			var data strings.Builder
			for {
				line, err := reader.ReadString('\n')
				if err != nil || line == ".\r\n" {
					break
				}
				data.WriteString(strings.TrimPrefix(line, "."))
			}
			s.data = data.String()
			say("250 ok")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

func smtpMailer(t *testing.T, config SMTPConfig) SMTPMailer {
	t.Helper()
	if config.From == "" {
		config.From = "SafeStep <no-reply@safestep.example.test>"
	}
	mailer, err := NewSMTPMailer(config)
	if err != nil {
		t.Fatal(err)
	}
	return mailer
}

func TestSMTP_SendsMessage(t *testing.T) {
	// The test certificate of httptest is valid for 127.0.0.1.
	site := httptest.NewTLSServer(nil)
	defer site.Close()
	roots := x509.NewCertPool()
	roots.AddCert(site.Certificate())

	for name, certificate := range map[string]*tls.Certificate{"local server": nil, "starttls": &site.TLS.Certificates[0]} {
		t.Run(name, func(t *testing.T) {
			server := startSMTP(t, certificate)
			mailer := smtpMailer(t, SMTPConfig{Host: "127.0.0.1", Port: server.port, Username: "user", Password: "sample"})
			mailer.roots = roots
			text := "سلام. Open https://safestep.example.test/reset-password?token=abc=123\n.\nend"
			if err := mailer.Send(context.Background(), Message{To: "sara@example.test", Subject: "Réset", Text: text}); err != nil {
				t.Fatal(err)
			}
			<-server.done

			log := strings.Join(server.commands, "\n")
			for _, want := range []string{"EHLO safestep.example.test", "AUTH PLAIN", "MAIL FROM:<no-reply@safestep.example.test>", "RCPT TO:<sara@example.test>"} {
				if !strings.Contains(log, want) {
					t.Errorf("no %q in\n%s", want, log)
				}
			}
			if certificate != nil && !strings.Contains(log, "STARTTLS") {
				t.Error("TLS was not used")
			}
			got, err := mail.ReadMessage(strings.NewReader(server.data))
			if err != nil {
				t.Fatal(err)
			}
			subject, _ := new(mime.WordDecoder).DecodeHeader(got.Header.Get("Subject"))
			if subject != "Réset" || got.Header.Get("From") != `"SafeStep" <no-reply@safestep.example.test>` ||
				got.Header.Get("To") != "<sara@example.test>" || got.Header.Get("Message-Id") == "" {
				t.Errorf("headers = %v", got.Header)
			}
			if _, err := got.Header.Date(); err != nil {
				t.Errorf("date: %v", err)
			}
			body, err := io.ReadAll(quotedprintable.NewReader(got.Body))
			if err != nil {
				t.Fatal(err)
			}
			// SMTP ends lines, and the last one, with CRLF.
			if strings.TrimRight(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n") != text {
				t.Errorf("text = %q; want %q", body, text)
			}
		})
	}
}

func TestSMTP_ChecksCertificate(t *testing.T) {
	site := httptest.NewTLSServer(nil)
	defer site.Close()
	server := startSMTP(t, &site.TLS.Certificates[0])
	mailer := smtpMailer(t, SMTPConfig{Host: "127.0.0.1", Port: server.port})
	err := mailer.Send(context.Background(), Message{To: "sara@example.test", Subject: "Hi", Text: "secret"})
	if err == nil || server.data != "" {
		t.Fatalf("sent to a server with an unknown certificate, err = %v", err)
	}
}

func TestSMTP_RefusesWithoutTLS(t *testing.T) {
	// 127.0.0.2 is this computer too, but not one of the names that may skip TLS.
	remote, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Skip("this system has no 127.0.0.2")
	}
	defer remote.Close()
	_, port, _ := net.SplitHostPort(remote.Addr().String())
	received := &smtpServer{done: make(chan struct{})}
	go func() {
		defer close(received.done)
		if conn, err := remote.Accept(); err == nil {
			received.serve(conn)
		}
	}()

	mailer := smtpMailer(t, SMTPConfig{Host: "127.0.0.2", Port: port, Username: "user", Password: "sample"})
	err = mailer.Send(context.Background(), Message{To: "sara@example.test", Subject: "Hi", Text: "secret"})
	if err == nil || !strings.Contains(err.Error(), "TLS") {
		t.Fatalf("error = %v; want one about TLS", err)
	}
	<-received.done
	for _, command := range received.commands {
		if !strings.HasPrefix(command, "EHLO") {
			t.Errorf("sent %q without TLS", command)
		}
	}
}

func TestSMTP_RefusesHeaderInjection(t *testing.T) {
	// Nothing listens here: the message must fail before a connection.
	mailer := smtpMailer(t, SMTPConfig{Host: "127.0.0.1", Port: "1"})
	for _, msg := range []Message{
		{To: "sara@example.test\r\nBcc: all@example.test", Subject: "Hi"},
		{To: "sara@example.test", Subject: "Hi\nBcc: all@example.test"},
	} {
		if err := mailer.Send(context.Background(), msg); err == nil || !strings.Contains(err.Error(), "line break") {
			t.Errorf("error = %v; want one about a line break", err)
		}
	}
}

func TestSMTP_StopsWithContext(t *testing.T) {
	// This server accepts the connection and never answers.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = smtpMailer(t, SMTPConfig{Host: "127.0.0.1", Port: port}).Send(ctx, Message{To: "sara@example.test", Subject: "Hi"})
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 5*time.Second {
		t.Fatalf("error = %v after %v", err, time.Since(start))
	}
}
