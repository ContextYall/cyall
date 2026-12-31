package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func metaOf(t *testing.T, out string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("%v in %q", err, out)
	}
	return m
}

func TestEntryIDs(t *testing.T) {
	h := newHarness(t)
	h.login(rwKey)
	id, _ := metaOf(t, h.run("put", "security/zap", "--value", "found", "--json").out)["id"].(string)
	if !entryID.MatchString(id) {
		t.Fatalf("put --json id = %q", id)
	}
	if r := h.run("upsert", "list", "--match", "n", "--value", `{"n":1}`, "--json"); metaOf(t, r.out)["id"] == nil {
		t.Fatalf("upsert --json = %q", r.out)
	}

	// The same output as by key, in each form.
	for _, extra := range [][]string{nil, {"--meta"}, {"--json"}} {
		byKey := h.run(append([]string{"get", "security/zap"}, extra...)...)
		byID := h.run(append([]string{"get", "--id", id}, extra...)...)
		if byID != byKey || byID.code != 0 || byID.out == "" {
			t.Fatalf("%v: by id %+v, by key %+v", extra, byID, byKey)
		}
	}

	// Completion offers keys, but none once --id is given.
	if r := h.run("__complete", "get", ""); !strings.Contains(r.out, "security/zap") {
		t.Fatalf("complete get = %+v", r)
	}
	if r := h.run("__complete", "get", "--id", id, ""); strings.Contains(r.out, "security/zap") {
		t.Fatalf("complete get --id = %+v", r)
	}

	// ls: in --json and the table, and not in piped output.
	if r := h.run("ls", "security/", "--json"); !strings.Contains(r.out, `"id":"`+id+`"`) {
		t.Fatalf("ls --json = %q", r.out)
	}
	if r := h.run("ls", "security/"); r.out != "security/zap\n" {
		t.Fatalf("ls piped = %q", r.out)
	}
	h.tty = true
	r := h.run("ls", "security/")
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if len(lines) != 2 || !strings.HasSuffix(lines[0], "ID") || !strings.HasSuffix(lines[1], id) {
		t.Fatalf("ls table = %q", r.out)
	}
}

func TestGetByIDErrors(t *testing.T) {
	h := newHarness(t)
	h.login(rwKey)
	const unknown = "AAAAAAAAAAAAAAAA"
	for _, c := range []struct {
		args []string
		code int
		msg  string
	}{
		{[]string{"get", "--id", unknown}, ExitNotFound, "no entry with ID " + unknown},
		{[]string{"get", "--id", "prs/42"}, ExitUsage, "isn't an entry ID"},
		{[]string{"get", "--id", ""}, ExitUsage, "isn't an entry ID"},
		{[]string{"get", "--id", unknown, "prs/42"}, ExitUsage, "not both"},
		{[]string{"get"}, ExitUsage, "missing entry key"},
	} {
		if r := h.run(c.args...); r.code != c.code || !strings.Contains(r.errOut, c.msg) {
			t.Errorf("%v: %+v", c.args, r)
		}
	}
}

func TestServerWithoutEntryIDs(t *testing.T) {
	h := newHarness(t)
	h.srv.NoIDs = true
	h.login(rwKey)
	if r := h.run("put", "k", "--value", "x", "--json"); r.code != 0 || strings.Contains(r.out, `"id"`) {
		t.Fatalf("put --json = %+v", r)
	}
	if r := h.run("get", "--id", "AAAAAAAAAAAAAAAA"); r.code != ExitNotFound || !strings.Contains(r.errOut, "older than ContextY'all 1.5.0") {
		t.Fatalf("get --id = %+v", r)
	}
	h.tty = true
	if r := h.run("ls"); !strings.HasSuffix(strings.SplitN(r.out, "\n", 2)[0], "UPDATED") {
		t.Fatalf("ls table = %q", r.out)
	}
}
