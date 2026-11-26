package notification

import (
	"context"
	"fmt"
	"time"
)

type Message struct {
	Address []string
	Content []byte
	Subject string
}

type Attachment struct {
	Filename    string
	Content     []byte
	ContentType string
}

type Notificator interface {
	SendMessage(message Message, attachments ...Attachment) error
	String() string
}

type Feedback struct {
	Err     error
	Message string
}

type Effector func(Message, ...Attachment) error

func RetrySendMessage(ctx context.Context, effector Effector, feedback chan Feedback) Effector {
	return func(mess Message, atch ...Attachment) error {
		var lastErr error
		defer close(feedback)
		for r := 1; r <= 3; r++ {
			lastErr = effector(mess, atch...)
			if lastErr == nil {
				feedback <- Feedback{
					Message: "successful sended message",
				}
				return nil
			}
			if r == 3 {
				break
			}
			delay := time.Second << uint(r)
			feedback <- Feedback{
				Message: fmt.Sprintf("attempt [%d] FAILED -> ERROR: %s | retrying after: %s", r, lastErr, delay),
				Err:     lastErr,
			}
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				feedback <- Feedback{Message: "sending message stopped via context", Err: ctx.Err()}
				return ctx.Err()
			}
		}
		finalErr := fmt.Errorf("failed to send message after 3 attempts: last error: %v", lastErr)
		feedback <- Feedback{Message: finalErr.Error(), Err: finalErr}
		return finalErr
	}
}

