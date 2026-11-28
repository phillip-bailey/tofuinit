package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// When TOFUINIT_MAIN_ARGS is set, this test runs main() with those arguments
// (separated by \x1f) in a child process, so exit codes can be checked.
func TestHelperMain(t *testing.T) {
	args, ok := os.LookupEnv("TOFUINIT_MAIN_ARGS")
	if !ok {
		t.Skip("helper process only")
	}
	os.Args = []string{"tofuinit"}
	if args != "" {
		os.Args = append(os.Args, strings.Split(args, "\x1f")...)
	}
	main()
	os.Exit(0)
}

func runMain(t *testing.T, dir string, args ...string) (string, int) {
	t.Helper()
	c := exec.Command(os.Args[0], "-test.run=^TestHelperMain$")
	c.Dir = dir
	c.Env = append(os.Environ(), "TOFUINIT_MAIN_ARGS="+strings.Join(args, "\x1f"))
	out, err := c.CombinedOutput()

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode()
	}
	require.NoError(t, err)
	return string(out), 0
}

func TestMainNoArgsPrintsUsage(t *testing.T) {
	out, code := runMain(t, t.TempDir())

	assert.Equal(t, 1, code)
	assert.Contains(t, out, "Usage: tofuinit <module_name>")
}

func TestMainHelpFlagPrintsUsage(t *testing.T) {
	for _, flag := range []string{"-help", "--help"} {
		t.Run(flag, func(t *testing.T) {
			dir := t.TempDir()
			out, code := runMain(t, dir, flag, "ignored")

			assert.Equal(t, 1, code)
			assert.Contains(t, out, "Usage: tofuinit <module_name>")
			_, err := os.Stat(filepath.Join(dir, "ignored"))
			assert.ErrorIs(t, err, os.ErrNotExist, "--help must not create a module")
		})
	}
}

func TestMainCreatesModule(t *testing.T) {
	dir := t.TempDir()

	out, code := runMain(t, dir, "mymodule")

	require.Equal(t, 0, code, out)
	for _, f := range []string{".gitignore", "main.tf", "variables.tf", "versions.tf", "outputs.tf", "README.md", "tests/main.tftest.hcl", "docs/README.md", "examples/README.md"} {
		assert.FileExists(t, filepath.Join(dir, "mymodule", f))
	}
}

func TestMainExistingDirectoryFails(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "mymodule"), 0o755))

	out, code := runMain(t, dir, "mymodule")

	assert.Equal(t, 1, code)
	assert.Contains(t, out, "Failed to create directory mymodule")
}
