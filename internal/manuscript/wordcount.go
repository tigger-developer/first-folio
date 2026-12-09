// ABOUTME: Declares the automatic manuscript word-count boundary for W086 tests.
// ABOUTME: Production behaviour follows after the test-code checkpoint.
package manuscript

import (
	"fmt"

	"github.com/tigger-developer/first-folio/internal/source"
)

type wordCountExample struct{}

func countWordTokens(string) int { return 0 }

func countProseNodes([]source.Node) int { return 0 }

func parseWordCountExample(string) (wordCountExample, error) {
	return wordCountExample{}, fmt.Errorf("automatic word-count formatting is not implemented")
}

func (wordCountExample) Format(int) string { return "" }

func applyAutomaticWordCount(string, string, *Metadata, Config) error {
	return fmt.Errorf("automatic manuscript word count is not implemented")
}
