package ffmpeg_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/thatsneat-dev/ammu/internal/ffmpeg"
)

func TestBuildArgs_CopyNoConvert(t *testing.T) {
	t.Parallel()

	args := ffmpeg.BuildArgs(ffmpeg.Job{
		InputPath:  "/in/01_Song.mp3",
		OutputPath: "/out/Song.mp3",
		Meta: ffmpeg.Metadata{
			Title:       "Song",
			Artist:      "Artist",
			Album:       "Album",
			AlbumArtist: "Artist",
			Track:       "1/5",
			Date:        "2024",
			Genre:       "Rock",
		},
		Convert:   false,
		TargetExt: "mp3",
	})

	assert.Contains(t, args, "-c:a")
	// Should copy audio when not converting.
	for i, a := range args {
		if a == "-c:a" {
			assert.Equal(t, "copy", args[i+1])
		}
	}
	assert.Contains(t, args, "-id3v2_version")
}

func TestBuildArgs_ConvertWithCover(t *testing.T) {
	t.Parallel()

	args := ffmpeg.BuildArgs(ffmpeg.Job{
		InputPath:  "/in/01_Song.flac",
		OutputPath: "/out/Song.m4a",
		Meta: ffmpeg.Metadata{
			Title:  "Song",
			Artist: "Artist",
			Album:  "Album",
		},
		CoverPath: "/cover.jpg",
		Convert:   true,
		TargetExt: "m4a",
	})

	// Should have two inputs.
	inputCount := 0
	for _, a := range args {
		if a == "-i" {
			inputCount++
		}
	}
	assert.Equal(t, 2, inputCount)

	// Should map audio and video streams.
	assert.Contains(t, args, "0:a:0")
	assert.Contains(t, args, "1:v:0")

	// Should use aac codec for m4a.
	for i, a := range args {
		if a == "-c:a" {
			assert.Equal(t, "aac", args[i+1])
		}
	}

	// Should set attached_pic disposition for m4a.
	assert.Contains(t, args, "attached_pic")
}

func TestBuildArgs_MP3CoverMetadata(t *testing.T) {
	t.Parallel()

	args := ffmpeg.BuildArgs(ffmpeg.Job{
		InputPath:  "/in/01_Song.flac",
		OutputPath: "/out/Song.mp3",
		Meta: ffmpeg.Metadata{
			Title:  "Song",
			Artist: "Artist",
		},
		CoverPath: "/cover.jpg",
		Convert:   true,
		TargetExt: "mp3",
	})

	// MP3 cover art needs stream metadata for APIC frame.
	assert.Contains(t, args, "comment=Cover (front)")
	assert.Contains(t, args, "title=Album cover")
}

func TestBuildArgs_EmptyGenreOmitted(t *testing.T) {
	t.Parallel()

	args := ffmpeg.BuildArgs(ffmpeg.Job{
		InputPath:  "/in/01_Song.mp3",
		OutputPath: "/out/Song.mp3",
		Meta: ffmpeg.Metadata{
			Title:  "Song",
			Artist: "Artist",
			Genre:  "",
		},
		TargetExt: "mp3",
	})

	// Empty genre should not appear in args.
	for _, a := range args {
		assert.NotEqual(t, "genre=", a)
	}
}

func TestBuildArgs_NostdinAndMetadataClearing(t *testing.T) {
	t.Parallel()

	args := ffmpeg.BuildArgs(ffmpeg.Job{
		InputPath:  "/in/01_Song.mp3",
		OutputPath: "/out/Song.mp3",
		Meta:       ffmpeg.Metadata{Title: "Song"},
		TargetExt:  "mp3",
	})

	// First arg should be -nostdin.
	assert.Equal(t, "-nostdin", args[0])

	// Should clear inherited metadata and chapters.
	assert.Contains(t, args, "-map_metadata")
	assert.Contains(t, args, "-map_chapters")
}

func TestBuildArgs_FlacConvert(t *testing.T) {
	t.Parallel()

	args := ffmpeg.BuildArgs(ffmpeg.Job{
		InputPath:  "/in/01_Song.wav",
		OutputPath: "/out/Song.flac",
		Meta:       ffmpeg.Metadata{Title: "Song"},
		Convert:    true,
		TargetExt:  "flac",
	})

	for i, a := range args {
		if a == "-c:a" {
			assert.Equal(t, "flac", args[i+1])
		}
	}

	// FLAC should not have id3v2_version or attached_pic.
	assert.NotContains(t, args, "-id3v2_version")
}
