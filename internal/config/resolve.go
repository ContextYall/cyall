package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/zalando/go-keyring"
)

// KeyringService is the credential store's service name for cyall keys.
const KeyringService = "cyall"

var (
	// cyall_<16-character public id>_<43 base58 characters>.
	keyFormat = regexp.MustCompile(`^cyall_([A-Za-z0-9]{16})_[1-9A-HJ-NP-Za-km-z]{43}$`)
)

// ValidKey reports whether s looks like a ContextY'all API key.
func ValidKey(s string) bool { return keyFormat.MatchString(s) }

// PublicID returns the public id a key carries, or "".
func PublicID(s string) string {
	if m := keyFormat.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

// KeyPrefix is the part of a key that's safe to show: "cyall_" and its
// public id, which the admin API also lists. Anything that isn't a valid key
// (a mistyped CYALL_KEY, say) is never shown at all, since it might be a
// short secret of some other kind.
func KeyPrefix(s string) string {
	if id := PublicID(s); id != "" {
		return "cyall_" + id + "_…"
	}
	return "(not a valid key)"
}

// HasKeyText reports whether s contains the start of an API key.
func HasKeyText(s string) bool { return strings.Contains(strings.ToLower(s), "cyall_") }

// keyStart matches a key's public id and the start of its secret, in any
// letter case.
var keyStart = regexp.MustCompile(`(?i)cyall_[a-z0-9]{16}_[a-z0-9]`)

// HasKey reports whether free text holds an API key, whole or cut short.
// Unlike HasKeyText, it allows names that only start like one, such as
// CYALL_KEY.
func HasKey(s string) bool { return keyStart.MatchString(s) || RedactKeys(s) != s }

var (
	// longRun matches cyall_ and 43 or more key-like characters. It's longer
	// than anything KeyPrefix returns.
	longRun = regexp.MustCompile(`cyall_[A-Za-z0-9_-]{43,}`)
	// currentKey finds a key inside a longer run.
	currentKey = regexp.MustCompile(`cyall_[A-Za-z0-9]{16}_[1-9A-HJ-NP-Za-km-z]{43}`)
	// innerCapital is a capital letter in the middle of a word.
	innerCapital = regexp.MustCompile(`[a-z0-9][A-Z]`)
)

// RedactKeys hides any whole API key in s. Messages repeat what the user
// typed, and that can be a key given in the wrong place. They also name
// entries and files, such as the copy edit keeps, and those must stay
// readable. A key is known by its shape. Anything else that long (a key
// mistyped or pasted with extra characters, say) is taken for a secret when
// its letters look random: at least three capitals in the middle of words,
// which names like cyall_cli_2026-12-23-PR-42-Release-notes don't have.
func RedactKeys(s string) string {
	return longRun.ReplaceAllStringFunc(s, func(m string) string {
		if currentKey.MatchString(m) || len(innerCapital.FindAllString(m, 3)) == 3 {
			return "cyall_…"
		}
		return m
	})
}

// ErrNoCredentialStore means the OS has no usable credential store.
var ErrNoCredentialStore = errors.New("no OS credential store is available")

// GetKey reads a profile's key from the OS credential store.
// Returns "" with no error when the profile has no key saved.
func GetKey(profile string) (string, error) {
	k, err := keyring.Get(KeyringService, profile)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrNoCredentialStore, err)
	}
	return k, nil
}

// SetKey saves a profile's key in the OS credential store.
func SetKey(profile, key string) error {
	if err := keyring.Set(KeyringService, profile, key); err != nil {
		return fmt.Errorf("%w: %v", ErrNoCredentialStore, err)
	}
	return nil
}

// DeleteKey removes a profile's key. A key that isn't there is not an error.
func DeleteKey(profile string) error {
	err := keyring.Delete(KeyringService, profile)
	if err == nil || errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return fmt.Errorf("%w: %v", ErrNoCredentialStore, err)
}

// Overrides are the values given on the command line ("" = not given).
type Overrides struct {
	Profile string
	Host    string
	Project string
}

// Resolved is what a command runs with, and where each value came from.
type Resolved struct {
	Profile, ProfileFrom string
	Host, HostFrom       string
	Project, ProjectFrom string
	Key, KeyFrom         string
	// KeyNote, when set, says why no saved key was used (the host isn't
	// the profile's own, say), for "no API key" errors.
	KeyNote  string
	RepoFile *RepoFile
}

