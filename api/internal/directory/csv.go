// Package directory parses employee CSV imports.
package directory

import (
	"encoding/csv"
	"fmt"
	"strings"

	"phishdrill/internal/store"
)

// Row is one parsed CSV line with an optional validation error.
type Row struct {
	Line     int            `json:"line"`
	Employee store.Employee `json:"employee"`
	Error    string         `json:"error,omitempty"`
}

// Parse reads "name,email,department,manager" CSV text. Rows with problems carry an Error.
func Parse(text string) ([]Row, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	recs, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 {
		return nil, fmt.Errorf("empty file")
	}
	var rows []Row
	for i, rec := range recs[1:] { // first record is the header
		line := i + 2
		get := func(n int) string {
			if n < len(rec) {
				return strings.TrimSpace(rec[n])
			}
			return ""
		}
		e := store.Employee{Name: get(0), Email: strings.ToLower(get(1)), Department: get(2), Manager: get(3)}
		row := Row{Line: line, Employee: e}
		switch {
		case e.Name == "" || e.Department == "":
			row.Error = "name_and_department_required"
		case !strings.HasSuffix(e.Email, "@corp.test") || len(e.Email) <= len("@corp.test"):
			row.Error = "email_must_be_corp_test"
		}
		if row.Error == "" {
			row.Employee.ID = "e-" + store.Slug(strings.TrimSuffix(e.Email, "@corp.test"))
		}
		rows = append(rows, row)
	}
	return rows, nil
}
