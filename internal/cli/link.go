package cli

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/DrewAPicture/cyall-cli/internal/config"
)

// shortHost is the short address for links to entries on DefaultHost.
const shortHost = "https://cyall.dev"

// entryLink is a link to an entry: a server's address and an entry's public
// ID. It only says which entry to read. Links come from code and comments
// anyone may have written, so one can't change which server a command uses.
type entryLink struct {
	host string
	id   string
}

// isLink reports whether an argument is meant as a link. No entry key looks
// like one: the double slash would be an empty segment.
func isLink(s string) bool {
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "http://")
}

func parseLink(s string) (*entryLink, error) {
	// The message doesn't repeat the link, which may hold a password or a key.
	bad := usageErr(fmt.Sprintf("that isn't a link to an entry: those look like %s/k3VbT9xQe7LmZ2Rd", shortHost))
	u, err := url.Parse(s)
	if err != nil || u.User != nil || config.HasKeyText(s) || u.RawQuery != "" || u.Fragment != "" {
		return nil, bad
	}
	path := strings.TrimSuffix(u.EscapedPath(), "/")
	i := strings.LastIndex(path, "/")
	if u.Hostname() == "" || i < 0 || !entryID.MatchString(path[i+1:]) {
		return nil, bad
	}
	l := &entryLink{host: canonicalHost(u.Scheme + "://" + u.Host + path[:i]), id: path[i+1:]}
	if l.host == canonicalHost(shortHost) {
		l.host = canonicalHost(DefaultHost)
	}
	return l, nil
}

// checkHost refuses a link to another server than the one in use. Looking its
// ID up here would only say "not found", which hides the real problem.
// The message mustn't suggest logging in there: anyone may have written the
// link, and following that advice would hand its server an API key. Nor may
// --profile carry CYALL_KEY there: it's used ahead of a profile's own key.
// --host, CYALL_HOST and CYALL_PROJECT override the profile too, so with one
// left in place the same error, or a read of the wrong project, comes back.
func (l *entryLink) checkHost(host string) error {
	if canonicalHost(host) == l.host {
		return nil
	}
	return usageErr(fmt.Sprintf("the link is for %s, but you're using %s: nothing was sent. If you already have a profile for that server, pick it with --profile, without --host and with CYALL_KEY, CYALL_HOST and CYALL_PROJECT unset; don't give a key to a server only because a link names it", l.host, canonicalHost(host)))
}

// canonicalHost puts a server address in one form for comparing: lower-case
// scheme and host, no default port, no trailing slash, and http read as https
// except for this machine, since cyall uses plain http nowhere else.
func canonicalHost(h string) string {
	u, err := url.Parse(h)
	if err != nil {
		return h
	}
	scheme, host, port := strings.ToLower(u.Scheme), strings.ToLower(u.Hostname()), u.Port()
	if (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
		port = ""
	}
	if scheme == "http" && !config.IsLoopback(host) {
		scheme = "https"
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port != "" {
		host += ":" + port
	}
	return scheme + "://" + host + strings.TrimRight(u.EscapedPath(), "/")
}
