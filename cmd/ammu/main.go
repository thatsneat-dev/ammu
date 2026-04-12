package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/thatsneat-dev/ammu/internal/process"
)

var version = "dev"

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	var opts process.Options

	cmd := &cobra.Command{
		Use:           "ammu [directory]",
		Short:         "Audio metadata management utility",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Long: `ammu processes a directory of audio files named with a numeric prefix
(e.g., 01_My_Song.flac), applies album metadata, optionally embeds cover art,
and optionally converts to a target format.`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			opts.InputDir = args[0]
			return process.Run(opts)
		},
	}

	f := cmd.Flags()
	f.StringVar(&opts.Artist, "artist", "", "track and album artist name (required)")
	f.StringVar(&opts.Album, "album", "", "album title (required)")
	f.StringVar(&opts.AlbumArtist, "album-artist", "", "album artist (defaults to --artist)")
	f.StringVar(&opts.Year, "year", "", "release year / date (required)")
	f.StringVar(&opts.Genre, "genre", "", "genre")
	f.StringVar(&opts.CoverPath, "cover", "", "path to album cover image")
	f.StringVar(&opts.Format, "format", "", "target audio format (e.g., mp3, m4a); omit to keep original")
	f.StringVar(&opts.OutputDir, "out", "", "output directory (required)")
	f.BoolVar(&opts.Force, "force", false, "overwrite existing output files")

	_ = cmd.MarkFlagRequired("artist")
	_ = cmd.MarkFlagRequired("album")
	_ = cmd.MarkFlagRequired("year")
	_ = cmd.MarkFlagRequired("out")

	return cmd
}
