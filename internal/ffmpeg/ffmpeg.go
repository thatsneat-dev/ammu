// Package ffmpeg builds and executes ffmpeg commands for audio processing.
package ffmpeg

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Metadata holds the tag values to embed in the output file.
type Metadata struct {
	Title       string
	Artist      string
	Album       string
	AlbumArtist string
	Track       string
	Date        string
	Genre       string
}

// Job describes a single file processing operation.
type Job struct {
	InputPath  string
	OutputPath string
	Meta       Metadata
	CoverPath  string
	Convert    bool
	TargetExt  string
}

// codecForExt returns the ffmpeg audio codec name for a given extension.
func codecForExt(ext string) string {
	switch strings.ToLower(ext) {
	case "mp3":
		return "libmp3lame"
	case "m4a", "aac":
		return "aac"
	case "flac":
		return "flac"
	default:
		return "copy"
	}
}

// Process runs a single-pass ffmpeg command to apply metadata, optionally embed
// cover art, and optionally convert format.
func Process(job Job) error {
	args := BuildArgs(job)

	tmpPath := job.OutputPath + ".tmp" + filepath.Ext(job.OutputPath)

	finalArgs := make([]string, len(args))
	copy(finalArgs, args)
	// Replace the output path with the temp path.
	finalArgs[len(finalArgs)-1] = tmpPath

	cmd := exec.Command("ffmpeg", finalArgs...)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		// Clean up partial temp file on failure.
		os.Remove(tmpPath)
		return fmt.Errorf("ffmpeg: %w", err)
	}

	if err := os.Rename(tmpPath, job.OutputPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("renaming temp file: %w", err)
	}

	return nil
}

// BuildArgs constructs the ffmpeg argument list for a job.
func BuildArgs(job Job) []string {
	args := []string{"-nostdin", "-y", "-i", job.InputPath}

	hasCover := job.CoverPath != ""
	if hasCover {
		args = append(args, "-i", job.CoverPath)
	}

	// Clear inherited metadata and chapters.
	args = append(args, "-map_metadata", "-1", "-map_chapters", "-1")

	// Map streams explicitly.
	args = append(args, "-map", "0:a:0")
	if hasCover {
		args = append(args, "-map", "1:v:0")
	}

	// Audio codec.
	if job.Convert {
		codec := codecForExt(job.TargetExt)
		args = append(args, "-c:a", codec)
		// Sensible defaults for lossy codecs.
		switch strings.ToLower(job.TargetExt) {
		case "mp3":
			args = append(args, "-q:a", "2")
		case "m4a", "aac":
			args = append(args, "-b:a", "256k")
		}
	} else {
		args = append(args, "-c:a", "copy")
	}

	// Cover art codec + disposition.
	if hasCover {
		args = append(args, "-c:v", "copy")
		ext := strings.ToLower(job.TargetExt)
		if ext == "m4a" || ext == "aac" || ext == "alac" {
			args = append(args, "-disposition:v", "attached_pic")
		}
	}

	// ID3v2 version for MP3 (Apple Music compatibility).
	if strings.ToLower(job.TargetExt) == "mp3" {
		args = append(args, "-id3v2_version", "3")
	}

	// Global metadata.
	args = appendMeta(args, "title", job.Meta.Title)
	args = appendMeta(args, "artist", job.Meta.Artist)
	args = appendMeta(args, "album", job.Meta.Album)
	args = appendMeta(args, "album_artist", job.Meta.AlbumArtist)
	args = appendMeta(args, "track", job.Meta.Track)
	args = appendMeta(args, "date", job.Meta.Date)
	args = appendMeta(args, "genre", job.Meta.Genre)

	// Cover art stream metadata.
	if hasCover {
		ext := strings.ToLower(job.TargetExt)
		if ext == "mp3" {
			args = append(args, "-metadata:s:v", "title=Album cover")
			args = append(args, "-metadata:s:v", "comment=Cover (front)")
		}
	}

	args = append(args, job.OutputPath)
	return args
}

func appendMeta(args []string, key, value string) []string {
	if value == "" {
		return args
	}
	return append(args, "-metadata", key+"="+value)
}
