// Package store holds the domain model and the DynamoDB single-table access layer.
package store

// Event kinds recorded for a recipient.
const (
	KindSent            = "sent"
	KindOpened          = "opened"
	KindClicked         = "clicked"
	KindSubmitted       = "submitted"
	KindReported        = "reported"
	KindLessonCompleted = "lesson_completed"
)

// Campaign statuses.
const (
	StatusDraft     = "draft"
	StatusScheduled = "scheduled"
	StatusSending   = "sending"
	StatusRunning   = "running"
	StatusCompleted = "completed"
)

type Employee struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Department string `json:"department"`
	Manager    string `json:"manager"`
}

// RedFlag is a teachable cue shown in the lesson for the email the employee received.
type RedFlag struct {
	Text string `json:"text"`
	Hint string `json:"hint"`
}

type Template struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Brand      string    `json:"brand"`
	Category   string    `json:"category"`
	Difficulty int       `json:"difficulty"`
	Language   string    `json:"language"`
	Subject    string    `json:"subject"`
	BodyHTML   string    `json:"body_html"`
	RedFlags   []RedFlag `json:"red_flags"`
}

type Campaign struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	TemplateID  string   `json:"template_id"`
	Departments []string `json:"departments"`
	ScheduledAt string   `json:"scheduled_at,omitempty"`
	LessonID    string   `json:"lesson_id"`
	Status      string   `json:"status"`
	BaseURL     string   `json:"base_url,omitempty"`
	Total       int      `json:"total"`
	Sent        int      `json:"sent"`
	CreatedAt   string   `json:"created_at"`
}

type Recipient struct {
	CampaignID string `json:"campaign_id"`
	EmployeeID string `json:"employee_id"`
	Status     string `json:"status"` // queued | sent
	SentAt     string `json:"sent_at,omitempty"`
}

type Event struct {
	CampaignID string `json:"campaign_id"`
	EmployeeID string `json:"employee_id"`
	Kind       string `json:"kind"`
	TS         string `json:"ts"`
}

type Lesson struct {
	EmployeeID  string `json:"employee_id"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Source      string `json:"source"` // assigned | drill
	Status      string `json:"status"` // assigned | completed
	AssignedAt  string `json:"assigned_at"`
	CompletedAt string `json:"completed_at,omitempty"`
}
