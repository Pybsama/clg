package cmd

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/hettiger/clg/cmd/output"
	"github.com/hettiger/clg/internal/changelog"
	"github.com/spf13/cobra"
)

type releaseCmdState struct {
	preview            bool
	marker             string
	timezone           string
	issueDisplayPrefix string
	issuePattern       string
}

func NewReleaseCmd(app *App) *cobra.Command {
	state := &releaseCmdState{}

	releaseCmd := &cobra.Command{
		Use:   "release [tag]",
		Short: "Add a new release to the changelog",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return addRelease(app, args, state, cmd.OutOrStdout())
		},
	}

	releaseCmd.Flags().StringVarP(
		&state.marker,
		"marker",
		"m",
		app.config.Marker,
		"insertion marker for new releases",
	)

	releaseCmd.Flags().StringVarP(
		&state.timezone,
		"timezone",
		"t",
		app.config.Timezone,
		"timezone",
	)

	releaseCmd.Flags().StringVarP(
		&state.issueDisplayPrefix,
		"issue-display-prefix",
		"p",
		app.config.Issue.DisplayPrefix,
		"issue display prefix",
	)

	releaseCmd.Flags().StringVarP(
		&state.issuePattern,
		"issue-pattern",
		"i",
		app.config.Issue.Pattern,
		"issue pattern",
	)

	releaseCmd.Flags().BoolVar(
		&state.preview,
		"preview",
		false,
		"print the updated CHANGELOG.md without writing it or removing entries",
	)

	return releaseCmd
}

func addRelease(app *App, args []string, state *releaseCmdState, out io.Writer) error {
	location, err := time.LoadLocation(state.timezone)
	if err != nil {
		return fmt.Errorf("invalid timezone %q: %w", state.timezone, err)
	}

	entryFiles, err := app.entryStore.UnreleasedEntryFiles()
	if err != nil {
		return err
	}

	if len(entryFiles) < 1 {
		if state.preview {
			return nil
		}

		return output.PrintSuccess("No changelog entries. Nothing to release.")
	}

	unreleasedEntries := make([]changelog.ChangelogEntry, len(entryFiles))
	for i, f := range entryFiles {
		unreleasedEntries[i] = f.Entry
	}

	release, err := changelog.NewRelease(
		args[0],
		unreleasedEntries,
		app.now().In(location),
		app.config.Groups,
		app.config.Types,
		state.issueDisplayPrefix,
		state.issuePattern,
	)
	if err != nil {
		return err
	}

	changelogFile := changelog.NewChangelogFile(app.rootDir, state.marker)
	if state.preview {
		preview, err := changelogFile.PreviewRelease(release)
		if err != nil {
			return err
		}

		_, err = io.WriteString(out, preview.Changelog)
		return err
	}

	markdown, err := changelogFile.AddRelease(release)
	if err != nil {
		return err
	}

	for _, f := range entryFiles {
		if err := os.Remove(f.Path); err != nil {
			return err
		}
	}

	return output.PrintSuccess(markdown)
}