// FromDefault is Resolved.HostFrom when nothing named a server.
const FromDefault = "default"

// Resolve picks the profile, host, project and key for a command.
//
// The host is the first of: --host, CYALL_HOST, the profile named by --profile
// or CYALL_PROFILE, the nearest .cyall.toml's host, the profile that file
// names, the current profile, DefaultHost.
//
// A key never goes to a server just because a .cyall.toml names it. A saved
// key is used only for its own profile's host, and CYALL_KEY, which isn't tied
// to a server, only when something other than the file confirms the host. The
// file can still name one of the user's own profiles: with no host in the
// file, that profile's server counts as chosen.
func Resolve(f *File, o Overrides, cwd string, needKey bool) (*Resolved, error) {
	r := &Resolved{}
	rf, err := FindRepoFile(cwd)
	if err != nil {
		return nil, err
	}
	r.RepoFile = rf

	pick := func(dst, from *string, vals ...[2]string) {
		for _, v := range vals {
			if v[0] != "" {
				*dst, *from = v[0], v[1]
				return
			}
		}
	}
	repo := RepoFile{}
	if rf != nil {
		repo = *rf
	}
	pick(&r.Profile, &r.ProfileFrom,
		[2]string{o.Profile, "--profile"},
		[2]string{os.Getenv("CYALL_PROFILE"), "CYALL_PROFILE"},
		[2]string{repo.Profile, repo.Path},
		[2]string{f.Current, "current profile"},
	)
	// A profile named for this command, not by a file or by habit.
	named := r.ProfileFrom == "--profile" || r.ProfileFrom == "CYALL_PROFILE"
	var missingProfile error
	if r.Profile != "" {
		if _, ok := f.Profiles[r.Profile]; !ok {
			missingProfile = fmt.Errorf("profile %q (from %s) doesn't exist; run cyall profile ls, or cyall login --profile %s", r.Profile, r.ProfileFrom, r.Profile)
			// A profile asked for by name must exist. One named by a
			// .cyall.toml is only a default: on a machine without it (CI,
			// say), the environment can supply everything instead.
			if named {
				return nil, missingProfile
			}
			r.Profile, r.ProfileFrom = "", ""
		}
	}

	pick(&r.Host, &r.HostFrom,
		[2]string{o.Host, "--host"},
		[2]string{os.Getenv("CYALL_HOST"), "CYALL_HOST"},
	)
	repoHost := r.Host == "" && !named && repo.Host != ""
	// The same address from a flag or the environment is still this
	// repository's server.
	ownServer := repoHost || (repo.Host != "" && sameHost(r.Host, repo.Host))
	// A profile named for another server than the file's brings its own
	// project. --host and CYALL_HOST have none to bring, so they keep the
	// file's: the server may be a copy of it.
	repoProject := repo.Project
	if named && repo.Host != "" && !ownServer && !sameHost(f.Profiles[r.Profile].Host, repo.Host) {
		repoProject = ""
	}
	// The project also picks between profiles, so settle it first.
	pick(&r.Project, &r.ProjectFrom,
		[2]string{o.Project, "--project"},
		[2]string{os.Getenv("CYALL_PROJECT"), "CYALL_PROJECT"},
		[2]string{repoProject, repo.Path},
	)
	if repoHost {
		r.Host, r.HostFrom = repo.Host, repo.Path
	}
	if ownServer && !named {
		if repo.Profile == "" || missingProfile != nil {
			// The current profile may be for another server: use the one
			// saved for this server instead.
			r.Profile, r.ProfileFrom, r.KeyNote = f.profileFor(repo.Host, r.Project)
			if r.Profile != "" {
				missingProfile = nil
			}
		}
	}
	prof := f.Profiles[r.Profile]
	profSrc := ""
	if r.Profile != "" {
		profSrc = "profile " + r.Profile
	}
	if r.Host == "" {
		pick(&r.Host, &r.HostFrom,
			[2]string{prof.Host, profSrc},
			[2]string{DefaultHost, FromDefault},
		)
	}
	if r.Project == "" {
		pick(&r.Project, &r.ProjectFrom, [2]string{prof.Project, profSrc})
	}
	if r.HostFrom == FromDefault {
		// A file that was skipped may name this repository's server, so don't
		// guess: CYALL_KEY could be for that one.
		if p := nearestRepoFile(cwd); p != "" && (rf == nil || p != rf.Path) {
			return nil, fmt.Errorf("%s was ignored, because it can't be read, belongs to another user or can be changed by anyone, so the server isn't known; fix its owner or permissions, or name the server with --host or CYALL_HOST", p)
		}
	}
	h, err := NormalizeHost(r.Host)
	if err != nil {
		return nil, err
	}
	r.Host = h
	if r.Project != "" && !ValidProjectKey(r.Project) {
		return nil, fmt.Errorf("invalid project key %q (from %s)", r.Project, r.ProjectFrom)
	}

	if missingProfile != nil && (r.HostFrom == FromDefault || (needKey && strings.TrimSpace(os.Getenv("CYALL_KEY")) == "")) {
		return nil, missingProfile
	}

	if k := strings.TrimSpace(os.Getenv("CYALL_KEY")); k != "" {
		// Without the file, CYALL_KEY would go to the current profile's server,
		// or to DefaultHost with no current profile. A file that names the same
		// one changes nothing; any other needs CYALL_HOST to confirm it.
		without := DefaultHost
		if f.Current != "" {
			without = f.Profiles[f.Current].Host
		}
		if repoHost && !sameHost(r.Host, without) {
			r.KeyNote = fmt.Sprintf("CYALL_KEY isn't sent to %s, because only %s names that server; if the key is for it, set CYALL_HOST to the same address", r.Host, r.HostFrom)
			return r, nil
		}
		r.Key, r.KeyFrom, r.KeyNote = k, "CYALL_KEY", ""
	} else if r.Profile != "" && needKey && r.HostFrom != profSrc && !sameHost(r.Host, prof.Host) {
		// A profile's saved key goes only to the profile's own server, so
		// --host, CYALL_HOST or a .cyall.toml pointed elsewhere can't collect it.
		r.KeyNote = fmt.Sprintf("profile %s's saved key is only sent to %s, not to %s (from %s); set CYALL_KEY to use another key there", r.Profile, prof.Host, r.Host, r.HostFrom)
		if repoHost {
			r.KeyNote = fmt.Sprintf("profile %s's saved key is only sent to %s, not to %s (from %s)", r.Profile, prof.Host, r.Host, r.HostFrom)
		}
	} else if r.Profile != "" && needKey {
		k, err := GetKey(r.Profile)
		if err != nil {
			return nil, fmt.Errorf("reading the key for profile %s: %w (set CYALL_KEY instead)", r.Profile, err)
		}
		if k != "" {
			r.Key, r.KeyFrom = k, "credential store"
		}
	}
	return r, nil
}

