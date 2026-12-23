package main

import (
	"path/filepath"
	"strings"

	"github.com/ayuxsys/pkg/log"
)

type FFMPEGPreset int

const (
	FFMPEGSlowPreset FFMPEGPreset = iota + 1
	FFMPEGFastPreset
)

func (f FFMPEGPreset) String() string {
	switch f {
	case FFMPEGSlowPreset:
		return "slow"
	case FFMPEGFastPreset:
		return "fast"
	default:
		return "unknown"
	}
}

func FFMPEGPresetFromString(s string) FFMPEGPreset {
	switch s {
	case "slow":
		return FFMPEGSlowPreset
	case "fast":
		return FFMPEGFastPreset
	default:
		log.Err.Fatalf("invalid preset: %q. use slow or fast", s)
		return 0
	}
}

func (o output) assembleFFMPEGArgs(preset FFMPEGPreset) []string {
	subtitles := ffmpegEscapePath(o.subtitles)
	switch preset {
	case FFMPEGSlowPreset:
		return []string{
			"-loop", "1",
			"-i", o.image,
			"-i", o.audio,
			"-vf", "subtitles=" + subtitles,
			"-c:v", "libx264",
			"-tune", "stillimage",
			"-pix_fmt", "yuv420p",
			"-c:a", "aac",
			"-b:a", "192k",
			"-shortest",
			"-movflags", "+faststart",
			o.video,
		}
	case FFMPEGFastPreset:
		return []string{
			"-loop", "1",
			"-framerate", "30",
			"-i", o.image,
			"-i", o.audio,

			"-vf", "scale=1080:1920:force_original_aspect_ratio=decrease" +
				":flags=bilinear,pad=1080:1920:(ow-iw)/2:(oh-ih)/2:color=black,subtitles=" + subtitles,

			"-c:v", "libx264",
			"-preset", "ultrafast",
			"-tune", "stillimage",
			"-crf", "23",
			"-threads:v", "1",
			"-pix_fmt", "yuv420p",

			"-filter_threads", "1",
			"-filter_complex_threads", "1",

			"-c:a", "aac",
			"-b:a", "128k",
			"-ar", "44100",
			"-ac", "2",
			"-threads:a", "1",

			"-shortest",
			"-movflags", "+faststart",
			"-y",
			"-threads", "1",
			o.video,
		}
	default:
		log.Err.Panic("invalid ffmpeg present supplied", preset.String())
	}
	return nil
}

// ffmpegEscapePath converts a filesystem path into a format suitable for
// FFmpeg filter arguments. It normalizes path separators to forward slashes
// and escapes colons (e.g. Windows drive letters) to prevent FFmpeg's
// filter parser from interpreting them as option separators.
//
// https://ffmpeg.org/ffmpeg-filters.html
func ffmpegEscapePath(p string) string {
	return strings.ReplaceAll(filepath.ToSlash(p), ":", `\:`)
}
