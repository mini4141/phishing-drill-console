// Package templates renders simulation templates by merging {{tags}}.
package templates

import (
	"html"
	"regexp"
)

var tag = regexp.MustCompile(`\{\{\s*([a-z_]+)\s*\}\}`)

// Merge replaces {{name}} tags with HTML-escaped values. Unknown tags become empty.
func Merge(body string, vars map[string]string) string {
	return tag.ReplaceAllStringFunc(body, func(m string) string {
		name := tag.FindStringSubmatch(m)[1]
		return html.EscapeString(vars[name])
	})
}
