package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/kahojin/kahdocs/internal/cli"
)

// GitHub Windows runners hand out temporary folders as 8.3 short paths while git reports long ones.
func TestIgnoreFromShortPath(t *testing.T) {
	e := setup(t)
	e.Write("backend/models.py", "serial = Field()  # D-serial\n")
	e.Commit("code")
	long, _ := syscall.UTF16PtrFromString(e.Root)
	buf := make([]uint16, 1024)
	n, err := syscall.GetShortPathName(long, &buf[0], uint32(len(buf)))
	short := syscall.UTF16ToString(buf[:n])
	if err != nil || short == e.Root {
		t.Skip("no 8.3 short name for the temporary folder")
	}
	var out, errOut bytes.Buffer
	if code := cli.RunIn(short, []string{"ignore", "D-serial", "backend/models.py"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d from %s\n%s%s", code, short, out.String(), errOut.String())
	}
	sub := filepath.Join(short, "backend")
	if code := cli.RunIn(sub, []string{"ignore", "--remove", "D-serial", "models.py"}, &out, &errOut); code != 0 {
		t.Fatalf("relative to a subfolder: exit %d\n%s", code, errOut.String())
	}
	if data, _ := os.ReadFile(filepath.Join(e.Root, ".kahdocs", "ignore.toml")); strings.Contains(string(data), "D-serial") {
		t.Fatal(string(data))
	}
}
