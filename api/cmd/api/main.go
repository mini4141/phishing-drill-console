// Command api serves the REST API and tracking endpoints (net/http locally, Lambda behind API Gateway in AWS).
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"phishdrill/internal/app"
	"phishdrill/internal/httpapi"
)

func main() {
	app.InitLogging("api")
	ctx := context.Background()
	a, err := app.New(ctx)
	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
	srv := &httpapi.Server{
		Cfg: httpapi.Config{
			AdminEmail:    app.Getenv("ADMIN_EMAIL", "admin@corp.test"),
			AdminPassword: app.Getenv("ADMIN_PASSWORD", "drill-demo"),
			JWTSecret:     []byte(app.Getenv("JWT_SECRET", "dev-jwt-secret-change-me")),
			TokenSecret:   []byte(app.Getenv("TOKEN_SECRET", "dev-token-secret-change-me")),
		},
		Store: a.Store, Svc: a.Svc, Mailbox: a.Mailbox,
	}
	h := srv.Router()
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		lambda.Start(httpadapter.NewV2(h).ProxyWithContext)
		return
	}
	addr := app.Getenv("API_ADDR", ":8080")
	slog.Info("api listening", "addr", addr)
	if err := http.ListenAndServe(addr, h); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
