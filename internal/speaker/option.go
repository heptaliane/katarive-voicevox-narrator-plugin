package speaker

import (
	pb "github.com/heptaliane/katarive-go-sdk/gen/pb/plugin/v1"
)

const DEFAULT_SPEAKER_ID int = 3 // ずんだもん (ノーマル)
const DEFAULT_PAUSE_LENGTH float32 = 0.5

type NarrateOptions struct {
	SpeakerId   int
	PauseLength float32
	Encoding    pb.AudioEncoding
}

type NarrateOption func(opt *NarrateOptions)

func WithSpeakerId(speakerId int) NarrateOption {
	return func(opt *NarrateOptions) {
		opt.SpeakerId = speakerId
	}
}
func WithEncoding(encoding pb.AudioEncoding) NarrateOption {
	return func(opt *NarrateOptions) {
		opt.Encoding = encoding
	}
}
func WithPauseLength(length float32) NarrateOption {
	return func(opt *NarrateOptions) {
		opt.PauseLength = length
	}
}

func newNarrateOptions() *NarrateOptions {
	return &NarrateOptions{
		SpeakerId:   DEFAULT_SPEAKER_ID,
		PauseLength: DEFAULT_PAUSE_LENGTH,
	}
}
