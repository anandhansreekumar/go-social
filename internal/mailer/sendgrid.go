package mailer

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"time"

	sendgrid "github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
	"go.uber.org/zap"
)

type SendGridMailer struct {
	fromEmail string
	apiKey    string
	client    *sendgrid.Client
	logger    *zap.SugaredLogger
}

// NewSendgrid returns a SendGridMailer that sends from fromEmail using apiKey.
func NewSendgrid(apiKey, fromEmail string, logger *zap.SugaredLogger) (*SendGridMailer, error) {
	if apiKey == "" {
		return &SendGridMailer{}, errors.New("api key is required")
	}

	client := sendgrid.NewSendClient(apiKey)

	return &SendGridMailer{
		apiKey:    apiKey,
		client:    client,
		fromEmail: fromEmail,
		logger:    logger,
	}, nil
}

// Send renders templateFile with data and emails it to the recipient, making up
// to maxRetries attempts on request errors.
func (m *SendGridMailer) Send(templateFile, username, email string, data any, isSandbox bool) (int, error) {
	from := mail.NewEmail(fromName, m.fromEmail)
	to := mail.NewEmail(username, email)

	tmpl, err := template.ParseFS(FS, "templates/"+templateFile)
	if err != nil {
		return -1, err
	}

	subject := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(subject, "subject", data)
	if err != nil {
		return -1, err
	}

	body := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(body, "body", data)
	if err != nil {
		return -1, err
	}

	message := mail.NewSingleEmail(from, subject.String(), to, "", body.String())
	message.SetMailSettings(&mail.MailSettings{
		SandboxMode: &mail.Setting{
			Enable: &isSandbox,
		},
	})

	var retryErr error
	for i := 0; i < maxRetries; i++ {
		res, err := m.client.Send(message)
		if err != nil {
			retryErr = err
			time.Sleep(time.Second * time.Duration(i+1))
			continue
		}

		return res.StatusCode, nil
	}

	return -1, fmt.Errorf("failed to send email after %d attempts, error: %v", maxRetries, retryErr)
}
