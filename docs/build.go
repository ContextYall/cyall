package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// group is a heading in a section's menu with its pages, by file name without
// .md, relative to the section's folder.
type group struct {
	Title string
	Slugs []string
}

// section is one of the sets of docs the switch in the header picks between.
// Its pages live in content/<Dir>/ and under /<Dir>/ on the site.
type section struct {
	Name string // on the switch and in search results
	Dir  string
	Site string // the browser title of its first page, and...
	Tail string // ...what follows the page's own title on the others
	Menu []group
}

// sections is the order of the site. A page that isn't here, or a name here
// with no page, fails the build. The home page, content/index.md, is the only
// one outside a section.
var sections = []*section{
	{Name: "CLI", Dir: "cli", Site: "cyall: the ContextY'all command line", Tail: "cyall CLI", Menu: []group{
		{"Getting started", []string{"index", "install", "api-key"}},
		{"Guides", []string{"profiles", "links", "conflicts", "scripts"}},
		{"Entry commands", []string{"get", "put", "upsert", "edit", "ls", "rm"}},
		{"Setup commands", []string{"init", "login", "logout", "profile", "status", "waitlist", "completion", "version"}},
		{"Reference", []string{"configuration", "exit-codes", "troubleshooting"}},
	}},
	{Name: "API", Dir: "api", Site: "ContextY'all API reference", Tail: "ContextY'all API", Menu: []group{
		{"Getting started", []string{"index", "authentication"}},
		{"Entries", []string{"entries/data", "entries/store", "entries/read", "entries/list", "entries/edit", "entries/delete"}},
		{"Reference", []string{"reference/errors", "reference/headers", "reference/limits"}},
	}},
}

// navTitles are shorter names for the menu, where a page's own title is long.
var navTitles = map[string]string{
	"index":         "Home",
	"cli/index":     "Overview",
	"cli/install":   "Install",
	"cli/links":     "Link from code",
	"cli/conflicts": "Avoid overwrites",
	"api/index":     "Overview",
}

type heading struct{ ID, Title string }

type page struct {
	Slug     string // the file's path in content/, without .md
	Section  *section
	Title    string
	Nav      string
	Lead     string // plain text, for the description
	Markdown string
	Body     template.HTML
	Headings []heading
	ids      map[string]bool
}

// Addr is the page's address, relative to the site's root. A folder's
// index.md is the folder itself.
func (p *page) Addr() string {
	if p.Slug == "index" {
		return ""
	}
	if dir, ok := strings.CutSuffix(p.Slug, "/index"); ok {
		return dir + "/"
	}
	return p.Slug
}

// Root is the way from the page to the site's root, so that the site works
// under any base path.
func (p *page) Root() string {
	if up := strings.Repeat("../", strings.Count(p.Slug, "/")); up != "" {
		return up
	}
	return "./"
}

// File is the last part of the page's file name, without an extension.
func (p *page) File() string { return path.Base(p.Slug) }

// IsFront says whether the page opens the site or a section.
func (p *page) IsFront() bool { return p.File() == "index" }

type navGroup struct {
	Title string
	Pages []*page
}

type view struct {
	*page
	Nav        []navGroup
	Sections   []*section
	Prev, Next *page
	Root       string // the page's own, or the absolute base for 404.html
	Canonical  string
	Assets     string // cache-busting version
	NotFound   bool
}

