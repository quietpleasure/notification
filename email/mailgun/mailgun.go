package mailgun

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/mailgun/mailgun-go/v5"

	"github.com/quietpleasure/notification"
)

const defaultTimeout = 30 * time.Second

type Config struct {
	PrivatKey  string        `yaml:"privat_key"`
	Domain     string        `yaml:"domain"`
	EmailFrom  string        `yaml:"email_from"`
	FromName   string        `yaml:"from_name"`
	EmailAdmin []string      `yaml:"admin_mail"`
	EU         bool          `yaml:"eu"`      // использовать EU-регион (https://api.eu.mailgun.net)
	Timeout    time.Duration `yaml:"timeout"` // таймаут на отправку одного сообщения, по умолчанию 30s
}

type Sender struct {
	cfg *Config
	mg  *mailgun.Client
}

func New(cfg *Config) (*Sender, error) {
	mg := mailgun.NewMailgun(cfg.PrivatKey)
	if cfg.EU {
		if err := mg.SetAPIBase(mailgun.APIBaseEU); err != nil {
			return nil, err
		}
	}
	mg.SetHTTPClient(&http.Client{
		Timeout: defaultTimeout,
		Transport: &http.Transport{
			DialContext:           (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
			TLSHandshakeTimeout:   time.Second,
			ResponseHeaderTimeout: time.Second * 15,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   100,
			IdleConnTimeout:       60 * time.Second,
		},
	})
	return &Sender{cfg: cfg, mg: mg}, nil
}

func (s *Sender) String() string {
	return "email"
}

func (s *Sender) SendMessage(message notification.Message, attachments ...notification.Attachment) error {
	if len(message.Address) == 0 {
		return errors.New("no recipients")
	}

	from := s.cfg.EmailFrom
	if s.cfg.FromName != "" {
		from = fmt.Sprintf("%s <%s>", s.cfg.FromName, s.cfg.EmailFrom)
	}

	timeout := s.cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Mailgun принимает до MaxNumberOfRecipients адресатов за один запрос.
	for start := 0; start < len(message.Address); start += mailgun.MaxNumberOfRecipients {
		end := min(start+mailgun.MaxNumberOfRecipients, len(message.Address))

		m := mailgun.NewMessage(s.cfg.Domain, from, message.Subject, "")
		m.SetHTML(string(message.Content))
		for _, addr := range message.Address[start:end] {
			// Пустые recipient-variables включают batch sending: каждый адресат
			// получает отдельное письмо и не видит остальных (как в ahasend).
			if err := m.AddRecipientAndVariables(addr, map[string]any{}); err != nil {
				return err
			}
		}
		for _, a := range attachments {
			m.AddBufferAttachment(a.Filename, a.Content)
		}

		if _, err := s.mg.Send(ctx, m); err != nil {
			return fmt.Errorf("mailgun send failed: %w", err)
		}
	}
	return nil
}

var _ notification.Notificator = (*Sender)(nil)
