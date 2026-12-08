package main

import (
	"fmt"
	"log"
	"net/smtp"
	"sync"
	"time"
)

func emailworker(id int, ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()

	for recipient := range ch {

	smtpHost := "localhost"
	smtpport := "1025"
	/*formattedmsg := fmt.Sprintf(`To: %s
Subject: Email Dispatcher Test

Hello,

I hope this email finds you well.

We are pleased to introduce our new Email Dispatcher application, developed using the Go programming language. This application is designed to simplify and automate the process of sending emails to multiple recipients efficiently and reliably.

The system uses a worker pool architecture with multiple Goroutines and Channels to process email requests concurrently. Instead of sending emails one by one, multiple workers can process different email recipients simultaneously, improving overall performance and reducing processing time.

Our application reads recipient information from a CSV file, including the recipient's name, email address, and company name. Each recipient is assigned to a worker for email processing.

The main objective of this project is to build a scalable and efficient email processing system that can handle a large number of recipients without creating unnecessary Goroutines.

We are currently testing the application using Mailpit, which allows us to capture and inspect outgoing emails locally without sending actual emails to real recipients.

This email is part of our testing process to verify the SMTP connection, email formatting, recipient details, and overall message delivery workflow.

We will continue improving the application by adding better error handling, logging, retry mechanisms, and delivery status tracking to make the system more reliable.

Thank you for your time and support.

Best Regards,

Email Dispatcher Team`, recipient.Emailaddress)

msg := []byte(formattedmsg)*/

msg, err := executeTemplate(recipient)

if err != nil {
    fmt.Printf("worker %d: error executing template for %s: %v\n",
        id, recipient.Emailaddress, err)
    continue
}

fmt.Printf("worker %d: sending email to %s\n",
    id, recipient.Emailaddress)

// Add email headers
formattedMsg := fmt.Sprintf(
    "From: %s\r\n"+
        "To: %s\r\n"+
        "Subject: Welcome to Email Dispatcher\r\n"+
        "MIME-Version: 1.0\r\n"+
        "Content-Type: text/html; charset=UTF-8\r\n"+
        "\r\n%s",
    "cypher2503@gmail.com",
    recipient.Emailaddress,
    msg,
)

// Send email
err = smtp.SendMail(
    smtpHost+":"+smtpport,
    nil,
    "cypher2503@gmail.com",
    []string{recipient.Emailaddress},
    []byte(formattedMsg),
)

if err != nil {
    fmt.Printf("worker %d: failed to send email to %s: %v\n",
        id, recipient.Emailaddress, err)
    continue
}

time.Sleep(13 * time.Millisecond)

fmt.Printf("worker %d: sent email to %s\n",
    id, recipient.Emailaddress)
	}
}

var _ = log.Println