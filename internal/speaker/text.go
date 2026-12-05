package speaker

import (
	"iter"
	"strings"
	"unicode/utf8"
)

type TextChunker interface {
	Chunk(text string) iter.Seq[string]
}

type DelimiterTextChunker struct {
	Delimiter string
}

func (c *DelimiterTextChunker) Chunk(text string) iter.Seq[string] {
	lines := strings.Split(text, c.Delimiter)
	return func(yield func(string) bool) {
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if !yield(trimmed) {
				return
			}
		}
	}
}

// Ensure TextChunker implementation
var _ TextChunker = new(DelimiterTextChunker)

type RecursiveTextChunker struct {
	trigger TextChunkTrigger
	inner   TextChunker
	next    *RecursiveTextChunker
}

func (c *RecursiveTextChunker) Chunk(text string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for ip := range c.inner.Chunk(text) {
			if c.trigger.ShouldChunk(ip) && c.next != nil {
				for np := range c.next.Chunk(ip) {
					if !yield(np) {
						return
					}
				}
			} else {
				if !yield(ip) {
					return
				}
			}
		}
	}
}

// Ensure TextChunker implementation
var _ TextChunker = new(RecursiveTextChunker)

func NewRecursiveTextChunker(
	trigger TextChunkTrigger,
	chunkers []TextChunker,
) *RecursiveTextChunker {
	var rc *RecursiveTextChunker
	for i := len(chunkers) - 1; i >= 0; i -= 1 {
		rc = &RecursiveTextChunker{
			trigger: trigger,
			inner:   chunkers[i],
			next:    rc,
		}
	}
	return rc
}

type AccumulatingTextChunker struct {
	inner     TextChunker
	trigger   TextChunkTrigger
	delimiter string
}

func (c *AccumulatingTextChunker) Chunk(text string) iter.Seq[string] {
	return func(yield func(string) bool) {
		var buf string

		for p := range c.inner.Chunk(text) {
			if buf == "" {
				buf = p
				continue
			}

			next := buf + c.delimiter + p
			if c.trigger.ShouldChunk(next) {
				if !yield(buf) {
					return
				}

				buf = p
			} else {
				buf = next
			}
		}

		if buf != "" {
			if !yield(buf) {
				return
			}
		}
	}
}

// Ensure TextChunker implementation
var _ TextChunker = new(AccumulatingTextChunker)

func NewAccumulatingTextChunker(
	trigger TextChunkTrigger,
	chunker TextChunker,
	delimiter string,
) *AccumulatingTextChunker {
	return &AccumulatingTextChunker{
		trigger:   trigger,
		inner:     chunker,
		delimiter: delimiter,
	}
}

// Helpers
type TextChunkTrigger interface {
	ShouldChunk(text string) bool
}

type RuneCountTextChunkTrigger struct {
	Threshold int
}

func (t *RuneCountTextChunkTrigger) ShouldChunk(text string) bool {
	return utf8.RuneCountInString(text) >= t.Threshold
}