// profileFor finds the saved profile for a server and, when given, a project:
// the current one if it fits, else the only one that does. Otherwise it
// returns no name, and a note saying why.
func (f *File) profileFor(host, project string) (name, from, note string) {
	var fits []string
	for _, n := range f.Names() {
		if p := f.Profiles[n]; sameHost(p.Host, host) && (project == "" || p.Project == project) {
			if n == f.Current {
				return n, "current profile", ""
			}
			fits = append(fits, n)
		}
	}
	what := host
	if project != "" {
		what = fmt.Sprintf("project %s on %s", project, host)
	}
	switch len(fits) {
	case 0:
		return "", "", fmt.Sprintf("no key is saved for %s, which this repository uses; run cyall login", what)
	case 1:
		return fits[0], "the saved profile for " + what, ""
	}
	return "", "", fmt.Sprintf("more than one profile is for %s: %s; choose one with --profile", what, strings.Join(fits, ", "))
}

// SameHost reports whether two addresses name the same server.
func SameHost(a, b string) bool { return sameHost(a, b) }

// sameHost compares two hosts after normalizing them, ignoring letter case
// except in a path, where /Team and /team can be different servers. A host
// that doesn't normalize matches nothing.
func sameHost(a, b string) bool {
	na, err := NormalizeHost(a)
	if err != nil {
		return false
	}
	nb, err := NormalizeHost(b)
	if err != nil {
		return false
	}
	return lowerHost(na) == lowerHost(nb)
}

// lowerHost puts a normalized host's scheme and host name in lower case.
func lowerHost(h string) string {
	scheme, rest, _ := strings.Cut(h, "://")
	name, path, _ := strings.Cut(rest, "/")
	return strings.ToLower(scheme+"://"+name) + "/" + path
}
