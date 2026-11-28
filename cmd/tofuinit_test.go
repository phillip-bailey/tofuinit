package cmd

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

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

func TestCreateFile(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, CreateFile(dir, "test.txt", "hello"))
	assert.Equal(t, "hello", readFile(t, filepath.Join(dir, "test.txt")))
}

func TestCreateFileTruncatesExistingContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	require.NoError(t, os.WriteFile(path, []byte("much longer old content"), 0o644))

	require.NoError(t, CreateFile(dir, "test.txt", "new"))
	assert.Equal(t, "new", readFile(t, path))
}

func TestCreateFileMissingDirectory(t *testing.T) {
	err := CreateFile(filepath.Join(t.TempDir(), "does-not-exist"), "test.txt", "x")
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestCreateDirectoryAndFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	const module = "mymodule"

	CreateDirectoryAndFiles(module)

	for _, dir := range Directories {
		info, err := os.Stat(filepath.Join(module, dir))
		require.NoError(t, err, "directory %s", dir)
		assert.True(t, info.IsDir(), "%s should be a directory", dir)
	}

	for _, file := range []string{"main.tf", "variables.tf", "outputs.tf"} {
		assert.Equal(t, generatedHeader, readFile(t, filepath.Join(module, file)), "file %s", file)
	}

	versions := readFile(t, filepath.Join(module, "versions.tf"))
	assert.True(t, strings.HasPrefix(versions, generatedHeader+"\n"))
	assert.Contains(t, versions, "terraform {")
	assert.Contains(t, versions, `required_version = ">= 1.6.0"`)
	assert.Contains(t, versions, "required_providers {")

	test := readFile(t, filepath.Join(module, "tests", "main.tftest.hcl"))
	assert.True(t, strings.HasPrefix(test, generatedHeader+"\n"))
	assert.Contains(t, test, `run "plan" {`)
	assert.Contains(t, test, "command = plan")

	gitignore := readFile(t, filepath.Join(module, ".gitignore"))
	assert.True(t, strings.HasPrefix(gitignore, generatedHeader+"\n"))
	gitignoreLines := strings.Split(gitignore, "\n")
	for _, pattern := range []string{".terraform/", "*.tfstate", "*.tfstate.*", "crash.log", "*.tfvars", ".terraform.lock.hcl"} {
		assert.Contains(t, gitignoreLines, pattern, ".gitignore should ignore %s", pattern)
	}

	assert.Equal(t,
		"# Project: mymodule\n\nThis project is located in the mymodule directory.\n",
		readFile(t, filepath.Join(module, "README.md")))
	assert.Equal(t, "# Docs: mymodule\n\n", readFile(t, filepath.Join(module, "docs", "README.md")))
	assert.Equal(t, "# Examples: mymodule\n\n", readFile(t, filepath.Join(module, "examples", "README.md")))
}

func TestCreateDirectoryAndFilesCreatesNothingElse(t *testing.T) {
	t.Chdir(t.TempDir())
	CreateDirectoryAndFiles("m")

	var got []string
	err := filepath.WalkDir("m", func(path string, _ os.DirEntry, err error) error {
		got = append(got, filepath.ToSlash(path))
		return err
	})
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{
		"m",
		"m/.gitignore",
		"m/README.md",
		"m/main.tf",
		"m/outputs.tf",
		"m/variables.tf",
		"m/versions.tf",
		"m/docs",
		"m/docs/README.md",
		"m/examples",
		"m/examples/README.md",
		"m/tests",
		"m/tests/main.tftest.hcl",
	}, got)
}

func TestContentForDefaultsToHeader(t *testing.T) {
	assert.Equal(t, generatedHeader, contentFor("main.tf"))
	assert.Equal(t, versionsTF, contentFor("versions.tf"))
	assert.Equal(t, mainTftestHCL, contentFor("main.tftest.hcl"))
}

