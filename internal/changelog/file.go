package changelog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/renameio/v2/maybe"
)

type ChangelogFile struct {
	Path   string
	Marker string
}

func NewChangelogFile(dir string, marker string) ChangelogFile {
	return ChangelogFile{
		Path:   filepath.Join(dir, "CHANGELOG.md"),
		Marker: marker,
	}
}

type ReleasePreview struct {
	Markdown  string
	Changelog string
}

func (f ChangelogFile) PreviewRelease(release Markdownable) (ReleasePreview, error) {
	log, err := f.Read()
	if err != nil {
		return ReleasePreview{}, err
	}

	if f.Marker != "" && !strings.Contains(log, f.Marker) {
		return ReleasePreview{}, fmt.Errorf(`Marker "%s" is missing in CHANGELOG.md`, f.Marker)
	}

	md, err := release.Markdown()
	if err != nil {
		return ReleasePreview{}, err
	}

	if f.Marker == "" {
		log = md + "\n\n\n" + log
	} else {
		log = strings.Replace(log, f.Marker, f.Marker+"\n\n"+md+"\n", 1)
	}

	return ReleasePreview{Markdown: md, Changelog: strings.TrimSpace(log) + "\n"}, nil
}

func (f ChangelogFile) AddRelease(release Markdownable) (string, error) {
	preview, err := f.PreviewRelease(release)
	if err != nil {
		return "", err
	}

	return preview.Markdown, f.Write(preview.Changelog)
}

func (f ChangelogFile) Read() (string, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func (f ChangelogFile) Write(log string) error {
	return maybe.WriteFile(f.Path, []byte(log), 0644)
}
