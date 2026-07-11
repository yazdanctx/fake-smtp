package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type Email struct {
	ID       int       `json:"id"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Headers  string    `json:"headers"`
	Body     string    `json:"body"`
	Received time.Time `json:"received"`
}

const storeFile = "emails.json"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: smtp serve | list")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "serve":
		serve()
	case "list":
		list()
	default:
		fmt.Printf("unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func loadEmails() []Email {
	data, err := os.ReadFile(storeFile)
	if err != nil {
		return nil
	}
	var emails []Email
	if err := json.Unmarshal(data, &emails); err != nil {
		return nil
	}
	return emails
}

func saveEmails(emails []Email) error {
	data, err := json.MarshalIndent(emails, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(storeFile, data, 0o644)
}

func serve() {
	ln, err := net.Listen("tcp", ":2525")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to listen on :2525: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("smtp listening on :2525")
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "accept error: %v\n", err)
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	var (
		from  string
		to    string
		state = "greeting"
	)

	fmt.Fprintf(conn, "220 localhost SMTP ready\r\n")

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		upper := strings.ToUpper(line)

		switch state {
		case "greeting":
			if upper == "HELO" || upper == "EHLO" || strings.HasPrefix(upper, "HELO ") || strings.HasPrefix(upper, "EHLO ") {
				fmt.Fprintf(conn, "250 Hello\r\n")
				state = "mail"
			} else if upper == "QUIT" {
				fmt.Fprintf(conn, "221 Bye\r\n")
				return
			} else {
				fmt.Fprintf(conn, "502 Command not recognized\r\n")
			}

		case "mail":
			if strings.HasPrefix(upper, "MAIL FROM:") {
				from = extractAddr(line[len("MAIL FROM:"):])
				fmt.Fprintf(conn, "250 OK\r\n")
				state = "rcpt"
			} else if upper == "QUIT" {
				fmt.Fprintf(conn, "221 Bye\r\n")
				return
			} else {
				fmt.Fprintf(conn, "502 Command not recognized\r\n")
			}

		case "rcpt":
			if strings.HasPrefix(upper, "RCPT TO:") {
				to = extractAddr(line[len("RCPT TO:"):])
				fmt.Fprintf(conn, "250 OK\r\n")
				state = "data"
			} else if upper == "QUIT" {
				fmt.Fprintf(conn, "221 Bye\r\n")
				return
			} else {
				fmt.Fprintf(conn, "502 Command not recognized\r\n")
			}

		case "data":
			if upper == "DATA" {
				if from == "" || to == "" {
					fmt.Fprintf(conn, "503 Bad sequence of commands\r\n")
					state = "greeting"
					continue
				}
				fmt.Fprintf(conn, "354 Start mail input, end with <CRLF>.<CRLF>\r\n")
				var dataLines []string
				for scanner.Scan() {
					dataLine := strings.TrimRight(scanner.Text(), "\r")
					if dataLine == "." {
						break
					}
					dataLines = append(dataLines, dataLine)
				}
				raw := strings.Join(dataLines, "\n")
				parts := strings.SplitN(raw, "\n\n", 2)
				var headers, body string
				if len(parts) == 2 {
					headers = parts[0]
					body = parts[1]
				} else {
					body = raw
				}
				emails := loadEmails()
				nextID := 0
				if len(emails) > 0 {
					nextID = emails[len(emails)-1].ID
				}
				emails = append(emails, Email{
					ID:       nextID + 1,
					From:     from,
					To:       to,
					Headers:  headers,
					Body:     body,
					Received: time.Now(),
				})
				if err := saveEmails(emails); err != nil {
					fmt.Fprintf(os.Stderr, "failed to save email: %v\n", err)
				}
				fmt.Fprintf(conn, "250 OK\r\n")
				state = "quit"
			} else if upper == "QUIT" {
				fmt.Fprintf(conn, "221 Bye\r\n")
				return
			} else {
				fmt.Fprintf(conn, "502 Command not recognized\r\n")
			}

		case "quit":
			if upper == "QUIT" {
				fmt.Fprintf(conn, "221 Bye\r\n")
				return
			}
			fmt.Fprintf(conn, "502 Command not recognized\r\n")
		}
	}
}

func extractAddr(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "<") && strings.HasSuffix(raw, ">") {
		raw = raw[1 : len(raw)-1]
	}
	return strings.TrimSpace(raw)
}

func list() {
	emails := loadEmails()
	if len(emails) == 0 {
		fmt.Println("No emails received yet.")
		return
	}
	for _, e := range emails {
		subject := "(no subject)"
		for _, line := range strings.Split(e.Headers, "\n") {
			if strings.HasPrefix(strings.ToLower(line), "subject:") {
				subject = strings.TrimSpace(line[len("Subject:"):])
				break
			}
		}
		fmt.Printf("--- Mail #%d ---\n", e.ID)
		fmt.Printf("From: %s\n", e.From)
		fmt.Printf("To: %s\n", e.To)
		fmt.Printf("Subject: %s\n", subject)
		fmt.Printf("Received: %s\n", e.Received.Format(time.RFC1123))
		fmt.Println()
		fmt.Println(e.Body)
		fmt.Println("---")
		fmt.Println()
	}
}
