package notification

type Notification struct {
	To      string
	Subject string
	Body    string
}

type Sender interface {
	Send(notification Notification) error
}

type EmailSender struct {
	SMTPHost string
	SMTPPort int
	From     string
}

func (e *EmailSender) Send(notification Notification) error {
	// Email sending logic here
	return nil
}

type SMSSender struct {
	APIKey string
}

func (s *SMSSender) Send(notification Notification) error {
	// SMS sending logic here
	return nil
}

type PushSender struct {
	ServerKey string
}

func (p *PushSender) Send(notification Notification) error {
	// Push notification logic here
	return nil
}
