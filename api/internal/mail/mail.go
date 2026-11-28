// Package mail builds simulated phishing emails and delivers them to Mailpit (SMTP) or an S3 mailbox.
package mail

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	netmail "net/mail"
	"net/smtp"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Message struct {
	From, To, Subject, HTML string
	Headers                 map[string]string
}

// Raw renders the RFC 5322 message (UTF-8, 8bit HTML body).
func (m Message) Raw() []byte {
	var b bytes.Buffer
	w := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	w("From", m.From)
	w("To", m.To)
	w("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	w("MIME-Version", "1.0")
	w("Content-Type", "text/html; charset=utf-8")
	w("Content-Transfer-Encoding", "8bit")
	keys := make([]string, 0, len(m.Headers))
	for k := range m.Headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		w(k, m.Headers[k])
	}
	b.WriteString("\r\n")
	b.WriteString(m.HTML)
	return b.Bytes()
}

// Sender delivers a message. key is a stable object name (campaign/employee).
type Sender interface {
	Send(ctx context.Context, key string, m Message) error
}

// SMTPSender talks to Mailpit. It never leaves the local machine.
type SMTPSender struct{ Addr string }

func (s SMTPSender) Send(_ context.Context, _ string, m Message) error {
	from, err := netmail.ParseAddress(m.From)
	if err != nil {
		return err
	}
	return smtp.SendMail(s.Addr, nil, from.Address, []string{m.To}, m.Raw())
}

// S3Sender stores the rendered message as an .eml object in the simulated mailbox. Nothing is emailed.
type S3Sender struct {
	client *s3.Client
	Bucket string
}

func NewS3Sender(ctx context.Context, bucket string) (*S3Sender, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	return &S3Sender{client: s3.NewFromConfig(cfg), Bucket: bucket}, nil
}

func (s *S3Sender) Send(ctx context.Context, key string, m Message) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &s.Bucket, Key: aws.String("mailbox/" + key + ".eml"),
		Body: bytes.NewReader(m.Raw()), ContentType: aws.String("message/rfc822"),
	})
	return err
}

// Entry is a mailbox message as shown by the in-app viewer.
type Entry struct {
	Key        string `json:"key"`
	To         string `json:"to"`
	Subject    string `json:"subject"`
	Campaign   string `json:"campaign"`
	ReceivedAt string `json:"received_at,omitempty"`
	HTML       string `json:"html,omitempty"`
}

func parse(key string, raw []byte, withBody bool) (Entry, error) {
	msg, err := netmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return Entry{}, err
	}
	subj, _ := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	e := Entry{Key: key, To: msg.Header.Get("To"), Subject: subj, Campaign: msg.Header.Get("X-Drill-Campaign")}
	if withBody {
		body, _ := io.ReadAll(msg.Body)
		e.HTML = string(body)
	}
	return e, nil
}

// List returns the newest simulated mailbox messages (up to 200), optionally for one campaign.
func (s *S3Sender) List(ctx context.Context, campaign string) ([]Entry, error) {
	prefix := "mailbox/"
	if campaign != "" {
		prefix += campaign + "/"
	}
	out, err := s.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: &s.Bucket, Prefix: &prefix, MaxKeys: aws.Int32(200)})
	if err != nil {
		return nil, err
	}
	var res []Entry
	for _, o := range out.Contents {
		e, err := s.Get(ctx, aws.ToString(o.Key), false)
		if err != nil {
			continue
		}
		e.ReceivedAt = o.LastModified.UTC().Format("2006-01-02T15:04:05Z")
		res = append(res, e)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].ReceivedAt > res[j].ReceivedAt })
	return res, nil
}

func (s *S3Sender) Get(ctx context.Context, key string, withBody bool) (Entry, error) {
	if !strings.HasPrefix(key, "mailbox/") {
		return Entry{}, fmt.Errorf("invalid key")
	}
	o, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.Bucket, Key: &key})
	if err != nil {
		return Entry{}, err
	}
	defer o.Body.Close()
	raw, err := io.ReadAll(o.Body)
	if err != nil {
		return Entry{}, err
	}
	return parse(key, raw, withBody)
}
