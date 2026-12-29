package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hettiger/clg/cmd"
	"github.com/hettiger/clg/internal/changelog"
	"github.com/hettiger/clg/internal/config"
	"github.com/hettiger/clg/internal/testdata"
	"github.com/stretchr/testify/require"
)

func runRelease(t *testing.T, root string, args ...string) (string, error) {
	t.Helper()
	cfg := config.Config{Marker: "<!-- CLG -->", Timezone: "UTC", Types: testdata.Types()}
	now := func() time.Time { return time.Date(2026, 1, 2, 0, 30, 0, 0, time.UTC) }
	store := changelog.NewEntryStore(root, nil, cfg.Groups, cfg.Types)
	app := cmd.NewApp(cfg, now, root, store, changelog.NewGitService(root))

	var out bytes.Buffer
	command := cmd.NewReleaseCmd(app)
	command.SetArgs(args)
	command.SetOut(&out)
	command.SilenceErrors = true
	command.SilenceUsage = true
	err := command.Execute()

	return out.String(), err
}

func writeEntry(t *testing.T, root string) (string, []byte) {
	t.Helper()
	dir := filepath.Join(root, "changelogs", "unreleased")
	require.NoError(t, os.MkdirAll(dir, 0755))
	entry := filepath.Join(dir, "added-example.yml")
	data := []byte("type: added\ntitle: New feature\nbranch: example\n")
	require.NoError(t, os.WriteFile(entry, data, 0644))
	return entry, data
}

func TestReleasePreview(t *testing.T) {
	for _, marker := range []string{"<!-- CLG -->", ""} {
		t.Run("marker="+marker, func(t *testing.T) {
			root := t.TempDir()
			log := filepath.Join(root, "CHANGELOG.md")
			before := []byte("# Changes\n\n" + marker + "\n\n## Previous\n")
			require.NoError(t, os.WriteFile(log, before, 0644))
			entry, data := writeEntry(t, root)

			args := []string{"v1", "--marker", marker, "--timezone", "America/New_York"}
			preview, err := runRelease(t, root, append(args, "--preview")...)
			require.NoError(t, err)
			require.Contains(t, preview, "## [v1] - 2026-01-01")
			require.Contains(t, preview, "- New feature")
			got, err := os.ReadFile(entry)
			require.NoError(t, err)
			require.Equal(t, data, got)
			got, err = os.ReadFile(log)
			require.NoError(t, err)
			require.Equal(t, before, got)

			_, err = runRelease(t, root, args...)
			require.NoError(t, err)
			got, err = os.ReadFile(log)
			require.NoError(t, err)
			require.Equal(t, string(got), preview)
			require.NoFileExists(t, entry)
		})
	}
}

func TestReleasePreviewMissingMarker(t *testing.T) {
	root := t.TempDir()
	entry, _ := writeEntry(t, root)
	log := filepath.Join(root, "CHANGELOG.md")
	before := []byte("# Changes\n")
	require.NoError(t, os.WriteFile(log, before, 0644))

	preview, err := runRelease(t, root, "v1", "--preview")
	require.ErrorContains(t, err, "missing in CHANGELOG.md")
	require.Empty(t, preview)
	require.FileExists(t, entry)
	got, err := os.ReadFile(log)
	require.NoError(t, err)
	require.Equal(t, before, got)
}

func TestReleasePreviewWithoutEntries(t *testing.T) {
	root := t.TempDir()
	preview, err := runRelease(t, root, "v1", "--preview")
	require.NoError(t, err)
	require.Empty(t, preview)
	require.NoDirExists(t, filepath.Join(root, "changelogs"))
}
