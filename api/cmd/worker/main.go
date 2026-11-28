// Command worker is the delivery worker: an SQS poller locally, an SQS-triggered Lambda in AWS.
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"phishdrill/internal/app"
	"phishdrill/internal/jobs"
)

func main() {
	app.InitLogging("worker")
	ctx := context.Background()
	a, err := app.New(ctx)
	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
	handle := func(ctx context.Context, body string) error {
		var j jobs.Job
		if err := json.Unmarshal([]byte(body), &j); err != nil {
			slog.Error("bad job, dropping", "err", err)
			return nil
		}
		slog.Info("job", "kind", j.Kind, "campaign", j.CampaignID, "recipient", j.EmployeeID)
		err := a.Svc.Handle(ctx, j)
		if err != nil {
			slog.Error("job failed", "kind", j.Kind, "err", err)
		}
		return err
	}
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		lambda.Start(func(ctx context.Context, ev events.SQSEvent) (events.SQSEventResponse, error) {
			var res events.SQSEventResponse
			for _, r := range ev.Records {
				if err := handle(ctx, r.Body); err != nil {
					res.BatchItemFailures = append(res.BatchItemFailures, events.SQSBatchItemFailure{ItemIdentifier: r.MessageId})
				}
			}
			return res, nil
		})
		return
	}
	q, err := jobs.NewSQSQueue(ctx, os.Getenv("SQS_QUEUE_URL"))
	if err != nil {
		slog.Error("queue", "err", err)
		os.Exit(1)
	}
	slog.Info("worker polling", "queue", q.URL)
	for {
		msgs, err := q.Receive(ctx)
		if err != nil {
			slog.Error("receive failed", "err", err)
			continue
		}
		for _, m := range msgs {
			if handle(ctx, m.Body) == nil {
				_ = q.Delete(ctx, m)
			}
		}
	}
}
