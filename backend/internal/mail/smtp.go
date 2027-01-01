package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

const (
	// smtpTimeout is how long sending one message may take.
	smtpTimeout = 15 * time.Second
	// implicitTLSPort is the port where TLS starts before the first command.
	implicitTLSPort = "465"
)

// SMTPConfig holds the settings of an SMTP server.
type SMTPConfig struct {
	Host, Port string
	// Username and Password are both empty for a server without a login.
	Username, Password string
	// From is the sender, such as "SafeStep <no-reply@example.com>".
	From string
}

// SMTPMailer sends each message through an SMTP server.
type SMTPMailer struct {
	config SMTPConfig
	from   *mail.Address
	// roots are the trusted certificates. Nil means those of the system.
	roots *x509.CertPool
}

// NewSMTPMailer checks the settings. It does not connect yet.
func NewSMTPMailer(config SMTPConfig) (SMTPMailer, error) {
	if config.Host == "" {
		return SMTPMailer{}, errors.New("SMTP_HOST is required")
	}
	if (config.Username == "") != (config.Password == "") {
		return SMTPMailer{}, errors.New("SMTP_USERNAME and SMTP_PASSWORD are needed together")
	}
	from, err := mail.ParseAddress(config.From)
	if err != nil {
		return SMTPMailer{}, fmt.Errorf("MAIL_FROM: %w", err)
	}
	return SMTPMailer{config: config, from: from}, nil
}

// Send delivers one message. Only a server on this computer may work without
// TLS, because messages carry links that give access to accounts.
func (m SMTPMailer) Send(ctx context.Context, msg Message) error {
	to, data, err := m.compose(msg, time.Now())
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, smtpTimeout)
	defer cancel()
	if err := m.deliver(ctx, to, data); err != nil {
		// Closing the connection hides why it ended, so the context says it.
		if ctx.Err() != nil {
			return fmt.Errorf("smtp: %w", ctx.Err())
		}
		return fmt.Errorf("smtp: %w", err)
	}
	return nil
}

func (m SMTPMailer) deliver(ctx context.Context, to string, data []byte) error {
	tlsConfig := &tls.Config{ServerName: m.config.Host, MinVersion: tls.VersionTLS12, RootCAs: m.roots}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(m.config.Host, m.config.Port))
	if err != nil {
		return err
	}
	// Ending the context closes the connection, which stops every step below.
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	if m.config.Port == implicitTLSPort {
		conn = tls.Client(conn, tlsConfig)
	}

	client, err := smtp.NewClient(conn, m.config.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()

	if err := client.Hello(domainOf(m.from.Address)); err != nil {
		return err
	}
	if m.config.Port != implicitTLSPort {
		if offered, _ := client.Extension("STARTTLS"); offered {
			if err := client.StartTLS(tlsConfig); err != nil {
				return err
			}
		} else if !isLocal(m.config.Host) {
			return errors.New("the server offers no TLS")
		}
	}
	if m.config.Username != "" {
		auth := smtp.PlainAuth("", m.config.Username, m.config.Password, m.config.Host)
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	if err := client.Mail(m.from.Address); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(data); err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return err
	}
	// The server has the message now. An error while leaving changes nothing.
	_ = client.Quit()
	return nil
}

// compose returns the address of the receiver and the message with its headers.
func (m SMTPMailer) compose(msg Message, now time.Time) (string, []byte, error) {
	if strings.ContainsAny(msg.To+msg.Subject, "\r\n") {
		return "", nil, errors.New("mail: line break in the address or the subject")
	}
	to, err := mail.ParseAddress(msg.To)
	if err != nil {
		return "", nil, fmt.Errorf("mail: receiver: %w", err)
	}

	var data bytes.Buffer
	for _, header := range [][2]string{
		{"Date", now.Format(time.RFC1123Z)},
		{"Message-ID", "<" + rand.Text() + "@" + domainOf(m.from.Address) + ">"},
		{"From", m.from.String()},
		{"To", to.String()},
		{"Subject", mime.QEncoding.Encode("utf-8", msg.Subject)},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
	} {
		fmt.Fprintf(&data, "%s: %s\r\n", header[0], header[1])
	}
	data.WriteString("\r\n")
	body := quotedprintable.NewWriter(&data)
	if _, err := body.Write([]byte(msg.Text)); err != nil {
		return "", nil, err
	}
	if err := body.Close(); err != nil {
		return "", nil, err
	}
	return to.Address, data.Bytes(), nil
}

func domainOf(address string) string {
	return address[strings.LastIndex(address, "@")+1:]
}

func isLocal(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
