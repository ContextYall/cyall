package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestValidKey(t *testing.T) {
	cur := "cyall_Ab12Cd34Ef56Gh78_123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghij"
	if !ValidKey(cur) || PublicID(cur) != "Ab12Cd34Ef56Gh78" || KeyPrefix(cur) != "cyall_Ab12Cd34Ef56Gh78_…" {
		t.Errorf("current format: valid=%v id=%q prefix=%q", ValidKey(cur), PublicID(cur), KeyPrefix(cur))
	}
	for _, k := range []string{"", "cyall_short", cur + "x", "CYALL_" + cur[6:], cur[:60] + "!", " " + cur} {
		if ValidKey(k) {
			t.Errorf("accepted %q", k)
		}
	}
	// The old format, with no public id, isn't a key any more and is never shown.
	old := "cyall_" + "abcdefghijklmnopqrstuvwxyzABCDEFGHIJ0123-_Q"
	if ValidKey(old) || PublicID(old) != "" || KeyPrefix(old) != "(not a valid key)" {
		t.Errorf("old format: valid=%v prefix=%q", ValidKey(old), KeyPrefix(old))
	}
	for _, k := range []string{"hunter2", "cyall_short", "sk-0123456789abcdef"} {
		if KeyPrefix(k) != "(not a valid key)" {
			t.Errorf("KeyPrefix(%q) = %q", k, KeyPrefix(k))
		}
	}
	// Base58 leaves out 0, O, I and l; a short id is malformed.
	for _, k := range []string{cur[:len(cur)-1] + "0", "cyall_Ab12Cd34Ef56Gh7_123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijk"} {
		if ValidKey(k) {
			t.Errorf("accepted %q", k)
		}
	}
}

