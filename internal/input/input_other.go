//go:build !linux

package input

import (
	"context"
	"errors"
	"io"
	"log/slog"
)

// Reader is a no-op on non-Linux platforms; use touch or a keyboard in the UI.
type Reader struct{}

func NewReader(_ []string, _ map[string]string, _ bool, _ func(string), _ *slog.Logger) *Reader {
	return &Reader{}
}
func (r *Reader) Start() {}
func (r *Reader) Stop()  {}

func DefaultMapping() map[string]string             { return map[string]string{} }
func LoadMapping(string) (map[string]string, error) { return map[string]string{}, nil }
func Probe(context.Context, io.Writer) error {
	return errors.New("input probe is only supported on Linux")
}