// Build writes the site from src to out and returns the number of pages.
func Build(src, out, base string) (int, error) {
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	pages := map[string]*page{}
	content := filepath.Join(src, "content")
	err := filepath.WalkDir(content, func(f string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(f) != ".md" {
			return err
		}
		rel, err := filepath.Rel(content, f)
		if err != nil {
			return err
		}
		slug := strings.TrimSuffix(filepath.ToSlash(rel), ".md")
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if pages[slug], err = parsePage(slug, string(b)); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	home := pages["index"]
	if home == nil {
		return 0, errors.New("there's no home page, content/index.md")
	}
	home.Body = cards(home.Body)
	navs := map[*section][]navGroup{}
	ordered := []*page{home}
	for _, sec := range sections {
		for _, g := range sec.Menu {
			ng := navGroup{Title: g.Title}
			for _, name := range g.Slugs {
				slug := sec.Dir + "/" + name
				p := pages[slug]
				if p == nil {
					return 0, fmt.Errorf("the menu names %s, but content/%s.md doesn't exist", slug, slug)
				}
				p.Section = sec
				ng.Pages = append(ng.Pages, p)
				ordered = append(ordered, p)
			}
			navs[sec] = append(navs[sec], ng)
		}
	}
	if len(ordered) != len(pages) {
		return 0, fmt.Errorf("%d pages in content/, but %d in the menus (build.go)", len(pages), len(ordered))
	}
	for _, p := range ordered {
		if err := fixLinks(p, pages); err != nil {
			return 0, fmt.Errorf("content/%s.md: %w", p.Slug, err)
		}
	}

	tmpl, err := template.ParseFiles(filepath.Join(src, "layout.html"))
	if err != nil {
		return 0, err
	}
	// An empty -out means the current folder; without this, clearOut would see
	// a folder that doesn't exist and let the build write into it.
	out = filepath.Clean(out)
	if err := clearOut(out); err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Join(out, "assets"), 0o755); err != nil {
		return 0, err
	}
	if err := os.WriteFile(filepath.Join(out, buildMarker), nil, 0o644); err != nil {
		return 0, err
	}
	version, err := copyAssets(filepath.Join(src, "assets"), filepath.Join(out, "assets"))
	if err != nil {
		return 0, err
	}
	write := func(name string, v view) error {
		v.Nav, v.Sections, v.Assets = navs[v.Section], sections, version
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, v); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(out, filepath.FromSlash(name)), buf.Bytes(), 0o644)
	}
	for i, p := range ordered {
		v := view{page: p, Root: p.Root(), Canonical: base + p.Addr()}
		// Previous and next stay in the section.
		if i > 0 && ordered[i-1].Section == p.Section {
			v.Prev = ordered[i-1]
		}
		if i < len(ordered)-1 && ordered[i+1].Section == p.Section {
			v.Next = ordered[i+1]
		}
		if err := os.MkdirAll(filepath.Join(out, filepath.FromSlash(path.Dir(p.Slug))), 0o755); err != nil {
			return 0, err
		}
		if err := write(p.Slug+".html", v); err != nil {
			return 0, err
		}
		if err := os.WriteFile(filepath.Join(out, filepath.FromSlash(p.Slug)+".md"), []byte(p.Markdown), 0o644); err != nil {
			return 0, err
		}
	}
	// GitHub Pages shows 404.html at whatever address was asked for, so its
	// links can't be relative.
	if err := write("404.html", view{page: &page{Title: "Page not found"}, Root: base, NotFound: true}); err != nil {
		return 0, err
	}
	idx, err := json.Marshal(searchIndex(ordered))
	if err != nil {
		return 0, err
	}
	return len(ordered), os.WriteFile(filepath.Join(out, "search.json"), idx, 0o644)
}

// buildMarker is a file in every built site, so a later build knows the
// folder is safe to replace.
const buildMarker = ".cyall-docs-build"

// clearOut removes an earlier build. It refuses a folder that holds anything
// else, so a mistyped -out can't delete someone's files.
func clearOut(out string) error {
	files, err := os.ReadDir(out)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(files) > 0 {
		if _, err := os.Stat(filepath.Join(out, buildMarker)); err != nil {
			return fmt.Errorf("%s isn't empty and isn't an earlier build of this site: delete it yourself, or pick another -out", out)
		}
	}
	return os.RemoveAll(out)
}

// copyAssets copies every asset and returns a short hash of them all.
func copyAssets(src, out string) (string, error) {
	h := sha256.New()
	files, err := os.ReadDir(src)
	if err != nil {
		return "", err
	}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(src, f.Name()))
		if err != nil {
			return "", err
		}
		h.Write(b)
		if err := os.WriteFile(filepath.Join(out, f.Name()), b, 0o644); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:10], nil
}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	// A heading can name its own section: "## Handle a 412 {#handling-412}".
	goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithAttribute()),
)

var (
	fenceExtra    = regexp.MustCompile("(?m)^(```\\w+) +\\w+$")
	endpointFence = regexp.MustCompile("(?m)^```endpoint$")
	headingID     = regexp.MustCompile(`(?m)^(#{2,3} .*?) +\{#[a-z0-9-]+\}$`)
)