func TestNormalizeHost(t *testing.T) {
	for in, want := range map[string]string{
		"contextyall.dev":          "https://contextyall.dev",
		"https://contextyall.dev/": "https://contextyall.dev",
		" http://localhost:3000 ":  "http://localhost:3000",
	} {
		if got, err := NormalizeHost(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	if _, err := NormalizeHost("ftp://x"); err == nil {
		t.Error("accepted ftp")
	}
}

// A key given as a server address is refused, and the error doesn't repeat it.
func TestNormalizeHostRefusesKeys(t *testing.T) {
	key := "cyall_Ab12Cd34Ef56Gh78_123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghij"
	for _, h := range []string{key, `"` + key + `"`, "Bearer " + key, "export CYALL_KEY=" + key, "https://" + key, "https://x.example/" + key, strings.ToUpper(key), key[:20]} {
		_, err := NormalizeHost(h)
		if err == nil || !strings.Contains(err.Error(), "API key") {
			t.Errorf("%s: %v", h, err)
		} else if strings.Contains(strings.ToLower(err.Error()), "ab12cd34") {
			t.Errorf("the error repeats the key: %v", err)
		}
	}
}

func TestRedactKeys(t *testing.T) {
	key := "cyall_Ab12Cd34Ef56Gh78_123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghij"
	random := "cyall_q7Rk-2ZtLmX0vB_nY4sHdW9cJf6PgTaE1uKiQo3SxMb"
	// Named by its shape, however its letters fall.
	plain := "cyall_aaaaaaaaaaaaaaaa_" + strings.Repeat("b", 43)
	for in, want := range map[string]string{
		`profile "` + key + `" and ` + random + ".": `profile "cyall_…" and cyall_….`,
		plain:                       "cyall_…",
		"notes_cyall_cli_" + key:    "notes_cyall_…",
		key[:len(key)-1]:            "cyall_…",
		KeyPrefix(key):              KeyPrefix(key),
		"cyall_release_notes saved": "cyall_release_notes saved",
		key + "-old":                "cyall_…",
		random + "_old":             "cyall_…",
		// A long entry name, as in the path of the copy edit keeps.
		"/tmp/cyall-edit-1/notes_cyall_cli_2026-12-23-release-planning-and-followups.txt":      "/tmp/cyall-edit-1/notes_cyall_cli_2026-12-23-release-planning-and-followups.txt",
		"/tmp/cyall-edit-1/docs_cyall_cli_2026-12-23-PR-42-Release-planning-and-followups.txt": "/tmp/cyall-edit-1/docs_cyall_cli_2026-12-23-PR-42-Release-planning-and-followups.txt",
	} {
		if got := RedactKeys(in); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}

func TestHasKey(t *testing.T) {
	key := "cyall_Ab12Cd34Ef56Gh78_123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghij"
	for in, want := range map[string]bool{
		key:                      true,
		"my key is " + key + ".": true,
		strings.ToLower(key):     true,
		key[:40]:                 true,
		"cyall_q7Rk-2ZtLmX0vB_nY4sHdW9cJf6PgTaE1uKiQo3SxMb": true,
		"Set CYALL_KEY and CYALL_CONFIG_DIR in CI":          false,
		"cyall_beta@example.com":                            false,
		KeyPrefix(key):                                      false,
	} {
		if got := HasKey(in); got != want {
			t.Errorf("%s: got %v", in, got)
		}
	}
}

func TestResolvePrecedence(t *testing.T) {
	t.Setenv("CYALL_CONFIG_DIR", t.TempDir())
	for _, v := range []string{"CYALL_PROFILE", "CYALL_HOST", "CYALL_PROJECT", "CYALL_KEY"} {
		t.Setenv(v, "")
	}
	f := &File{Current: "a", Profiles: map[string]Profile{
		"a": {Host: "https://a.example", Project: "proj-a"},
		"b": {Host: "https://b.example", Project: "proj-b"},
	}}
	dir := t.TempDir()

	r, err := Resolve(f, Overrides{}, dir, false)
	if err != nil || r.Profile != "a" || r.Host != "https://a.example" || r.Project != "proj-a" {
		t.Fatalf("current: %+v %v", r, err)
	}
	os.WriteFile(filepath.Join(dir, RepoFileName), []byte("profile = \"b\"\nproject = \"proj-x\"\n"), 0o644)
	r, _ = Resolve(f, Overrides{}, dir, false)
	if r.Profile != "b" || r.Host != "https://b.example" || r.Project != "proj-x" {
		t.Fatalf("repo file: %+v", r)
	}
	t.Setenv("CYALL_PROFILE", "a")
	t.Setenv("CYALL_PROJECT", "proj-env")
	r, _ = Resolve(f, Overrides{}, dir, false)
	if r.Profile != "a" || r.Project != "proj-env" || r.ProjectFrom != "CYALL_PROJECT" {
		t.Fatalf("env: %+v", r)
	}
	r, _ = Resolve(f, Overrides{Profile: "b", Project: "proj-flag", Host: "http://localhost:3000"}, dir, false)
	if r.Profile != "b" || r.Project != "proj-flag" || r.Host != "http://localhost:3000" || r.HostFrom != "--host" {
		t.Fatalf("flags: %+v", r)
	}
	if _, err := Resolve(f, Overrides{Profile: "nope"}, dir, false); err == nil {
		t.Fatal("unknown profile accepted")
	}
}

func TestRepoFileDirectoryIsIgnored(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, RepoFileName), 0o755)
	sub := filepath.Join(dir, "a")
	os.Mkdir(sub, 0o755)
	if rf, err := FindRepoFile(sub); err != nil || rf != nil {
		t.Fatalf("got %v, %v", rf, err)
	}
}

func TestNormalizeHostPlainHTTPOnlyForLoopback(t *testing.T) {
	for _, h := range []string{"http://localhost:3000", "http://127.0.0.1:8080", "http://127.9.9.9", "http://[::1]:3000", "http://LOCALHOST."} {
		if _, err := NormalizeHost(h); err != nil {
			t.Errorf("%s refused: %v", h, err)
		}
	}
	for _, h := range []string{"http://contextyall.example", "http://10.0.0.5:3000", "http://localhost.example.com", "http://192.168.1.2", "http://app.localhost"} {
		if _, err := NormalizeHost(h); err == nil || !strings.Contains(err.Error(), "https") {
			t.Errorf("%s accepted: %v", h, err)
		}
	}
}

func TestRepoFileSearchStopsAtRepoRoot(t *testing.T) {
	top := t.TempDir()
	os.WriteFile(filepath.Join(top, RepoFileName), []byte("profile = \"planted\"\n"), 0o644)
	deep := filepath.Join(top, "repo", "sub")
	os.MkdirAll(deep, 0o755)

	// Not in a repository (nor under home): only the folder itself counts.
	if rf, err := FindRepoFile(deep); err != nil || rf != nil {
		t.Fatalf("outside a repo: %+v %v", rf, err)
	}
	// In a repository: the search stops at its top.
	os.Mkdir(filepath.Join(top, "repo", ".git"), 0o755)
	if rf, err := FindRepoFile(deep); err != nil || rf != nil {
		t.Fatalf("above the repo root: %+v %v", rf, err)
	}
	os.WriteFile(filepath.Join(top, "repo", RepoFileName), []byte("profile = \"mine\"\n"), 0o644)
	if rf, err := FindRepoFile(deep); err != nil || rf == nil || rf.Profile != "mine" {
		t.Fatalf("at the repo root: %+v %v", rf, err)
	}
	// A worktree's or submodule's .git is a file; that counts too.
	os.Remove(filepath.Join(top, "repo", RepoFileName))
	os.WriteFile(filepath.Join(top, "repo", "sub", ".git"), []byte("gitdir: x\n"), 0o644)
	if rf, err := FindRepoFile(deep); err != nil || rf != nil {
		t.Fatalf(".git file: %+v %v", rf, err)
	}
}

func TestSavedKeyOnlyGoesToItsOwnHost(t *testing.T) {
	keyring.MockInit()
	t.Setenv("CYALL_CONFIG_DIR", t.TempDir())
	for _, v := range []string{"CYALL_PROFILE", "CYALL_HOST", "CYALL_PROJECT", "CYALL_KEY"} {
		t.Setenv(v, "")
	}
	const key = "cyall_AAAAAAAAAAAAAAAA_" + "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if err := SetKey("a", key); err != nil {
		t.Fatal(err)
	}
	f := &File{Current: "a", Profiles: map[string]Profile{"a": {Host: "https://a.example", Project: "p"}}}
	dir := t.TempDir()

	r, err := Resolve(f, Overrides{}, dir, true)
	if err != nil || r.Key != key {
		t.Fatalf("own host: %+v %v", r, err)
	}
	r, err = Resolve(f, Overrides{Host: "a.example/"}, dir, true)
	if err != nil || r.Key != key {
		t.Fatalf("own host by --host: %+v %v", r, err)
	}
	r, err = Resolve(f, Overrides{Host: "https://evil.example"}, dir, true)
	if err != nil || r.Key != "" || !strings.Contains(r.KeyNote, "CYALL_KEY") {
		t.Fatalf("--host elsewhere: %+v %v", r, err)
	}
	t.Setenv("CYALL_HOST", "https://evil.example")
	if r, _ = Resolve(f, Overrides{}, dir, true); r.Key != "" {
		t.Fatalf("CYALL_HOST elsewhere: %+v", r)
	}
	t.Setenv("CYALL_KEY", key)
	if r, _ = Resolve(f, Overrides{}, dir, true); r.Key != key || r.KeyFrom != "CYALL_KEY" {
		t.Fatalf("CYALL_KEY: %+v", r)
	}
}

