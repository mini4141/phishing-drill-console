// Command seed loads demo data: employees from CSV, fictional-brand templates and three past campaigns.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"time"

	"phishdrill/internal/app"
	"phishdrill/internal/directory"
	"phishdrill/internal/store"
)

const trailer = `<p style="color:#666;font-size:12px">This is a simulated message from a fictional brand, sent as part of an internal security drill.</p>`

var tpls = []store.Template{
	{
		ID: "t-parcelly-delivery", Name: "Package delivery notice", Brand: "Parcelly", Category: "Delivery", Difficulty: 2, Language: "en",
		Subject: "Your parcel could not be delivered, {{first_name}}",
		BodyHTML: `<p>Hi {{first_name}},</p><p>We tried to deliver your parcel but nobody was home. Please confirm your address within 24 hours or it will be returned.</p>` +
			`<p><a href="{{tracking_link}}">Reschedule delivery</a></p><p>Parcelly Customer Care</p>` + trailer,
		RedFlags: []store.RedFlag{
			{Text: "Artificial urgency: 24 hours or the parcel is returned", Hint: "Real carriers rarely set a one-day deadline."},
			{Text: "You were not expecting a parcel", Hint: "Check your orders in the shop's own app instead of the email link."},
			{Text: "Generic greeting and sender domain does not match a known carrier", Hint: "Hover over the sender and link before clicking."},
		},
	},
	{
		ID: "t-nimbusdocs-share", Name: "Shared document", Brand: "NimbusDocs", Category: "Collaboration", Difficulty: 1, Language: "en",
		Subject:  "{{first_name}}, a document was shared with you",
		BodyHTML: `<p>{{first_name}}, a colleague shared "Q4 salary review.xlsx" with you.</p><p><a href="{{tracking_link}}">Open document</a></p>` + trailer,
		RedFlags: []store.RedFlag{
			{Text: "Tempting file name (salary review)", Hint: "Curiosity is a classic lure."},
			{Text: "No sender name in the message", Hint: "Ask the colleague through another channel."},
		},
	},
	{
		ID: "t-payrollr-update", Name: "Payroll details update", Brand: "Payrollr", Category: "HR", Difficulty: 3, Language: "en",
		Subject: "Action needed: confirm your payroll details",
		BodyHTML: `<p>Dear {{first_name}},</p><p>Before the next pay run, please confirm your bank details on the secure portal.</p>` +
			`<form method="post" action="{{submit_link}}"><button type="submit">Confirm details</button></form>` + trailer,
		RedFlags: []store.RedFlag{
			{Text: "Asks you to confirm financial details", Hint: "HR never asks for bank details by email."},
			{Text: "Pay-run deadline pressure", Hint: "Pressure is used to skip checking."},
		},
	},
	{
		ID: "t-zorbit-helpdesk", Name: "Password expiry", Brand: "Zorbit IT Helpdesk", Category: "IT", Difficulty: 1, Language: "ja",
		Subject:  "{{first_name}}さん、パスワードの有効期限が切れます",
		BodyHTML: `<p>{{first_name}}さん</p><p>パスワードの有効期限が本日までです。<a href="{{tracking_link}}">こちらから更新</a>してください。</p>` + trailer,
		RedFlags: []store.RedFlag{
			{Text: "本日中という緊急性", Hint: "IT部門は通常、事前に複数回告知します。"},
			{Text: "メール内のリンクからパスワード更新を求める", Hint: "社内ポータルを直接開いてください。"},
		},
	},
}

type hist struct {
	name, id string
	daysAgo  int
	tpl      string
}

func main() {
	csvPath := flag.String("csv", "../local/seed/employees.csv", "employee CSV")
	flag.Parse()
	app.InitLogging("seed")
	ctx := context.Background()
	st, err := store.New(ctx, app.Getenv("DDB_TABLE", "drill"))
	if err != nil {
		slog.Error("store", "err", err)
		os.Exit(1)
	}
	raw, err := os.ReadFile(*csvPath)
	if err != nil {
		slog.Error("csv", "err", err)
		os.Exit(1)
	}
	rows, err := directory.Parse(string(raw))
	must(err)
	var emps []store.Employee
	for _, r := range rows {
		if r.Error == "" {
			must(st.PutEmployee(ctx, r.Employee))
			emps = append(emps, r.Employee)
		}
	}
	for _, t := range tpls {
		must(st.PutTemplate(ctx, t))
	}
	if existing, _ := st.ListCampaigns(ctx); len(existing) > 0 {
		slog.Info("seed done (history already present)", "employees", len(emps), "templates", len(tpls))
		return
	}
	// Past campaigns with department-dependent behaviour so dashboards have something to say.
	clickProb := map[string]float64{"Finance": 0.5, "Sales": 0.3, "HR": 0.2, "Operations": 0.2, "Engineering": 0.1}
	rng := rand.New(rand.NewSource(42))
	for _, h := range []hist{
		{"Q3 Parcel notice", "c-q3-parcel", 60, "t-parcelly-delivery"},
		{"Q3 Document share", "c-q3-docs", 30, "t-nimbusdocs-share"},
		{"Q4 Payroll update", "c-q4-payroll", 10, "t-payrollr-update"},
	} {
		start := time.Now().UTC().AddDate(0, 0, -h.daysAgo).Truncate(time.Hour)
		c := store.Campaign{ID: h.id, Name: h.name, TemplateID: h.tpl, Departments: []string{"Finance", "Sales", "Engineering", "HR", "Operations"},
			LessonID: "default", Status: store.StatusCompleted, Total: len(emps), Sent: len(emps), CreatedAt: start.Format("2006-01-02T15:04:05.000Z")}
		must(st.PutCampaign(ctx, c))
		for _, e := range emps {
			ev := func(kind string, offset time.Duration) {
				must(st.PutEvent(ctx, store.Event{CampaignID: c.ID, EmployeeID: e.ID, Kind: kind, TS: start.Add(offset).Format("2006-01-02T15:04:05.000Z")}))
			}
			must(st.PutRecipient(ctx, store.Recipient{CampaignID: c.ID, EmployeeID: e.ID, Status: "sent", SentAt: c.CreatedAt}))
			ev(store.KindSent, 0)
			opened := rng.Float64() < 0.7
			clicked := rng.Float64() < clickProb[e.Department]
			if opened || clicked {
				ev(store.KindOpened, time.Duration(10+rng.Intn(600))*time.Second)
			}
			if clicked {
				ev(store.KindClicked, time.Duration(30+rng.Intn(3000))*time.Second)
				if rng.Float64() < 0.3 {
					ev(store.KindSubmitted, time.Duration(3100+rng.Intn(300))*time.Second)
				}
				if rng.Float64() < 0.6 {
					ev(store.KindLessonCompleted, time.Duration(3500+rng.Intn(300))*time.Second)
				}
			} else if rng.Float64() < 0.25 {
				ev(store.KindReported, time.Duration(60+rng.Intn(1800))*time.Second)
			}
		}
	}
	slog.Info("seed done", "employees", len(emps), "templates", len(tpls), "campaigns", 3)
	fmt.Println("seeded")
}

func must(err error) {
	if err != nil {
		slog.Error("seed failed", "err", err)
		os.Exit(1)
	}
}
