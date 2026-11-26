package ahasend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/quietpleasure/notification"
)

var _ notification.Notificator = (*Sender)(nil)

type Config struct {
	PrivatKey  string   `yaml:"privat_key"`
	EmailFrom  string   `yaml:"email_from"`
	FromName   string   `yaml:"from_name"`
	EmailAdmin []string `yaml:"admin_mail"`
}

type Sender struct {
	cfg    *Config
	client *http.Client
}

func New(cfg *Config) *Sender {
	return &Sender{
		cfg: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				DialContext:           (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
				TLSHandshakeTimeout:   time.Second,
				ResponseHeaderTimeout: time.Second * 15,
				MaxIdleConns:          100,
				MaxIdleConnsPerHost:   100,
				IdleConnTimeout:       60 * time.Second,
			},
		},
	}
}

/*
curl https://api.ahasend.com/v1/email/send
    -X POST
    -H 'Content-Type: application/json'
    -H 'X-Api-Key: YOUR-API-KEY'
    -d '{
        "from": {
            "name": "My awesome startup",
            "email": "info@example.com"
        },
        "recipients": [
            {
                "name": "Someone",
                "email": "someone@example.com"
            }
        ],
        "content": {
            "subject": "Sample email",
            "text_body": "Plain text body",
            "html_body": "<p>This is the <b>HTML</b> body</p>",
        }
    }'
*/

func (s *Sender) String() string {
	return "email"
}

func (s *Sender) SendMessage(message notification.Message, attachments ...notification.Attachment) error {
	mes := messageRequest{
		From: address{
			Name:  s.cfg.FromName,
			Email: s.cfg.EmailFrom,
		},
		Content: content{
			Subject:  message.Subject,
			HTMLBody: string(message.Content),
		},
	}
	for _, a := range message.Address {
		mes.Recipients = append(mes.Recipients, address{
			Email: a,
		})
	}

	body, err := json.Marshal(mes)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.ahasend.com/v1/email/send", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Add("X-Api-Key", s.cfg.PrivatKey)
	req.Header.Add("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("read body failed sended message: %s", err)
		}
		var errResponse response
		if err := json.Unmarshal(body, &errResponse); err != nil {
			return fmt.Errorf("unmarshal body failed sended messag: %s", err)
		}
		return fmt.Errorf("%v", errResponse.Errors)
	}
	return nil
}

type response struct {
	// {
	// 	"success_count": 1,
	// 	"fail_count": 0,
	// 	"failed_recipients": [],
	// 	"errors": []
	// }
	Errors []any
}

type address struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type content struct {
	Subject  string `json:"subject"`
	TextBody string `json:"text_body"`
	HTMLBody string `json:"html_body"`
}
type messageRequest struct {
	From       address   `json:"from"`
	Recipients []address `json:"recipients"`
	Content    content   `json:"content"`
}
