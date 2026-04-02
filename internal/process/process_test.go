package process_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thatsneat-dev/ammu/internal/process"
)

func TestParseFilename(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		wantTrack int
		wantTitle string
		wantErr   bool
	}{
		{"standard two-digit prefix", "01_My_Song.flac", 1, "My Song", false},
		{"single digit", "1_Intro.mp3", 1, "Intro", false},
		{"three digit prefix", "100_Finale.wav", 100, "Finale", false},
		{"hyphen separator", "03-Cool_Track.m4a", 3, "Cool Track", false},
		{"multiple underscores", "05_The_Best_Song_Ever.ogg", 5, "The Best Song Ever", false},
		{"no prefix", "NoPrefixSong.mp3", 0, "", true},
		{"just number", "01.mp3", 0, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			track, err := process.ParseFilename(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantTrack, track.TrackNumber)
			assert.Equal(t, tt.wantTitle, track.Title)
		})
	}
}

func TestScanAndParse(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	// Create test files in non-sorted order.
	files := []string{
		"03_Third_Track.mp3",
		"01_First_Track.mp3",
		"02_Second_Track.mp3",
	}
	for _, f := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, f), []byte("fake"), 0o644))
	}

	// Create files that should be skipped.
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".DS_Store"), []byte("junk"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "cover.jpg"), []byte("img"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "subdir"), 0o755))

	tracks, err := process.ScanAndParse(dir)
	require.NoError(t, err)

	// Should only find 3 audio files, sorted by track number.
	require.Len(t, tracks, 3)
	assert.Equal(t, 1, tracks[0].TrackNumber)
	assert.Equal(t, "First Track", tracks[0].Title)
	assert.Equal(t, 2, tracks[1].TrackNumber)
	assert.Equal(t, "Second Track", tracks[1].Title)
	assert.Equal(t, 3, tracks[2].TrackNumber)
	assert.Equal(t, "Third Track", tracks[2].Title)
}

func TestScanAndParse_EmptyDir(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	tracks, err := process.ScanAndParse(dir)
	require.NoError(t, err)
	assert.Empty(t, tracks)
}

func TestParseFilename_TrackZero(t *testing.T) {
	t.Parallel()

	// Track 0 should parse but will be caught by validateTracks.
	track, err := process.ParseFilename("00_Intro.mp3")
	require.NoError(t, err)
	assert.Equal(t, 0, track.TrackNumber)
}

func TestParseFilename_EmptyTitle(t *testing.T) {
	t.Parallel()

	// Underscores-only title normalizes to empty.
	_, err := process.ParseFilename("01___.mp3")
	// The regex captures "___" then normalizes to "   " then trims to "".
	// ParseFilename itself doesn't reject empty titles — validateTracks does.
	// But let's verify it at least parses.
	require.NoError(t, err)
}

func TestScanAndParse_SkipsNonAudioFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "01_Song.mp3"), []byte("audio"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "02_Notes.txt"), []byte("text"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "03_Image.jpg"), []byte("img"), 0o644))

	tracks, err := process.ScanAndParse(dir)
	require.NoError(t, err)
	require.Len(t, tracks, 1)
	assert.Equal(t, "Song", tracks[0].Title)
}

func TestScanAndParse_DuplicateTrackNumbers(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "01_First.mp3"), []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "01_Duplicate.flac"), []byte("b"), 0o644))

	tracks, err := process.ScanAndParse(dir)
	require.NoError(t, err)
	// ScanAndParse parses fine; validateTracks catches duplicates.
	assert.Len(t, tracks, 2)
}
