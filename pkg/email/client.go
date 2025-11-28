package email

import (
	"crypto/tls"
	"fmt"

	"gopkg.in/gomail.v2"
)

// Client 邮件客户端
type Client struct {
	smtpHost string
	smtpPort int
	username string
	password string
	from     string
}

// Config 邮件客户端配置
type Config struct {
	SMTPHost string
	SMTPPort int
	Username string
	Password string
	From     string
}

// NewClient 创建邮件客户端
func NewClient(cfg *Config) *Client {
	return &Client{
		smtpHost: cfg.SMTPHost,
		smtpPort: cfg.SMTPPort,
		username: cfg.Username,
		password: cfg.Password,
		from:     cfg.From,
	}
}

// SendHTML 发送HTML邮件
func (c *Client) SendHTML(to, subject, htmlBody string) error {
	// 创建邮件消息
	m := gomail.NewMessage()
	m.SetHeader("From", c.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	// 创建拨号器
	d := gomail.NewDialer(c.smtpHost, c.smtpPort, c.username, c.password)

	// 跳过证书验证（开发环境）
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	// 发送邮件
	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// SendPlainText 发送纯文本邮件
func (c *Client) SendPlainText(to, subject, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", c.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/plain", body)

	d := gomail.NewDialer(c.smtpHost, c.smtpPort, c.username, c.password)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