func TestRepoFileWritableByAnyoneIsIgnored(t *testing.T) {
	if isWindows() {
		t.Skip("no owner checks on Windows")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, RepoFileName)
	os.WriteFile(p, []byte("profile = \"planted\"\n"), 0o644)
	os.Chmod(p, 0o666)
	if rf, err := FindRepoFile(dir); err != nil || rf != nil {
		t.Fatalf("world-writable file used: %+v %v", rf, err)
	}
	os.Chmod(p, 0o644)
	if rf, err := FindRepoFile(dir); err != nil || rf == nil {
		t.Fatalf("own file ignored: %+v %v", rf, err)
	}
}

// clearEnv keeps the developer's own settings out of a test.
func clearEnv(t *testing.T) {
	t.Helper()
	keyring.MockInit()
	t.Setenv("CYALL_CONFIG_DIR", t.TempDir())
	for _, v := range []string{"CYALL_PROFILE", "CYALL_HOST", "CYALL_PROJECT", "CYALL_KEY"} {
		t.Setenv(v, "")
	}
}

func testKey(c string) string {
	return "cyall_" + strings.Repeat(c, 16) + "_" + strings.Repeat(c, 43)
}

func TestRepoHost(t *testing.T) {
	const own, hosted = "https://ctx.example.com", DefaultHost
	all := map[string]Profile{
		"app":    {Host: hosted, Project: "app"},
		"own":    {Host: own, Project: "app"},
		"own-2":  {Host: own, Project: "two"},
		"own-2b": {Host: own, Project: "two"},
	}
	for name, c := range map[string]struct {
		file, current      string
		flags              Overrides
		env                map[string]string
		profile, host, key string // key: the profile whose key is used, or "env"
		note               string
	}{
		"saved profile for the host":      {file: "host='" + own + "'\nproject='app'", current: "app", profile: "own", host: own, key: "own"},
		"hosted, named":                   {file: "host='" + hosted + "'\nproject='app'", current: "own", profile: "app", host: hosted, key: "app"},
		"current profile fits":            {file: "host='" + own + "'", current: "own-2", profile: "own-2", host: own, key: "own-2"},
		"two fit":                         {file: "host='" + own + "'\nproject='two'", current: "app", host: own, note: "own-2, own-2b"},
		"two fit, one current":            {file: "host='" + own + "'\nproject='two'", current: "own-2b", profile: "own-2b", host: own, key: "own-2b"},
		"none fits":                       {file: "host='https://evil.example'\nproject='app'", current: "app", host: "https://evil.example", note: "no key is saved"},
		"its profile is for another host": {file: "host='https://evil.example'\nprofile='app'", current: "app", profile: "app", host: "https://evil.example", note: "only sent to " + hosted},
		"its profile is missing":          {file: "host='" + own + "'\nprofile='gone'\nproject='app'", current: "app", profile: "own", host: own, key: "own"},
		"--profile wins":                  {file: "host='" + own + "'", flags: Overrides{Profile: "app"}, profile: "app", host: hosted, key: "app"},
		"--host wins":                     {file: "host='" + own + "'", current: "app", flags: Overrides{Host: hosted}, profile: "app", host: hosted, key: "app"},
		"CYALL_KEY, file's host":          {file: "host='" + own + "'\nproject='app'", current: "app", env: map[string]string{"CYALL_KEY": testKey("Z")}, profile: "own", host: own, note: "CYALL_HOST"},
		"CYALL_KEY, file agrees with the current profile":          {file: "host='" + own + "'\nproject='app'", current: "own", env: map[string]string{"CYALL_KEY": testKey("Z")}, profile: "own", host: own, key: "env"},
		"CYALL_KEY, same CYALL_HOST":                               {file: "host='" + own + "'", env: map[string]string{"CYALL_KEY": testKey("Z"), "CYALL_HOST": own}, host: own, key: "env"},
		"CYALL_KEY, hosted in the file":                            {file: "host='" + hosted + "'\nproject='app'", env: map[string]string{"CYALL_KEY": testKey("Z")}, profile: "app", host: hosted, key: "env"},
		"CYALL_KEY, hosted in the file, current profile elsewhere": {file: "host='" + hosted + "'\nproject='app'", current: "own", env: map[string]string{"CYALL_KEY": testKey("Z")}, profile: "app", host: hosted, note: "CYALL_HOST"},
		"CYALL_KEY, hosted in the file, current profile hosted":    {file: "host='" + hosted + "'\nproject='app'", current: "app", env: map[string]string{"CYALL_KEY": testKey("Z")}, profile: "app", host: hosted, key: "env"},
		"CYALL_KEY, no host":                                       {env: map[string]string{"CYALL_KEY": testKey("Z"), "CYALL_PROJECT": "app"}, host: hosted, key: "env"},
		"CYALL_HOST agrees with the file":                          {file: "host='" + own + "'\nproject='app'", current: "app", env: map[string]string{"CYALL_HOST": own + "/"}, profile: "own", host: own, key: "own"},
		"nothing set":                                              {host: hosted},
	} {
		t.Run(name, func(t *testing.T) {
			clearEnv(t)
			keys := map[string]string{"env": testKey("Z"), "": ""}
			for p := range all {
				keys[p] = testKey(string(rune('A' + len(keys))))
				SetKey(p, keys[p])
			}
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			dir := t.TempDir()
			if c.file != "" {
				os.WriteFile(filepath.Join(dir, RepoFileName), []byte(c.file), 0o644)
			}
			r, err := Resolve(&File{Current: c.current, Profiles: all}, c.flags, dir, true)
			if err != nil {
				t.Fatal(err)
			}
			if r.Profile != c.profile || r.Host != c.host || r.Key != keys[c.key] || (c.note == "") != (r.KeyNote == "") || !strings.Contains(r.KeyNote, c.note) {
				t.Errorf("got %+v", r)
			}
		})
	}
}

