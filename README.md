# smtp

- https://www.mailertogo.com/rfc/smtp-deep-dive
- https://emailr.dev/en/blog/how-smtp-works
- https://datatracker.ietf.org/doc/html/rfc5321

A minimal local SMTP server written in Go. Send emails to yourself using netcat and view them in your terminal.

## Build

```bash
go build -o smtp
```

## Usage

### Start the server

```bash
./smtp serve
```

Listens on port `2525`.

### Send an email via netcat

```bash
nc localhost 2525
```

Then type the SMTP conversation:

```
HELO localhost
MAIL FROM:<trump@whitehouse.gov>
RCPT TO:<you@localhost>
DATA
Subject: FAKE NEWS

You're fired.
.
QUIT
```

### View received emails

```bash
./smtp list
```

Output:

```
--- Mail #1 ---
From: trump@whitehouse.gov
To: you@localhost
Subject: FAKE NEWS

You're fired.
---
```

## How it works

This implements a bare-minimum SMTP server that speaks enough of the protocol to accept emails via netcat or any SMTP client pointed at `localhost:2525`. Emails are stored to `emails.json` in the current directory.

Supported commands: `HELO`, `EHLO`, `MAIL FROM`, `RCPT TO`, `DATA`, `QUIT`.

No authentication, no TLS.
