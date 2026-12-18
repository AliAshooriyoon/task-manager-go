package mailer

import (
	"bytes"
	"fmt"
	"log"
	"text/template"
	"time"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type SendGridMailer struct {
	fromEmai string
	apiKey   string
	client   *sendgrid.Client
}

func NewSendGrid(api, fromEmai string) *SendGridMailer {
	client := sendgrid.NewSendClient(api)
	return &SendGridMailer{
		fromEmai: fromEmai,
		apiKey:   api,
		client:   client,
	}
}

func (m SendGridMailer) Send(templateFile, usernameme, email string, data any, isDev bool) error {
	from := mail.NewEmail(FromName, m.fromEmai)
	to := mail.NewEmail(usernameme, email)
	template, err := template.ParseFS(FS, "templates/"+templateFile)
	if err != nil {
		return err
	}
	subject := new(bytes.Buffer)
	if err := template.ExecuteTemplate(subject, "subject", data); err != nil {
		return err
	}
	body := new(bytes.Buffer)
	if err := template.ExecuteTemplate(body, "body", data); err != nil {
		return err
	}
	plainTextContent := ``
	message := mail.NewSingleEmail(from,
		subject.String(),
		to,
		plainTextContent,
		body.String())
	message.SetMailSettings(&mail.MailSettings{
		SandboxMode: &mail.Setting{
			Enable: &(isDev),
		},
	})
	for i := 1; i <= maxRetires; i++ {
		res, err := m.client.Send(message)
		if err != nil {
			log.Printf("failed to send email to %v, attempt %d, of %d ", email, i, maxRetires)
			log.Printf("err message : %v", err.Error())
			time.Sleep(time.Second * time.Duration(i))
			continue
		}
		log.Printf("email sent with status code %d", res.StatusCode)
		return nil
	}
	return fmt.Errorf("could not send email after %d attempts", maxRetires)
}
