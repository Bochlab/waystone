package catalog

import "testing"

func TestURL(t *testing.T) {
	for _, bad := range []string{"javascript:alert(1)", "data:text/html,x", "//example.org", "https:foo", "https://:80/a", "https://a:b@host", "https://{q}/a", "https://host{1}/", "http://a\\b", "https://a/\r\n", "https://a/{0}", "https://a/{x}", "https://a:65536"} {
		if validateURL(bad) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, good := range []string{"http://nas", "https://[::1]:8080/a?q={q}", "https://host/{1}/x#{q}", "https://例え.jp"} {
		if err := validateURL(good); err != nil {
			t.Errorf("rejected %q: %v", good, err)
		}
	}
	got, msg := expand("https://git/{1}/{2}?q={q}", "a/b c+d&x=★")
	if msg != "" || got != "https://git/a%2Fb/c%2Bd%26x%3D%E2%98%85?q=a%2Fb%20c%2Bd%26x%3D%E2%98%85" {
		t.Fatal(got, msg)
	}
	if got, msg = expand("https://git/{2}", "one"); got != "" || msg == "" {
		t.Fatal("missing parameter")
	}
	if got, msg = expand("https://git/{2}/{1}?q={q}", ""); got != "" || msg != "This shortcut needs at least 2 arguments." {
		t.Fatal(got, msg)
	}
	if got, msg = expand("https://git/{1}", ""); got != "" || msg != "Enter a search term or an argument." {
		t.Fatal(got, msg)
	}
}
