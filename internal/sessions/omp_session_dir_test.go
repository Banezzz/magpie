package sessions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/appdir"
)

func TestOmpSessionDir(t *testing.T) {
	setup(t)
	base := t.TempDir()
	dir := filepath.Join(base, "reviewer's [work]")
	copyTree(t, "testdata/omp-calls/agent/sessions/--work-relay--", dir)
	const id = "01a1343c-ec54-759d-9aba-563bba5be0cf"
	calls := func() []Call { return AgentCalls(time.Time{}, "omp") }
	if got := calls(); len(got) != 0 {
		t.Fatalf("unlisted folder read: %v", got)
	}

	set := func(dirs ...string) {
		t.Helper()
		b, err := json.Marshal(dirs)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(appdir.Config(), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(appdir.Config(), "omp-session-dirs.json"), b, 0600); err != nil {
			t.Fatal(err)
		}
		Reset()
	}
	set("testdata/omp-calls/agent/sessions/--work-relay--", base)
	if got := calls(); len(got) != 0 {
		t.Fatalf("relative or nested directory read: %v", got)
	}
	set(dir, dir, filepath.Join(base, "missing"))
	got := calls()
	if len(got) != 1 || got[0].Session != id || got[0].Tokens != (Tokens{Input: 204, Output: 30, CacheRead: 1000}) {
		t.Fatalf("calls from --session-dir: got %v, want one call with its token counts", got)
	}
	if !slices.Contains(Found(), "omp") || !slices.Contains(Dirs(), dir) {
		t.Fatal("custom folder missing from session sources")
	}
	session := find(t, List(0), "omp", id)
	if !strings.Contains(session.Resume, "omp --session-dir "+argQuote(dir)+" --resume "+id) {
		t.Errorf("resume: %q", session.Resume)
	}
	if !slices.ContainsFunc(traceLineFiles(), func(f file) bool { return f.agent == "omp" && f.path == session.Path }) {
		t.Error("trace source missing")
	}
	copyTree(t, "testdata/omp-calls/agent", OmpDir())
	Reset()
	if got := calls(); len(got) != 1 {
		t.Fatalf("copy also in default store counted %d times", len(got))
	}
	if n := count(List(0), "omp"); n != 1 {
		t.Fatalf("got %d sessions for the same id", n)
	}
	off := func() bool { return true }
	old := OwnOff.Swap(&off)
	defer OwnOff.Store(old)
	if len(ompFiles()) != 0 || len(calls()) != 0 {
		t.Error("read while disabled")
	}
}
