package templates

import "testing"

func TestMerge(t *testing.T) {
	got := Merge(`Hi {{first_name}}, <a href="{{ tracking_link }}">open</a> {{unknown}}`, map[string]string{
		"first_name":    "<Aiko>",
		"tracking_link": "https://x.test/t/c/abc",
	})
	want := `Hi &lt;Aiko&gt;, <a href="https://x.test/t/c/abc">open</a> `
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
