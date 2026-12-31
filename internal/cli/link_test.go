package cli

import (
	"net/http"
	"strings"
	"testing"
)

func TestParseLink(t *testing.T) {
	const id = "k3VbT9xQe7LmZ2Rd"
	for link, host := range map[string]string{
		"https://cyall.dev/" + id:             DefaultHost,
		"http://cyall.dev/" + id:              DefaultHost,
		"HTTPS://CYALL.dev:443/" + id + "/":   DefaultHost,
		"https://contextyall.dev/" + id:       DefaultHost,
		"https://ctx.example.com/" + id:       "https://ctx.example.com",
		"https://example.com:8443/ctx/" + id:  "https://example.com:8443/ctx",
		"http://localhost:3000/" + id:         "http://localhost:3000",
		"http://[::1]:3000/" + id:             "http://[::1]:3000",
		"https://cyall.dev.example.com/" + id: "https://cyall.dev.example.com",
	} {
		l, err := parseLink(link)
		if err != nil {
			t.Errorf("%s: %v", link, err)
			continue
		}
		if l.id != id || l.checkHost(host) != nil {
			t.Errorf("%s: %+v, want host %s", link, l, host)
		}
	}
	for _, link := range []string{
		"https://cyall.dev", "https://cyall.dev/", "https://cyall.dev/roadmap", "https:///" + id,
		"https://cyall.dev/" + id + "?x=1", "https://cyall.dev/" + id + "#x",
		"https://me@cyall.dev/" + id, "https://cyall.dev/" + id + ".", "https://%zz/" + id,
	} {
		if l, err := parseLink(link); err == nil {
			t.Errorf("%s: accepted as %+v", link, l)
		}
	}
}

func TestGetLink(t *testing.T) {
	h := newHarness(t)
	h.login(rwKey)
	id, _ := metaOf(t, h.run("put", "security/zap", "--value", "found", "--json").out)["id"].(string)
	for _, extra := range [][]string{nil, {"--meta"}, {"--json"}} {
		byKey := h.run(append([]string{"get", "security/zap"}, extra...)...)
		byLink := h.run(append([]string{"get", h.srv.URL + "/" + id}, extra...)...)
		if byLink != byKey || byLink.code != 0 || byLink.out == "" {
			t.Fatalf("%v: by link %+v, by key %+v", extra, byLink, byKey)
		}
	}
	for _, c := range []struct {
		args []string
		code int
		msg  string
	}{
		{[]string{"get", h.srv.URL + "/AAAAAAAAAAAAAAAA"}, ExitNotFound, "no entry with ID AAAAAAAAAAAAAAAA"},
		{[]string{"get", h.srv.URL + "/security/zap"}, ExitUsage, "isn't a link to an entry"},
		{[]string{"get", h.srv.URL + "/" + id, "--id", id}, ExitUsage, "not both"},
		// cyall.dev means contextyall.dev, which isn't the server in use.
		{[]string{"get", "https://cyall.dev/" + id}, ExitUsage, "the link is for https://contextyall.dev, but you're using " + h.srv.URL},
	} {
		if r := h.run(c.args...); r.code != c.code || r.out != "" || !strings.Contains(r.errOut, c.msg) {
			t.Errorf("%v: %+v", c.args, r)
		}
	}

	// A link for another server sends nothing, there or here.
	count := &countingTransport{}
	h.http = &http.Client{Transport: count}
	r := h.run("get", "https://example.com/"+id)
	if r.code != ExitUsage || count.n != 0 {
		t.Errorf("a link for another server: %+v after %d requests", r, count.n)
	}
	// Nor does the message send the reader there with a key.
	if strings.Contains(r.errOut, "login") {
		t.Errorf("a link for another server suggests logging in: %s", r.errOut)
	}
	// CYALL_KEY goes to whichever server --profile picks, and the others override
	// the profile's own server and project, so they all have to go first.
	if !strings.Contains(r.errOut, "without --host and with CYALL_KEY, CYALL_HOST and CYALL_PROJECT unset") {
		t.Errorf("a link for another server doesn't say what overrides --profile: %s", r.errOut)
	}
	if r := h.run("get", h.srv.URL+"/"+id); r.code != 0 || count.n != 1 {
		t.Errorf("get link: %+v after %d requests", r, count.n)
	}
}

// A link for another server is bad input whether or not a key is set.
func TestGetLinkWithoutKey(t *testing.T) {
	h := newHarness(t)
	const link = "https://example.com/AAAAAAAAAAAAAAAA"
	if r := h.run("get", link, "--host", h.srv.URL, "--project", "my-app"); r.code != ExitUsage || !strings.Contains(r.errOut, "the link is for https://example.com") {
		t.Errorf("no key: %+v", r)
	}
	if r := h.run("get", link); r.code != ExitAuth || !strings.Contains(r.errOut, "not logged in") {
		t.Errorf("not logged in: %+v", r)
	}
}

// Neither a key pasted into a link nor a password in the server's address is shown.
func TestGetLinkHidesSecrets(t *testing.T) {
	h := newHarness(t)
	r := h.run("get", "https://"+rwKey+"/AAAAAAAAAAAAAAAA", "--host", h.srv.URL)
	if r.code != ExitUsage || strings.Contains(strings.ToLower(r.errOut), strings.ToLower(rwKey)) {
		t.Errorf("key as host: %+v", r)
	}
	// Nor is a password or part of a key anywhere in the link.
	for _, link := range []string{
		"https://me:hunter2@example.com/AAAAAAAAAAAAAAAA",
		"https://me:hunter2@%zz/AAAAAAAAAAAAAAAA",
		"https://" + rwKey[:40] + "/AAAAAAAAAAAAAAAA",
		"https://example.com/" + rwKey[:40] + "/AAAAAAAAAAAAAAAA",
	} {
		r := h.run("get", link, "--host", h.srv.URL, "--json")
		if all := r.out + r.errOut; r.code != ExitUsage || strings.Contains(all, "hunter2") || strings.Contains(all, rwKey[:40]) {
			t.Errorf("%s: %+v", link, r)
		}
	}
	r = h.run("get", "https://example.com/AAAAAAAAAAAAAAAA", "--host", "https://me:hunter2@ctx.example.com")
	if r.code != ExitUsage || strings.Contains(r.errOut, "hunter2") {
		t.Errorf("password in host: %+v", r)
	}
}

type countingTransport struct{ n int }

func (c *countingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.n++
	return http.DefaultTransport.RoundTrip(r)
}
