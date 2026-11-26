package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/quietpleasure/notification"
)

var _ notification.Notificator = (*Sender)(nil)

const (
	requestMessage = "sendMessage"
	requestUpdates = "getUpdates"
)

type Config struct {
	Token   string        `yaml:"token"`
	Chats   []string      `yaml:"admin_chat"`
	Timeout time.Duration `yaml:"timeout"`
}

type Sender struct {
	cfg    *Config
	client *http.Client
}

func New(cfg *Config) *Sender {
	return &Sender{
		cfg: cfg,
		client: &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				DialContext:           (&net.Dialer{Timeout: time.Second}).DialContext,
				TLSHandshakeTimeout:   time.Second,
				ResponseHeaderTimeout: time.Second * 3,
				MaxIdleConns:          100,
				MaxIdleConnsPerHost:   100,
				IdleConnTimeout:       60 * time.Second,
			},
		},
	}
}

func (s *Sender) String() string {
	return "telegram"
}

func (s *Sender) SendMessage(message notification.Message, attachments ...notification.Attachment) error {
	//TODO: implement attacments for telegram
	//TODO: при рассылке вылетит при первой неудаче
	for _, address := range message.Address {
		chatid, err := strconv.Atoi(address)
		if err != nil {
			return err
		}
		if err := s.newRequest(chatid, string(message.Content), requestMessage); err != nil {
			return err
		}

	}
	return nil
}

func (s *Sender) newRequest(chatid int, text, request string) error {
	reqBody := struct {
		ChatId    int    `json:"chat_id"`
		Text      string `json:"text"`
		ParseMode string `json:"parse_mode"`
	}{
		ChatId:    chatid,
		Text:      text,
		ParseMode: "html",
	}
	buf := new(bytes.Buffer)
	if err := json.NewEncoder(buf).Encode(reqBody); err != nil {
		return fmt.Errorf("encode body JSON: %w", err)
	}
	req, err := http.NewRequest(
		http.MethodPost,
		fmt.Sprintf("https://api.telegram.org/bot%s/%s",
			s.cfg.Token,
			request,
		),
		buf)
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		var errResponse struct {
			OK          bool   `json:"ok"`
			Code        int    `json:"error_code"`
			Description string `json:"description"`
		}
		if err := json.NewDecoder(res.Body).Decode(&errResponse); err != nil {
			return fmt.Errorf("decode json telegram errResponse: %w", err)
		}

		if (errResponse.Code == http.StatusBadRequest || errResponse.Code == http.StatusForbidden) && containsSubStringInList(errResponse.Description, notRetryError) {
			return nil
		}
		return fmt.Errorf("error telegram-api response -> code: %d| %s", errResponse.Code, errResponse.Description)
	}
	return nil
}

var notRetryError []string = []string{
	"user not found",
	"bot was blocked by the user",
	"bot was kicked from the group chat",
	"bot can't send messages to bots",
	"user is deactivated",
}

func containsSubStringInList(str string, list []string) bool {
	for _, s := range list {
		if strings.Contains(str, s) {
			return true
		}
	}
	return false
}
