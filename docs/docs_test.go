package main

import (
	"encoding/json"
	"io/fs"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ContextYall/cyall/internal/cli"
)

func build(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(".", out, "https://example.com/docs"); err != nil {
		t.Fatal(err)
	}
	return out
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Every command has a page, and its page shows every one of its flags.
func TestEveryCommandIsDocumented(t *testing.T) {
	out := build(t)
	for _, c := range cli.NewRootCmd(&cli.App{}).Commands() {
		if c.Name() == "help" {
			continue
		}
		md := read(t, filepath.Join(out, "cli", c.Name()+".md"))
		if !strings.HasPrefix(md, "# cyall "+c.Name()+"\n") {
			t.Errorf("%s.md isn't the page for cyall %s", c.Name(), c.Name())
		}
		for _, sub := range c.Commands() {
			if sub.Name() != "help" && !strings.Contains(md, "\ncyall "+c.Name()+" "+sub.Name()) {
				t.Errorf("%s.md doesn't show the usage of %s", c.Name(), sub.CommandPath())
			}
		}
		if c.HasLocalFlags() && c.LocalNonPersistentFlags().HasAvailableFlags() && !strings.Contains(md, "| Flag |") {
			t.Errorf("%s.md has no flag table", c.Name())
		}
	}
}

// Each page has a Markdown twin with its directives filled in and the site's
// display hints left out.
func TestMarkdownTwins(t *testing.T) {
	out := build(t)
	n := 0
	err := filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(p) != ".html" || d.Name() == "404.html" {
			return err
		}
		n++
		twin := strings.TrimSuffix(p, ".html") + ".md"
		md := read(t, twin)
		for _, mark := range []string{"<!--", "```bash big", "```endpoint", "{#"} {
			if strings.Contains(md, mark) {
				t.Errorf("%s still has site markup: %s", twin, mark)
			}
		}
		if !strings.Contains(read(t, p), `href="`+filepath.Base(twin)+`"`) {
			t.Errorf("%s doesn't link to its Markdown", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n < 30 {
		t.Fatalf("only %d pages", n)
	}
	if md := read(t, filepath.Join(out, "cli", "login.md")); !strings.Contains(md, "`--key-stdin`") {
		t.Error("login.md is missing --key-stdin")
	}
}

func TestBrokenLinksFail(t *testing.T) {
	p, err := parsePage("a", "# A\n\nSee [b](b.md#nope).\n")
	if err != nil {
		t.Fatal(err)
	}
	b, err := parsePage("b", "# B\n\nHi.\n\n## Yes\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := fixLinks(p, map[string]*page{"a": p, "b": b}); err == nil {
		t.Fatal("a link to a missing section passed")
	}
}

// Every link on every page, menus and search results included, leads to a page
// and a section that exist, from whatever folder the page is in.
func TestLinksWork(t *testing.T) {
	out := build(t)
	h := pagesHandler(out)
	href := regexp.MustCompile(`(?:href|src)="([^":]+)"`)
	get := func(addr string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", addr, nil))
		return w
	}
	check := func(from, link string) {
		base, _ := url.Parse("http://docs.test" + from)
		to, err := base.Parse(link)
		if err != nil {
			t.Fatalf("%s: %v", from, err)
		}
		w := get(to.Path)
		if w.Code != 200 {
			t.Errorf("%s links to %s: %d", from, link, w.Code)
		}
		if to.Fragment != "" && !strings.Contains(w.Body.String(), `id="`+to.Fragment+`"`) {
			t.Errorf("%s links to %s, a section that doesn't exist", from, link)
		}
	}
	var index []searchEntry
	if err := json.Unmarshal([]byte(read(t, filepath.Join(out, "search.json"))), &index); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, e := range index {
		check("/", e.Href)
		addr, _, _ := strings.Cut("/"+e.Href, "#")
		if seen[addr] {
			continue
		}
		seen[addr] = true
		for _, m := range href.FindAllStringSubmatch(get(addr).Body.String(), -1) {
			check(addr, m[1])
		}
	}
	if len(seen) < 30 {
		t.Errorf("only %d pages in the search index", len(seen))
	}
}

// The app redirects /usage/<page> to /api/<page>, and people have links to
// these sections. Renaming one breaks them.
func TestAPIAddressesStay(t *testing.T) {
	out := build(t)
	for name, ids := range map[string][]string{
		"index":             {"first-request", "how-it-works", "endpoints", "conventions"},
		"authentication":    {"sending-your-key", "kinds-and-permissions", "checking-a-key", "issuing-a-key", "revoking-a-key", "auth-errors"},
		"entries/data":      {"text-and-json", "size-limit", "naming-keys", "suggested-layout"},
		"entries/store":     {"create-or-replace", "the-response", "create-only"},
		"entries/read":      {"raw-body", "with-metadata", "by-id", "link", "check-for-changes"},
		"entries/list":      {"filter-by-prefix", "response", "pagination"},
		"entries/edit":      {"replace-the-body", "if-match", "handling-412", "array-upsert"},
		"entries/delete":    {"delete", "delete-if-unchanged", "clear-a-group"},
		"reference/errors":  {"error-codes", "health-check"},
		"reference/headers": {"request-headers", "response-headers"},
		"reference/limits":  nil,
	} {
		html := read(t, filepath.Join(out, "api", filepath.FromSlash(name)+".html"))
		for _, id := range ids {
			if !strings.Contains(html, `id="`+id+`"`) {
				t.Errorf("api/%s has no section %s", name, id)
			}
		}
	}
}

// The switch marks the section you're in, and each section has its own menu.
func TestSwitch(t *testing.T) {
	out := build(t)
	for file, want := range map[string]string{"cli/put.html": "cli", "api/entries/edit.html": "api", "index.html": "", "404.html": ""} {
		html := read(t, filepath.Join(out, filepath.FromSlash(file)))
		for _, dir := range []string{"cli", "api"} {
			on := regexp.MustCompile(`/` + dir + `/" aria-current="true"`).MatchString(html)
			if on != (dir == want) {
				t.Errorf("%s: %s current is %v", file, dir, on)
			}
		}
		if strings.Contains(html, `class="sidebar"`) != (want != "") {
			t.Errorf("%s: wrong side menu", file)
		}
	}
}

// A build replaces an earlier build, but never a folder of anything else.
func TestBuildKeepsOtherFolders(t *testing.T) {
	out := build(t)
	if _, err := Build(".", out, "/"); err != nil {
		t.Fatalf("building over an earlier build: %v", err)
	}
	dir := t.TempDir()
	mine := filepath.Join(dir, "mine.md")
	if err := os.WriteFile(mine, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(".", dir, "/"); err == nil {
		t.Error("built over a folder that isn't a build")
	}
	if read(t, mine) != "keep" {
		t.Error("the file in it changed")
	}
}

// An empty -out, such as from an unset variable, must not write the site into
// the source folder and mark it as a build that's safe to delete.
func TestBuildRefusesEmptyOut(t *testing.T) {
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS(".")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(src)
	if _, err := Build(".", "", "/"); err == nil {
		t.Error("built into the source folder")
	}
	if _, err := os.Stat(buildMarker); err == nil {
		t.Error("the source folder is marked as a build")
	}
}

func TestServeLikePages(t *testing.T) {
	h := pagesHandler(build(t))
	for path, want := range map[string]int{"/": 200, "/cli": 301, "/cli/": 200, "/cli/install": 200, "/cli/install.md": 200, "/api/entries/read": 200, "/api/entries": 404, "/index.md": 200, "/nope": 404, "/../go.mod": 404} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		r.URL.Path = path
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", path, w.Code, want)
		}
	}
}

// The safe-update script must stop when a read fails: an empty ETag makes
// put unconditional in cyall 0.1.0.
func TestUpdateScriptStopsOnFailedRead(t *testing.T) {
	md := read(t, filepath.Join(build(t), "cli", "conflicts.md"))
	_, script, _ := strings.Cut(md, "## Update from a script")
	_, script, _ = strings.Cut(script, "```bash\n")
	script, _, _ = strings.Cut(script, "```")
	sh, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("no jq")
	}
	dir := t.TempDir()
	// A cyall whose reads fail, and which records any put.
	fake := "#!/bin/sh\n[ \"$1\" = put ] && touch put-ran && exit 0\nexit 6\n"
	if err := os.WriteFile(filepath.Join(dir, "cyall"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(sh, "-c", script)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := cmd.Run(); err == nil {
		t.Error("the script succeeded though its reads failed")
	}
	if _, err := os.Stat(filepath.Join(dir, "put-ran")); err == nil {
		t.Error("the script wrote the entry though its reads failed")
	}
}
