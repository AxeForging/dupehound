package services

import (
	"runtime"
	"strings"

	"github.com/AxeForging/dupehound/domain"
)

// BuildTokenizedFile is a test helper that tokenizes a source file without
// applying any inline-ignore rules.
func BuildTokenizedFile(path, content string, lang *domain.Language) TokenizedFile {
	return buildTokenizedFile(path, TokenizeFile(content, lang), lang)
}

// Detect is a test helper around DetectWithOptions for tests that only need
// the basic minTokens + minSimilarity knobs.
func Detect(files []TokenizedFile, minTokens int, minSimilarity float64) []domain.Clone {
	clones, _ := DetectWithOptions(files, DetectOptions{
		MinTokens:     minTokens,
		MinSimilarity: minSimilarity,
	})
	return clones
}

// portableOutput lets output and golden files recorded on Unix compare on
// Windows too: reports print native separators there, and a checkout may turn
// golden files into CRLF. Both sides go through it, so JSON-escaped
// backslashes and quote escapes stay symmetric.
func portableOutput(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if runtime.GOOS == "windows" {
		s = strings.ReplaceAll(s, `\\`, "/")
		s = strings.ReplaceAll(s, `\`, "/")
	}
	return s
}
