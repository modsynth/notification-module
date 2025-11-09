# Notification Module

> Notification service (Email, SMS, Push)

Part of the [Modsynth](https://github.com/modsynth) ecosystem.

## Features

- Email notifications (SMTP)
- SMS notifications (Twilio)
- Push notifications (FCM)

## Installation

```bash
go get github.com/modsynth/notification-module
```

## Quick Start

```go
package main

import "github.com/modsynth/notification-module"

func main() {
    // Email
    emailSender := &notification.EmailSender{
        SMTPHost: "smtp.gmail.com",
        SMTPPort: 587,
        From:     "noreply@example.com",
    }
    emailSender.Send(notification.Notification{
        To:      "user@example.com",
        Subject: "Welcome",
        Body:    "Welcome to our service!",
    })

    // SMS
    smsSender := &notification.SMSSender{APIKey: "your-api-key"}
    smsSender.Send(notification.Notification{
        To:   "+1234567890",
        Body: "Your verification code is 123456",
    })
}
```

## Version

Current version: `v0.1.0`

## License

MIT