// A repository that names a profile this machine lacks, and no host, may mean
// any server: don't guess the hosted one and send it CYALL_KEY.
func TestMissingRepoProfileDoesNotFallBack(t *testing.T) {
	clearEnv(t)
	t.Setenv("CYALL_KEY", testKey("Z"))
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, RepoFileName), []byte("profile='gone'\nproject='app'"), 0o644)
	if r, err := Resolve(&File{}, Overrides{}, dir, true); err == nil {
		t.Fatalf("got %+v", r)
	}
}

func TestCheckRepoHost(t *testing.T) {
	for in, want := range map[string]string{
		"ctx.example.com":                 "https://ctx.example.com",
		"https://ctx.example.com:8443/a/": "https://ctx.example.com:8443/a",
		"http://localhost:3000":           "http://localhost:3000",
		"http://[::1]:3000":               "http://[::1]:3000",
	} {
		if got, err := CheckRepoHost(in); err != nil || got != want {
			t.Errorf("%s: %q %v", in, got, err)
		}
	}
	for _, in := range []string{
		"https://contextyall.dev@evil.example", "https://ctx.example.com?x", "https://ctx.example.com#x",
		"https://с.example.com", "http://ctx.example.com", "not a host", testKey("A"),
		"https://ctx.example.com/\u009b2J", "https://ctx.example.com/\u202emoc", "https://ctx.example.com/ (a b)",
	} {
		if got, err := CheckRepoHost(in); err == nil {
			t.Errorf("accepted %s as %s", in, got)
		}
		// One that's set but wrong stops cyall. It doesn't fall back.
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, RepoFileName), []byte("host = '"+in+"'\n"), 0o644)
		if _, err := Resolve(&File{}, Overrides{}, dir, false); err == nil {
			t.Errorf("a file with %s was accepted", in)
		}
	}
}

