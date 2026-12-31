---
title: Test the email your application sends with Mailpit
description: Catch outgoing mail on your own machine, read it in the browser, send test messages and check them from a script without reaching real inboxes.
packages: [mailpit]
tested: {mailpit: 1.35.1}
updated: 2026-12-30
---
When you develop an application that sends email, you need to see those messages without delivering them to real people. Mailpit is a pretend mail server for that. Your application hands it messages with SMTP, the protocol used to send mail, and Mailpit keeps them. You read them on a web page or ask for them from a script. It does not deliver them anywhere unless you configure it to.

Two defaults matter. Mailpit listens on every network interface, without a password, so others on your network could read the captured mail. It also asks GitHub for the latest version of Mailpit. The command below changes both.

## Start Mailpit

The first line installs `curl` and `jq`, to query Mailpit, and Python, for a sample application.

```sh
sudo apt-get install -y curl jq python3
mkdir -p ~/mail-demo && cd ~/mail-demo
mailpit --listen 127.0.0.1:8025 --smtp 127.0.0.1:1025 --disable-version-check >mailpit.log 2>&1 &
sleep 1
cat mailpit.log
```

`--listen` sets the address of the web page, `--smtp` the address that receives mail, and `--disable-version-check` turns the GitHub request off. The date will be yours:

```text
time="2026/12/31 02:54:37" level=info msg="[smtpd] starting on 127.0.0.1:1025 (no encryption)"
time="2026/12/31 02:54:37" level=info msg="[http] starting on 127.0.0.1:8025"
time="2026/12/31 02:54:37" level=info msg="[http] accessible via http://127.0.0.1:8025/"
```

Open `http://127.0.0.1:8025` in a browser and leave it open: new messages appear as they arrive.

## Send a test message

`mailpit sendmail` reads a message from the terminal and hands it to the server given with `-S`. A message is a few header lines, an empty line and the text. `-f` sets the sender the server sees.

```sh
printf 'From: app@example.com\nTo: grace@example.com\nSubject: Reset your password\n\nUse the link we sent.\n' |
  mailpit sendmail -S 127.0.0.1:1025 -f app@example.com grace@example.com
```

It prints nothing when it works.

## Point your application at it

In the settings of your application, use server `127.0.0.1`, port `1025`, with no user, password or encryption. This small Python program plays that role and sends a message with plain text, HTML and an attached file:

```sh
cat > send.py <<'EOF'
import smtplib
from email.message import EmailMessage

msg = EmailMessage()
msg["From"] = "shop@example.com"
msg["To"] = "ada@example.com"
msg["Subject"] = "Your order 1042"
msg.set_content("Your order 1042 is on its way.\n")
msg.add_alternative("<p>Your order <b>1042</b> is on its way.</p>", subtype="html")
msg.add_attachment(b"total,12.50\n", maintype="text", subtype="csv", filename="invoice.csv")

with smtplib.SMTP("127.0.0.1", 1025) as smtp:
    smtp.send_message(msg)
EOF
python3 send.py
```

In the web page, open the order to see the HTML and text versions, the headers and the attachment.

## Check the messages from a script

The web page uses an HTTP interface that you can call too. This lists recipient, subject and number of attachments, newest first:

```sh
curl -s http://127.0.0.1:8025/api/v1/messages |
  jq -r '.messages[] | "\(.To[0].Address) | \(.Subject) | \(.Attachments)"'
```

```text
ada@example.com | Your order 1042 | 1
grace@example.com | Reset your password | 0
```

To find one message, search. `to:` and `subject:` narrow the result, and every term must match:

```sh
curl -sG http://127.0.0.1:8025/api/v1/search --data-urlencode 'query=to:grace@example.com subject:password' |
  jq .messages_count
```

```text
1
```

The same search text works in the box of the web page. `latest` stands for the newest message, which is handy in an automated test:

```sh
curl -s http://127.0.0.1:8025/api/v1/message/latest | jq -r .Text
```

```text
Your order 1042 is on its way.

```

## Keep or clear the mail

As started above, Mailpit forgets everything when it stops. `--database` names a file that keeps the messages. Stop it, start it again with a file, and send the order once more:

```sh
kill %1; wait
mailpit --listen 127.0.0.1:8025 --smtp 127.0.0.1:1025 --disable-version-check --database mail.db >mailpit.log 2>&1 &
sleep 1
python3 send.py
curl -s http://127.0.0.1:8025/api/v1/messages | jq .total
```

```text
1
```

Before a new test run, you can empty the inbox. This deletes every stored message and cannot be undone:

```sh
curl -s -X DELETE http://127.0.0.1:8025/api/v1/messages
echo
curl -s http://127.0.0.1:8025/api/v1/messages | jq .total
```

```text
ok
0
```

## Common problems

**`address already in use`.** Another Mailpit or another program holds the port. Stop it or choose other numbers in `--listen` and `--smtp`.

```sh
mailpit --listen 127.0.0.1:8025 --smtp 127.0.0.1:1025 --disable-version-check || echo "status $?"
```

```text
…
status 1
```

**The application cannot connect.** With `127.0.0.1`, Mailpit only accepts programs on the same machine. If your application runs in a container or on another computer, start Mailpit with `--smtp 0.0.0.0:1025`, which receives mail on every network interface, and give the application the address of your computer. Do it only on a trusted network, and leave `--listen` as it is so that nobody else can read the messages.

**Old messages disappear.** Mailpit keeps 500 by default. Change the limit with `--max`.

When you finish, stop the server:

```sh
kill %1
```

## Next steps

- [Mailpit documentation](https://mailpit.axllent.org/docs/), including forwarding and authentication.
- [Search filters](https://mailpit.axllent.org/docs/usage/search-filters/), with dates, tags and attachments.
- `mailpit --help` lists every option; most can also be set with environment variables that start with `MP_`.
