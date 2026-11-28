// Package jobs defines delivery jobs and the queue and scheduler that carry them.
package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/scheduler"
	schedtypes "github.com/aws/aws-sdk-go-v2/service/scheduler/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// Job kinds.
const (
	KindLaunch  = "launch"  // expand a campaign into one deliver job per recipient
	KindDeliver = "deliver" // render and deliver one email
)

type Job struct {
	Kind       string `json:"kind"`
	CampaignID string `json:"campaign_id"`
	EmployeeID string `json:"employee_id,omitempty"`
}

// Queue sends jobs to the delivery worker.
type Queue interface {
	Send(ctx context.Context, j Job) error
}

// Scheduler runs a launch job at a future time.
type Scheduler interface {
	Schedule(ctx context.Context, campaignID string, at time.Time) error
}

// SQSQueue is a Queue backed by SQS (ElasticMQ locally).
type SQSQueue struct {
	client *sqs.Client
	URL    string
}

func NewSQSQueue(ctx context.Context, url string) (*SQSQueue, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	return &SQSQueue{client: sqs.NewFromConfig(cfg), URL: url}, nil
}

func (q *SQSQueue) Send(ctx context.Context, j Job) error {
	b, _ := json.Marshal(j)
	_, err := q.client.SendMessage(ctx, &sqs.SendMessageInput{QueueUrl: &q.URL, MessageBody: aws.String(string(b))})
	return err
}

// Receive long-polls up to 10 messages (local worker loop).
func (q *SQSQueue) Receive(ctx context.Context) ([]Message, error) {
	out, err := q.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl: &q.URL, MaxNumberOfMessages: 10, WaitTimeSeconds: 5, VisibilityTimeout: 30,
	})
	if err != nil {
		return nil, err
	}
	var res []Message
	for _, m := range out.Messages {
		res = append(res, Message{Body: aws.ToString(m.Body), handle: aws.ToString(m.ReceiptHandle)})
	}
	return res, nil
}

func (q *SQSQueue) Delete(ctx context.Context, m Message) error {
	_, err := q.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: &q.URL, ReceiptHandle: &m.handle})
	return err
}

type Message struct {
	Body   string
	handle string
}

// LocalScheduler fires the launch job from an in-process timer.
type LocalScheduler struct{ Queue Queue }

func (l LocalScheduler) Schedule(_ context.Context, campaignID string, at time.Time) error {
	time.AfterFunc(time.Until(at), func() {
		if err := l.Queue.Send(context.Background(), Job{Kind: KindLaunch, CampaignID: campaignID}); err != nil {
			slog.Error("scheduled launch failed", "campaign", campaignID, "err", err)
			return
		}
		slog.Info("scheduled launch fired", "campaign", campaignID)
	})
	return nil
}

// EventBridgeScheduler creates a one-time EventBridge Scheduler schedule that drops the launch job on SQS.
type EventBridgeScheduler struct {
	client              *scheduler.Client
	Group, RoleARN, ARN string
}

func NewEventBridgeScheduler(ctx context.Context, group, roleARN, queueARN string) (*EventBridgeScheduler, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	return &EventBridgeScheduler{client: scheduler.NewFromConfig(cfg), Group: group, RoleARN: roleARN, ARN: queueARN}, nil
}

func (e *EventBridgeScheduler) Schedule(ctx context.Context, campaignID string, at time.Time) error {
	input, _ := json.Marshal(Job{Kind: KindLaunch, CampaignID: campaignID})
	_, err := e.client.CreateSchedule(ctx, &scheduler.CreateScheduleInput{
		Name:                       aws.String("launch-" + campaignID),
		GroupName:                  &e.Group,
		ScheduleExpression:         aws.String(fmt.Sprintf("at(%s)", at.UTC().Format("2006-01-02T15:04:05"))),
		ScheduleExpressionTimezone: aws.String("UTC"),
		FlexibleTimeWindow:         &schedtypes.FlexibleTimeWindow{Mode: schedtypes.FlexibleTimeWindowModeOff},
		ActionAfterCompletion:      schedtypes.ActionAfterCompletionDelete,
		Target:                     &schedtypes.Target{Arn: &e.ARN, RoleArn: &e.RoleARN, Input: aws.String(string(input))},
	})
	return err
}