// parsePage turns a content file into a page. The first line is the title and
// the first paragraph is the lead.
func parsePage(slug, src string) (*page, error) {
	src, err := expand(src)
	if err != nil {
		return nil, err
	}
	p := &page{Slug: slug, ids: map[string]bool{}}
	// "```bash big", "```endpoint" and "{#id}" are for the site, not part of
	// the Markdown.
	p.Markdown = fenceExtra.ReplaceAllString(src, "$1")
	p.Markdown = endpointFence.ReplaceAllString(p.Markdown, "```http")
	p.Markdown = headingID.ReplaceAllString(p.Markdown, "$1")

	source := []byte(src)
	doc := md.Parser().Parse(text.NewReader(source))
	h1, ok := doc.FirstChild().(*ast.Heading)
	if !ok || h1.Level != 1 {
		return nil, errors.New("the page must start with a # title")
	}
	p.Title = plain(h1, source)
	if p.Nav = navTitles[slug]; p.Nav == "" {
		p.Nav = strings.TrimPrefix(p.Title, "cyall ")
	}
	lead, ok := h1.NextSibling().(*ast.Paragraph)
	if !ok {
		return nil, errors.New("the title must be followed by a paragraph")
	}
	p.Lead = plain(lead, source)
	doc.RemoveChild(doc, h1)
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		h, ok := n.(*ast.Heading)
		if !ok {
			continue
		}
		id, _ := h.AttributeString("id")
		p.ids[string(id.([]byte))] = true
		if h.Level == 2 {
			p.Headings = append(p.Headings, heading{string(id.([]byte)), plain(h, source)})
		}
	}
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, source, doc); err != nil {
		return nil, err
	}
	p.Body = template.HTML(decorate(buf.String(), src))
	return p, nil
}

