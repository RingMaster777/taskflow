package orgs

import "testing"

func TestSlugify(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Acme Corp", "acme-corp"},
		{"  Acme  Corp  ", "acme-corp"},
		{"--Hi--There--", "hi-there"},
		{"Acme!!!  ???Corp", "acme-corp"},
		{"Ünicøde Lød", "ünicøde-lød"}, // letters are kept, only separators collapse
		{"123 Numbers 456", "123-numbers-456"},
		{"!!!", ""}, // no alphanumerics -> empty, rejected by callers
		{"", ""},    // empty stays empty
		{"a", "a"},  // single char
		{"a  -  b", "a-b"},
	}
	for _, c := range cases {
		if got := slugify(c.in); got != c.want {
			t.Errorf("slugify(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
