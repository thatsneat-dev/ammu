// Package process scans, parses, validates, and orchestrates audio file processing.
package process

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/thatsneat-dev/ammu/internal/ffmpeg"
)

// Options holds all CLI-provided configuration.
type Options struct {
	InputDir    string
	OutputDir   string
	Artist      string
	Album       string
	AlbumArtist string
	Year        string
	Genre       string
	CoverPath   string
	Format      string
	Force       bool
}

// Track represents a parsed audio file ready for processing.
type Track struct {
	// SourcePath is the full path to the original file.
	SourcePath string
	// TrackNumber parsed from the filename prefix.
	TrackNumber int
	// Title derived from the filename (underscores replaced with spaces).
	Title string
	// OriginalExt is the file extension without the dot (e.g., "flac").
	OriginalExt string
}

var (
	// prefixRe matches filenames like "01_Track_Name.ext" or "100_Intro.flac".
	prefixRe = regexp.MustCompile(`^(\d+)[_\-\s]+(.+)$`)

	// audioExts is the set of recognized audio file extensions.
	audioExts = map[string]bool{
		"mp3":  true,
		"m4a":  true,
		"flac": true,
		"ogg":  true,
		"wav":  true,
		"aac":  true,
		"aiff": true,
		"wma":  true,
		"opus": true,
		"alac": true,
	}
)

// validFormats is the set of allowed values for --format.
var validFormats = map[string]bool{
	"":     true,
	"mp3":  true,
	"m4a":  true,
	"flac": true,
}

// validCoverExts is the set of allowed cover image extensions.
var validCoverExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
}

// normalizeFormat lowercases, trims whitespace, and strips a leading dot.
func normalizeFormat(f string) string {
	f = strings.ToLower(strings.TrimSpace(f))
	f = strings.TrimPrefix(f, ".")
	return f
}

// Run executes the full processing pipeline.
func Run(opts Options) error {
	opts.Format = normalizeFormat(opts.Format)

	if !validFormats[opts.Format] {
		return fmt.Errorf("unsupported format %q: must be one of mp3, m4a, flac (or omit to keep original)", opts.Format)
	}

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("ffmpeg not found in PATH: %w", err)
	}

	if opts.AlbumArtist == "" {
		opts.AlbumArtist = opts.Artist
	}

	if opts.CoverPath != "" {
		if _, err := os.Stat(opts.CoverPath); err != nil {
			return fmt.Errorf("cover file not found: %w", err)
		}
		ext := strings.ToLower(filepath.Ext(opts.CoverPath))
		if !validCoverExts[ext] {
			return fmt.Errorf("unsupported cover image extension %q: must be .jpg, .jpeg, or .png", ext)
		}
	}

	tracks, err := ScanAndParse(opts.InputDir)
	if err != nil {
		return fmt.Errorf("scanning input directory: %w", err)
	}

	if len(tracks) == 0 {
		return fmt.Errorf("no audio files found in %s", opts.InputDir)
	}

	if err := validateTracks(tracks); err != nil {
		return err
	}

	if err := detectCollisions(tracks, opts.Format); err != nil {
		return err
	}

	if err := os.MkdirAll(opts.OutputDir, 0o755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	totalTracks := len(tracks)

	for _, t := range tracks {
		outputExt := t.OriginalExt
		if opts.Format != "" {
			outputExt = opts.Format
		}

		outputName := t.Title + "." + outputExt
		outputPath := filepath.Join(opts.OutputDir, outputName)

		if _, err := os.Stat(outputPath); err == nil {
			if !opts.Force {
				return fmt.Errorf("output file already exists: %s (use --force to overwrite)", outputPath)
			}
		}

		meta := ffmpeg.Metadata{
			Title:       t.Title,
			Artist:      opts.Artist,
			Album:       opts.Album,
			AlbumArtist: opts.AlbumArtist,
			Track:       fmt.Sprintf("%d/%d", t.TrackNumber, totalTracks),
			Date:        opts.Year,
			Genre:       opts.Genre,
		}

		needsConvert := opts.Format != "" && opts.Format != strings.ToLower(t.OriginalExt)

		fmt.Printf("[%d/%d] %s", t.TrackNumber, totalTracks, t.Title)
		if needsConvert {
			fmt.Printf(" (%s → %s)", t.OriginalExt, opts.Format)
		}
		fmt.Println()

		err := ffmpeg.Process(ffmpeg.Job{
			InputPath:  t.SourcePath,
			OutputPath: outputPath,
			Meta:       meta,
			CoverPath:  opts.CoverPath,
			Convert:    needsConvert,
			TargetExt:  outputExt,
		})
		if err != nil {
			return fmt.Errorf("processing track %d (%s): %w", t.TrackNumber, t.Title, err)
		}
	}

	fmt.Printf("\nDone! %d tracks written to %s\n", totalTracks, opts.OutputDir)
	return nil
}

// ScanAndParse reads a directory, filters audio files, parses track info from
// filenames, and returns them sorted by track number.
func ScanAndParse(dir string) ([]Track, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory: %w", err)
	}

	var tracks []Track
	for _, e := range entries {
		if e.IsDir() {
			continue
		}

		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}

		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		if !audioExts[ext] {
			continue
		}

		t, err := ParseFilename(name)
		if err != nil {
			return nil, fmt.Errorf("parsing %q: %w", name, err)
		}

		t.SourcePath = filepath.Join(dir, name)
		t.OriginalExt = ext
		tracks = append(tracks, t)
	}

	sort.Slice(tracks, func(i, j int) bool {
		return tracks[i].TrackNumber < tracks[j].TrackNumber
	})

	return tracks, nil
}

// ParseFilename extracts track number and title from a filename like "01_My_Song.flac".
func ParseFilename(name string) (Track, error) {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	matches := prefixRe.FindStringSubmatch(base)
	if matches == nil {
		return Track{}, fmt.Errorf("filename %q does not match expected pattern (e.g., 01_Track_Name.mp3)", name)
	}

	num, err := strconv.Atoi(matches[1])
	if err != nil {
		return Track{}, fmt.Errorf("parsing track number from %q: %w", name, err)
	}

	title := strings.TrimSpace(strings.ReplaceAll(matches[2], "_", " "))

	return Track{
		TrackNumber: num,
		Title:       title,
	}, nil
}

// validateTracks checks that all track numbers are positive, non-duplicate,
// and that titles are non-empty.
func validateTracks(tracks []Track) error {
	seen := make(map[int]bool, len(tracks))
	for _, t := range tracks {
		if t.TrackNumber <= 0 {
			return fmt.Errorf("invalid track number %d for %q: must be greater than 0", t.TrackNumber, t.SourcePath)
		}
		if strings.TrimSpace(t.Title) == "" {
			return fmt.Errorf("track %d has an empty title", t.TrackNumber)
		}
		if seen[t.TrackNumber] {
			return fmt.Errorf("duplicate track number %d", t.TrackNumber)
		}
		seen[t.TrackNumber] = true
	}
	return nil
}

// detectCollisions checks if any tracks would produce the same output filename.
func detectCollisions(tracks []Track, format string) error {
	seen := make(map[string]int, len(tracks))
	for _, t := range tracks {
		ext := t.OriginalExt
		if format != "" {
			ext = format
		}
		outName := strings.ToLower(t.Title + "." + ext)
		if prev, ok := seen[outName]; ok {
			return fmt.Errorf(
				"filename collision: tracks %d and %d both produce %q",
				prev, t.TrackNumber, t.Title+"."+ext,
			)
		}
		seen[outName] = t.TrackNumber
	}
	return nil
}