// Checks the generated module with the real OpenTofu CLI. It needs no network
// access, because the module declares no providers. Skipped if tofu is not installed.
func TestGeneratedModuleWithOpenTofu(t *testing.T) {
	tofu, err := exec.LookPath("tofu")
	if err != nil {
		t.Skip("tofu not found in PATH")
	}
	t.Chdir(t.TempDir())
	CreateDirectoryAndFiles("mod")

	for _, args := range [][]string{
		{"fmt", "-check", "-recursive"},
		{"init", "-input=false", "-backend=false"},
		{"validate"},
		{"test"},
	} {
		c := exec.Command(tofu, append(args, "-no-color")...)
		c.Dir = "mod"
		c.Env = append(os.Environ(), "TF_IN_AUTOMATION=1", "TF_CLI_CONFIG_FILE=")
		out, err := c.CombinedOutput()
		require.NoError(t, err, "tofu %s failed:\n%s", strings.Join(args, " "), out)
		if args[0] == "test" {
			assert.Contains(t, string(out), "1 passed, 0 failed")
		}
	}
}

func TestCreateReadmeFromTemplate(t *testing.T) {
	tests := []struct {
		template  string
		subFolder string
		want      string
	}{
		{"main_readme.md", "", "# Project: mod\n\nThis project is located in the mod directory.\n"},
		{"docs_readme.md", "docs", "# Docs: mod\n\n"},
		{"examples_readme.md", "examples", "# Examples: mod\n\n"},
	}

	for _, tt := range tests {
		t.Run(tt.template, func(t *testing.T) {
			t.Chdir(t.TempDir())
			require.NoError(t, os.MkdirAll(filepath.Join("mod", tt.subFolder), 0o755))

			require.NoError(t, CreateReadmeFromTemplate("mod", tt.subFolder, tt.template))
			assert.Equal(t, tt.want, readFile(t, filepath.Join("mod", tt.subFolder, "README.md")))
		})
	}
}

func TestCreateReadmeFromTemplateUnknownTemplate(t *testing.T) {
	err := CreateReadmeFromTemplate(t.TempDir(), "", "nope.md")
	assert.ErrorContains(t, err, "Failed to read embedded template")
}

func TestCreateReadmeFromTemplateMissingSubFolder(t *testing.T) {
	err := CreateReadmeFromTemplate(t.TempDir(), "missing", "docs_readme.md")
	assert.ErrorContains(t, err, "Failed to create README.md")
}

func TestCheckErrorNilDoesNotExit(t *testing.T) {
	CheckError("should not exit", nil)
}

// The failure paths call log.Fatalf, so they are exercised in a child process.
// When TOFUINIT_HELPER_DIR is set, this test runs CreateDirectoryAndFiles and lets it exit.
func TestHelperCreateDirectoryAndFiles(t *testing.T) {
	dir := os.Getenv("TOFUINIT_HELPER_DIR")
	if dir == "" {
		t.Skip("helper process only")
	}
	CreateDirectoryAndFiles(dir)
	os.Exit(0)
}

func runCreateInChildProcess(t *testing.T, dir string) (string, error) {
	t.Helper()
	c := exec.Command(os.Args[0], "-test.run=^TestHelperCreateDirectoryAndFiles$")
	c.Env = append(os.Environ(), "TOFUINIT_HELPER_DIR="+dir)
	out, err := c.CombinedOutput()
	return string(out), err
}

func TestCreateDirectoryAndFilesRefusesExistingDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "existing")
	require.NoError(t, os.Mkdir(dir, 0o755))
	mainTF := filepath.Join(dir, "main.tf")
	require.NoError(t, os.WriteFile(mainTF, []byte("keep me"), 0o644))

	out, err := runCreateInChildProcess(t, dir)

	var exitErr *exec.ExitError
	require.True(t, errors.As(err, &exitErr), "expected non-zero exit, got %v\n%s", err, out)
	assert.Equal(t, 1, exitErr.ExitCode())
	assert.Contains(t, out, "Failed to create directory")
	assert.Equal(t, "keep me", readFile(t, mainTF), "existing files must not be overwritten")
}

func TestCreateDirectoryAndFilesMissingParent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "no", "such", "parent")

	out, err := runCreateInChildProcess(t, dir)

	var exitErr *exec.ExitError
	require.True(t, errors.As(err, &exitErr), "expected non-zero exit, got %v\n%s", err, out)
	assert.True(t, strings.Contains(out, "Failed to create directory"), out)
	_, statErr := os.Stat(dir)
	assert.ErrorIs(t, statErr, os.ErrNotExist)
}