// FindRepoFile never looks above the home folder, so a new file can't go there.
func TestRepoRootStopsAtHome(t *testing.T) {
	outer := t.TempDir()
	home := filepath.Join(outer, "home")
	proj := filepath.Join(home, "proj")
	sub := filepath.Join(proj, "sub")
	os.MkdirAll(sub, 0o755)
	os.Mkdir(filepath.Join(outer, ".git"), 0o755)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if got, err := RepoRoot(sub); err != nil || got != sub {
		t.Errorf("no repository in home: %s %v", got, err)
	}
	os.Mkdir(filepath.Join(proj, ".git"), 0o755)
	if got, err := RepoRoot(sub); err != nil || got != proj {
		t.Errorf("repository in home: %s %v", got, err)
	}
}

// -p for a profile on another server brings that profile's project: the
// file's is on the file's server.
func TestNamedProfileProject(t *testing.T) {
	clearEnv(t)
	f := &File{Profiles: map[string]Profile{
		"app": {Host: DefaultHost, Project: "app"},
		"own": {Host: "https://ctx.example.com", Project: "two"},
	}}
	dir := t.TempDir()
	write := func(s string) { os.WriteFile(filepath.Join(dir, RepoFileName), []byte(s), 0o644) }
	write("host='https://ctx.example.com'\nproject='repo'")
	for p, want := range map[string]string{"app": "app", "own": "repo"} {
		if r, err := Resolve(f, Overrides{Profile: p}, dir, false); err != nil || r.Project != want {
			t.Errorf("-p %s: %+v %v", p, r, err)
		}
	}
	write("project='repo'")
	if r, err := Resolve(f, Overrides{Profile: "app"}, dir, false); err != nil || r.Project != "repo" {
		t.Errorf("no host in the file: %+v %v", r, err)
	}
}

// A .cyall.toml that was skipped may name another server, so the hosted one
// isn't used in its place.
func TestIgnoredRepoFileStopsDefaultHost(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no owner or permission check on Windows")
	}
	clearEnv(t)
	t.Setenv("CYALL_KEY", testKey("Z"))
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	os.Mkdir(sub, 0o755)
	p := filepath.Join(dir, RepoFileName)
	os.WriteFile(p, []byte("host='https://own.example'\nproject='app'"), 0o644)
	os.Chmod(p, 0o666)
	for _, wd := range []string{dir, sub} {
		if r, err := Resolve(&File{}, Overrides{}, wd, true); err == nil || !strings.Contains(err.Error(), "was ignored") {
			t.Errorf("%s: %+v %v", wd, r, err)
		}
		r, err := Resolve(&File{}, Overrides{Host: "https://own.example"}, wd, true)
		if err != nil || r.Host != "https://own.example" || r.Key == "" {
			t.Errorf("%s with --host: %+v %v", wd, r, err)
		}
	}
	os.Remove(p)
	if r, err := Resolve(&File{}, Overrides{}, sub, true); err != nil || r.Host != DefaultHost {
		t.Errorf("no file: %+v %v", r, err)
	}
}

func TestSameHost(t *testing.T) {
	const a = "https://ctx.example.com/Team"
	for b, want := range map[string]bool{
		a:                               true,
		"https://CTX.example.com/Team/": true,
		"https://ctx.example.com/team":  false,
		"https://ctx.example.com":       false,
		"not a host":                    false,
	} {
		if sameHost(a, b) != want {
			t.Errorf("%s: want %v", b, want)
		}
	}
	if !sameHost("https://CTX.example.com", "https://ctx.example.com/") {
		t.Error("letter case in the host name matters")
	}
}
