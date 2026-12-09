// ABOUTME: Counts semantic manuscript prose and formats automatic word-count metadata.
// ABOUTME: Keeps source selection, Unicode token rules and display examples renderer-neutral.
package manuscript

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/tigger-developer/first-folio/internal/source"
)

const defaultWordCountFormat = "105,001 words"

type wordCountMode uint8

const (
	wordCountExact wordCountMode = iota
	wordCountRounded
	wordCountCompact
)

type wordCountExample struct {
	prefix    string
	suffix    string
	separator string
	mode      wordCountMode
}

var wordCountSampleRE = regexp.MustCompile(`[0-9][0-9,.]*[A-Za-z]?`)

func countWordTokens(text string) int {
	count := 0
	hasAlphanumeric := false
	flush := func() {
		if hasAlphanumeric {
			count++
		}
		hasAlphanumeric = false
	}
	for _, r := range text {
		if unicode.IsSpace(r) {
			flush()
			continue
		}
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			hasAlphanumeric = true
		}
	}
	flush()
	return count
}

func countProseNodes(nodes []source.Node) int {
	count := 0
	for _, current := range nodes {
		switch current.Type {
		case "Para", "Plain":
			count += countWordTokens(visibleInlineText(current.Content))
		case "BlockQuote":
			count += countQuotationNodes(sourceNodes(current.Content))
		}
	}
	return count
}

func countQuotationNodes(nodes []source.Node) int {
	count := 0
	for _, current := range nodes {
		switch current.Type {
		case "Para", "Plain":
			count += countWordTokens(visibleInlineText(current.Content))
		case "BlockQuote":
			count += countQuotationNodes(sourceNodes(current.Content))
		}
	}
	return count
}

func sourceNodes(value any) []source.Node {
	switch nodes := value.(type) {
	case []source.Node:
		return nodes
	case []any:
		out := make([]source.Node, 0, len(nodes))
		for _, value := range nodes {
			if node, ok := value.(source.Node); ok {
				out = append(out, node)
			}
		}
		return out
	default:
		return nil
	}
}

func visibleInlineText(value any) string {
	var result strings.Builder
	var visit func(any)
	visit = func(value any) {
		switch current := value.(type) {
		case source.Node:
			switch current.Type {
			case "Str":
				if text, ok := current.Content.(string); ok {
					result.WriteString(text)
				}
			case "Space", "SoftBreak", "LineBreak":
				result.WriteByte(' ')
			case "Code":
				if fields, ok := current.Content.([]any); ok && len(fields) == 2 {
					if text, ok := fields[1].(string); ok {
						result.WriteString(text)
					}
				}
			case "Link":
				if fields, ok := current.Content.([]any); ok && len(fields) >= 2 {
					visit(fields[1])
				}
			case "Note", "Image":
				return
			default:
				visit(current.Content)
			}
		case []source.Node:
			for _, node := range current {
				visit(node)
			}
		case []any:
			for _, item := range current {
				visit(item)
			}
		}
	}
	visit(value)
	return result.String()
}

func parseWordCountExample(example string) (wordCountExample, error) {
	matches := wordCountSampleRE.FindAllStringIndex(example, -1)
	if len(matches) != 1 {
		return wordCountExample{}, wordCountFormatError(example)
	}
	start, end := matches[0][0], matches[0][1]
	if start > 0 && (example[start-1] == '-' || example[start-1] == '+') {
		return wordCountExample{}, wordCountFormatError(example)
	}
	sample := example[start:end]
	parsed := wordCountExample{prefix: example[:start], suffix: example[end:]}
	if strings.HasSuffix(sample, "k") {
		if strings.ContainsAny(sample[:len(sample)-1], ",.") {
			return wordCountExample{}, wordCountFormatError(example)
		}
		if _, err := strconv.Atoi(sample[:len(sample)-1]); err != nil {
			return wordCountExample{}, wordCountFormatError(example)
		}
		parsed.mode = wordCountCompact
		return parsed, nil
	}
	if sample[len(sample)-1] < '0' || sample[len(sample)-1] > '9' {
		return wordCountExample{}, wordCountFormatError(example)
	}
	separator := ""
	if strings.Contains(sample, ",") {
		separator = ","
	}
	if strings.Contains(sample, ".") {
		if separator != "" {
			return wordCountExample{}, wordCountFormatError(example)
		}
		separator = "."
	}
	digits := sample
	if separator != "" {
		parts := strings.Split(sample, separator)
		if len(parts[0]) < 1 || len(parts[0]) > 3 {
			return wordCountExample{}, wordCountFormatError(example)
		}
		for _, part := range parts[1:] {
			if len(part) != 3 {
				return wordCountExample{}, wordCountFormatError(example)
			}
		}
		digits = strings.Join(parts, "")
	}
	number, err := strconv.Atoi(digits)
	if err != nil {
		return wordCountExample{}, wordCountFormatError(example)
	}
	parsed.separator = separator
	parsed.mode = wordCountExact
	if number%1000 == 0 {
		parsed.mode = wordCountRounded
	}
	return parsed, nil
}

func wordCountFormatError(example string) error {
	return fmt.Errorf("folio.manuscript.wordcount-format %q is invalid: expected one example such as 105,001 words, 105,000 words, 105000 words, 105k words, 105.000 mots, or Word count: 105,000", example)
}

func (format wordCountExample) Format(count int) string {
	value := count
	if format.mode == wordCountRounded || format.mode == wordCountCompact {
		value = ((count + 500) / 1000) * 1000
	}
	var number string
	if format.mode == wordCountCompact {
		number = strconv.Itoa(value/1000) + "k"
	} else {
		number = strconv.Itoa(value)
		if format.separator != "" {
			number = groupWordCount(number, format.separator)
		}
	}
	return format.prefix + number + format.suffix
}

func groupWordCount(digits, separator string) string {
	if len(digits) <= 3 {
		return digits
	}
	first := len(digits) % 3
	if first == 0 {
		first = 3
	}
	var grouped strings.Builder
	grouped.WriteString(digits[:first])
	for index := first; index < len(digits); index += 3 {
		grouped.WriteString(separator)
		grouped.WriteString(digits[index : index+3])
	}
	return grouped.String()
}

func applyAutomaticWordCount(format, text string, metadata *Metadata, config Config) error {
	if !strings.EqualFold(strings.TrimSpace(metadata.WordCount), "auto") {
		return nil
	}
	example, err := parseWordCountExample(config.Folio.Manuscript.WordCountFormat)
	if err != nil {
		return err
	}
	sourceText := text
	if format == "org" {
		sourceText = removeOrgPrivateSections(sourceText)
	} else if format == "markdown" {
		var ignored Metadata
		sourceText, err = parseMarkdownFrontmatter(&ignored, sourceText)
		if err != nil {
			return err
		}
		sourceText = removeMarkdownPrivateSections(sourceText)
	}
	nodes, err := source.Prose(format, sourceText)
	if err != nil {
		return err
	}
	metadata.WordCount = example.Format(countProseNodes(nodes))
	return nil
}