// plain is a node's text without markup.
func plain(n ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, in bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && in {
			b.Write(t.Segment.Value(source))
			if t.SoftLineBreak() {
				b.WriteByte(' ')
			}
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

const anchorIcon = `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M6.5 9.5 9.5 6.5M7 4.5l1-1a2.5 2.5 0 0 1 3.5 3.5l-1 1M9 11.5l-1 1A2.5 2.5 0 0 1 4.5 9l1-1" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`

var (
	codeBlock  = regexp.MustCompile(`(?s)<pre><code class="language-(\w+)">(.*?)</code></pre>`)
	bigFence   = regexp.MustCompile("(?m)^```(\\w+)( +big)?$")
	headingTag = regexp.MustCompile(`<h([23]) id="([^"]+)">(.*?)</h[23]>`)
	noteQuote  = regexp.MustCompile(`(?s)<blockquote>\n<p>\[!(NOTE|WARNING)\]\n(.*?)</blockquote>`)
	shortCode  = regexp.MustCompile(`<code>([^<]{1,24})</code>`)
	comment    = regexp.MustCompile(`(?m)^(\s*#.*)$`)
)

// decorate adds the site's own markup to goldmark's HTML: code block frames,
// heading links, callouts and scrolling tables.
func decorate(h, src string) string {
	var big []bool
	for _, m := range bigFence.FindAllStringSubmatch(src, -1) {
		big = append(big, m[2] != "")
	}
	i := 0
	h = codeBlock.ReplaceAllStringFunc(h, func(s string) string {
		m := codeBlock.FindStringSubmatch(s)
		lang, code, class := m[1], m[2], "codeblock"
		if i < len(big) && big[i] {
			class += " big"
		}
		i++
		label := lang
		switch lang {
		case "console":
			code, label = session(code), "terminal"
			class += " session"
		case "endpoint":
			verb, addr, _ := strings.Cut(strings.TrimSpace(code), " ")
			return fmt.Sprintf(`<div class="usage endpoint"><pre tabindex="0"><code class="src"><span class="method method-%s">%s</span> %s</code></pre></div>`, strings.ToLower(verb), verb, addr)
		case "text": // a usage line: a pattern to read, not a command to copy
			return `<div class="usage"><pre tabindex="0"><code class="src">` + code + `</code></pre></div>`
		default:
			code = comment.ReplaceAllString(code, `<span class="dim">$1</span>`)
		}
		return fmt.Sprintf(`<div class="%s"><div class="code-head"><span>%s</span></div><pre tabindex="0"><code class="src">%s</code></pre></div>`, class, label, code)
	})
	// Keep short inline code, such as --project, on one line.
	h = shortCode.ReplaceAllString(h, `<code class="nb">$1</code>`)
	h = headingTag.ReplaceAllString(h, `<h$1 id="$2">$3<a class="anchor" href="#$2" aria-label="Link to this section">`+anchorIcon+`</a></h$1>`)
	h = noteQuote.ReplaceAllStringFunc(h, func(s string) string {
		m := noteQuote.FindStringSubmatch(s)
		label := m[1][:1] + strings.ToLower(m[1][1:])
		return fmt.Sprintf(`<div class="callout callout-%s"><p class="callout-label">%s</p><p>%s</div>`, strings.ToLower(m[1]), label, m[2])
	})
	h = strings.ReplaceAll(h, "<table>", `<div class="table-wrap" tabindex="0"><table>`)
	return strings.ReplaceAll(h, "</table>", "</table></div>")
}

// session marks up a terminal session: lines that start with "$ " are what
// you type (and what the copy button copies), the rest is output.
func session(code string) string {
	lines := strings.Split(strings.TrimRight(code, "\n"), "\n")
	for i, l := range lines {
		if cmd, ok := strings.CutPrefix(l, "$ "); ok {
			lines[i] = `<span class="ps">$ </span><span class="cmd">` + cmd + `</span>`
			continue
		}
		// Show where the answers go in cyall login's two questions.
		switch strings.TrimSpace(l) {
		case "Server [https://contextyall.dev]:":
			l = strings.TrimSpace(l) + ` <span class="answer">press Enter</span>`
		case "API key (input hidden):":
			l = strings.TrimSpace(l) + ` <span class="answer">paste your key, press Enter</span>`
		}
		lines[i] = `<span class="out">` + l + `</span>`
	}
	return strings.Join(lines, "\n") + "\n"
}

var cardStart = regexp.MustCompile(`<h2 `)

// cards wraps each section of the home page, so they can sit side by side.
func cards(body template.HTML) template.HTML {
	parts := cardStart.Split(string(body), -1)
	out := parts[0] + `<div class="cards">`
	for _, c := range parts[1:] {
		out += `<section class="card"><h2 ` + c + `</section>`
	}
	return template.HTML(out + `</div>`)
}

var pageLink = regexp.MustCompile(`href="((?:\.\./)*[a-z0-9-]+(?:/[a-z0-9-]+)*)\.md(#[^"]*)?"`)
var sameLink = regexp.MustCompile(`href="#([^"]+)"`)

// fixLinks points links between content files, which are relative to the file
// they're in, at the site's pages, and fails on one that leads nowhere.
func fixLinks(p *page, pages map[string]*page) error {
	var bad []string
	body := pageLink.ReplaceAllStringFunc(string(p.Body), func(s string) string {
		m := pageLink.FindStringSubmatch(s)
		to := pages[path.Join(path.Dir(p.Slug), m[1])]
		if to == nil || (m[2] != "" && !to.ids[m[2][1:]]) {
			bad = append(bad, m[1]+".md"+m[2])
			return s
		}
		return `href="` + p.Root() + to.Addr() + m[2] + `"`
	})
	for _, m := range sameLink.FindAllStringSubmatch(body, -1) {
		if !p.ids[m[1]] {
			bad = append(bad, "#"+m[1])
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("broken links: %s", strings.Join(bad, ", "))
	}
	p.Body = template.HTML(body)
	return nil
}

type searchEntry struct {
	Section string `json:"s,omitempty"` // which docs it's in; none for the home page
	Page    string `json:"p"`           // the page's title
	Title   string `json:"t,omitempty"` // the section's, if not the page itself
	Href    string `json:"h"`
	Text    string `json:"x"`
}

var (
	sectionStart = regexp.MustCompile(`<h[23] id="([^"]+)">`)
	codeHead     = regexp.MustCompile(`<div class="code-head">.*?</div>`)
	inlineTags   = regexp.MustCompile(`</?(?:a|code|strong|em)\b[^>]*>`)
	tags         = regexp.MustCompile(`<[^>]+>`)
	spaces       = regexp.MustCompile(`\s+`)
)

// searchIndex has one entry for each page's opening and one for each section.
func searchIndex(pages []*page) []searchEntry {
	var out []searchEntry
	clean := func(h string) string {
		h = inlineTags.ReplaceAllString(codeHead.ReplaceAllString(h, " "), "")
		return strings.TrimSpace(spaces.ReplaceAllString(html.UnescapeString(tags.ReplaceAllString(h, " ")), " "))
	}
	for _, p := range pages {
		body, title, sec := string(p.Body), p.Title, ""
		if p.IsFront() {
			title = p.Nav
		}
		if p.Section != nil {
			sec = p.Section.Name
		}
		starts := sectionStart.FindAllStringSubmatchIndex(body, -1)
		end := len(body)
		if len(starts) > 0 {
			end = starts[0][0]
		}
		out = append(out, searchEntry{Section: sec, Page: title, Href: p.Addr(), Text: clean(body[:end])})
		for i, s := range starts {
			end := len(body)
			if i+1 < len(starts) {
				end = starts[i+1][0]
			}
			part, rest, _ := strings.Cut(body[s[1]:end], "<a class=\"anchor\"")
			_, rest, _ = strings.Cut(rest, "</a>")
			out = append(out, searchEntry{Section: sec, Page: title, Title: clean(part), Href: p.Addr() + "#" + body[s[2]:s[3]], Text: clean(rest)})
		}
	}
	return out
}
