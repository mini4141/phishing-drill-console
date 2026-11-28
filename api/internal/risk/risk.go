// Package risk computes an employee risk score from recent phishing-drill behaviour.
package risk

// Stats are counts of recent behaviours for one employee.
type Stats struct {
	Clicks, Submits, Reports, Lessons int
}

// Score is a 0–100 weighted score: clicks and submits raise it, reports and completed lessons lower it.
func Score(s Stats) int {
	raw := 20*s.Clicks + 35*s.Submits - 15*s.Reports - 10*s.Lessons
	if raw < 0 {
		return 0
	}
	if raw > 100 {
		return 100
	}
	return raw
}

// Level buckets a score into low, medium or high.
func Level(score int) string {
	switch {
	case score >= 60:
		return "high"
	case score >= 30:
		return "medium"
	}
	return "low"
}
