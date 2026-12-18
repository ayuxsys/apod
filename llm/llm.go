package llm

import (
	"fmt"

	"github.com/ayuxsys/pkg/log"
)

type Model interface {
	name() string // internal (used for debugging)

	// TextToSpeech converts text to audio
	TextToSpeech(text string) (audio []byte, err error)

	// SpeechToSubtitles converts audio to subtitles
	SpeechToSubtitles(audio []byte) (text string, err error)
}

type TranscribeOutput struct {
	Audio     []byte
	Subtitles string
}

// Transcribe transcribes text to audio and then to subtitles
func Transcribe(m Model, text string) (TranscribeOutput, error) {
	log.Info.Printf("converting text to audio, text=%q", text)
	audio, err := m.TextToSpeech(text)
	if err != nil {
		return TranscribeOutput{}, fmt.Errorf("'Model.TextToSpeech' mode=%q: %v", m.name(), err)
	}

	log.Info.Printf("converting audio to subtitles, audio_size=%d", len(audio))
	subtitles, err := m.SpeechToSubtitles(audio)
	if err != nil {
		return TranscribeOutput{}, fmt.Errorf("'Model.SpeechToSubtitles' model=%q: %v", m.name(), err)
	}

	return TranscribeOutput{Audio: audio, Subtitles: subtitles}, nil
}
