package auth

import (
	"fmt"
	"net"
	"net/smtp"
	"os"
	"time"
)

func sendMail(to, message string) error {
	addr := os.Getenv("SMTP_ADDR")
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	conn, err := net.DialTimeout("tcp", addr, 4*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(8 * time.Second))
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Close()
	if err = c.Mail("accounts@docdigitalsign.test"); err != nil {
		return err
	}
	if err = c.Rcpt(to); err != nil {
		return err
	}
	body, err := c.Data()
	if err != nil {
		return err
	}
	if _, err = fmt.Fprint(body, message); err != nil {
		return err
	}
	return body.Close()
}
