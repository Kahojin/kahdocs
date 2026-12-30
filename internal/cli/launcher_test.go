package cli_test

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// releaseServer serves a fake release v<v>: the test kd build under the name the launcher asks for.
func releaseServer(t *testing.T, v string, corrupt bool) *httptest.Server {
	t.Helper()
	bin, err := os.ReadFile(os.Getenv("KD_BIN"))
	if err != nil {
		t.Fatal(err)
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	name := fmt.Sprintf("kd_%s_%s_%s%s", v, runtime.GOOS, runtime.GOARCH, ext)
	sum := sha256.Sum256(bin)
	if corrupt {
		sum[0] ^= 0xff
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v"+v+"/"+name, func(w http.ResponseWriter, r *http.Request) { w.Write(bin) })
	mux.HandleFunc("/v"+v+"/checksums.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%x  %s\n%x  other\n", sum, name, sum)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// launch runs the project launcher with sh and a private cache.
func launch(t *testing.T, e *env, cache string, extra map[string]string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", append([]string{e.Path(".kahdocs/kd")}, args...)...)
	cmd.Dir = e.Root
	env := []string{}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "KD_BIN=") && !strings.HasPrefix(kv, "XDG_CACHE_HOME=") && !strings.HasPrefix(kv, "LOCALAPPDATA=") {
			env = append(env, kv)
		}
	}
	env = append(env, "XDG_CACHE_HOME="+cache, "LOCALAPPDATA="+cache)
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestLauncher(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	e := setup(t)
	e.ok("pin", "0.4.0")
	cache := t.TempDir()

	// checksum mismatch: refused, nothing cached
	bad := releaseServer(t, "0.4.0", true)
	out, err := launch(t, e, cache, map[string]string{"KD_RELEASE_URL": bad.URL}, "version")
	if err == nil || !strings.Contains(out, "checksum mismatch") {
		t.Fatalf("corrupt release accepted: %v\n%s", err, out)
	}

	// download, verify, cache, run
	good := releaseServer(t, "0.4.0", false)
	out, err = launch(t, e, cache, map[string]string{"KD_RELEASE_URL": good.URL}, "version")
	if err != nil || !strings.HasPrefix(out, "kd ") {
		t.Fatalf("launcher: %v\n%s", err, out)
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	if _, err := os.Stat(filepath.Join(cache, "kahdocs", "0.4.0", "kd"+ext)); err != nil {
		t.Fatalf("not cached: %v", err)
	}

	// cached: no network needed
	good.Close()
	if out, err := launch(t, e, cache, map[string]string{"KD_RELEASE_URL": "http://127.0.0.1:1"}, "version"); err != nil {
		t.Fatalf("cache not used: %v\n%s", err, out)
	}

	// KD_BIN wins
	if out, err := launch(t, e, t.TempDir(), map[string]string{"KD_BIN": os.Getenv("KD_BIN"), "KD_RELEASE_URL": "http://127.0.0.1:1"}, "version"); err != nil {
		t.Fatalf("KD_BIN ignored: %v\n%s", err, out)
	}

	// nothing reachable, no matching kd on PATH: clear failure, exit 127
	out, err = launch(t, e, t.TempDir(), map[string]string{"KD_RELEASE_URL": "http://127.0.0.1:1"}, "version")
	var exit *exec.ExitError
	if err == nil || !strings.Contains(out, "kd 0.4.0 unavailable") || (errorAs(err, &exit) && exit.ExitCode() != 127) {
		t.Fatalf("failure not reported: %v\n%s", err, out)
	}
}

func errorAs(err error, target **exec.ExitError) bool {
	e, ok := err.(*exec.ExitError)
	if ok {
		*target = e
	}
	return ok
}
