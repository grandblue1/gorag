package implementations

import (
	"strings"
	"unicode/utf8"
)

type TextSplitter struct {
	ChunkSize    int // Characters per chunk
	ChunkOverlap int // Overlap characters
}

func NewTextSplitter(chunkSize, chunkOverlap int) *TextSplitter {
	return &TextSplitter{
		ChunkSize:    chunkSize,
		ChunkOverlap: chunkOverlap,
	}
}

func (ts *TextSplitter) SplitText(text string) []string {
	if utf8.RuneCountInString(text) <= ts.ChunkSize {
		return []string{text}
	}

	var chunks []string
	runes := []rune(text)
	start := 0

	for start < len(runes) {
		end := start + ts.ChunkSize
		if end > len(runes) {
			end = len(runes)
		}

		// Try to split at sentence boundaries
		if end < len(runes) {
			// Find the nearest period, question mark, or newline
			for i := end; i > start+ts.ChunkSize/2; i-- {
				if runes[i] == '。' || runes[i] == '？' || runes[i] == '\n' || runes[i] == '.' {
					end = i + 1
					break
				}
			}
		}
		chunk := string(runes[start:end])
		chunks = append(chunks, strings.TrimSpace(chunk))

		// Calculate next start position with overlap (considering overlap)
		start = end - ts.ChunkOverlap
		if start < 0 {
			start = 0
		}
	}

	return chunks
}

func (ts *TextSplitter) SplitTextByParagraph(text string) []string {
	paragraphs := strings.Split(text, "\n\n")
	var chunks []string

	currentChunk := ""
	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}

		if utf8.RuneCountInString(currentChunk+para) <= ts.ChunkSize {
			if currentChunk != "" {
				currentChunk += "\n\n"
			}
			currentChunk += para
		} else {
			if currentChunk != "" {
				chunks = append(chunks, currentChunk)
			}
			// If single paragraph exceeds ChunkSize, split it further
			if utf8.RuneCountInString(para) > ts.ChunkSize {
				chunks = append(chunks, ts.SplitText(para)...)
			} else {
				currentChunk = para
			}
		}
	}
	if currentChunk != "" {
		chunks = append(chunks, currentChunk)
	}

	return chunks
}
