//go:build !whisper

package whisper

import "context"

const Available = false

type Option func() error

func WithLanguage(string) Option { return func() error { return nil } }

func WithTranslate(bool) Option { return func() error { return nil } }

func Languages() []string { return nil }

func Transcribe(context.Context, string, string, ConfirmFunc, PullProgressFunc, ...Option) (string, error) {
	return "", ErrUnavailable
}
