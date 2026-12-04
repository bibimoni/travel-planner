package service

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
)

// FAQDocument is the help and policy content the assistant may quote, edited as Markdown
// by the content team so no rebuild is needed.
type FAQDocument struct {
	content  string
	modified int64
}

const maxFAQMatches = 5

// FAQService reads the Markdown file once and reloads it when it changes on disk.
type FAQService interface {
	// Search returns up to maxFAQMatches sections matching the words of q, or every section when q is empty.
	Search(ctx context.Context, q string) ([]string, error)
}

type faqService struct {
	path string

	mutex  sync.Mutex
	cached *FAQDocument
}

func NewFAQService(path string) FAQService {
	return &faqService{path: path}
}

func (s *faqService) Search(_ context.Context, q string) ([]string, error) {
	document, err := s.load()
	if err != nil {
		return nil, err
	}
	words := strings.Fields(strings.ToLower(q))
	sections := splitSections(document.content)
	if len(words) == 0 {
		return sections, nil
	}
	matches := make([]string, 0, maxFAQMatches)
	for _, section := range sections {
		haystack := strings.ToLower(section)
		for _, word := range words {
			if strings.Contains(haystack, word) {
				matches = append(matches, section)
				break
			}
		}
		if len(matches) == maxFAQMatches {
			break
		}
	}
	return matches, nil
}

func (s *faqService) load() (*FAQDocument, error) {
	info, err := os.Stat(s.path)
	if err != nil {
		return nil, fmt.Errorf("read FAQ file: %w", err)
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.cached != nil && s.cached.modified == info.ModTime().UnixNano() {
		return s.cached, nil
	}
	content, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read FAQ file: %w", err)
	}
	s.cached = &FAQDocument{content: string(content), modified: info.ModTime().UnixNano()}
	return s.cached, nil
}

// splitSections cuts the document at "## " headings; text before the first heading is dropped.
func splitSections(content string) []string {
	lines := strings.Split(content, "\n")
	sections := make([]string, 0, 8)
	var current strings.Builder
	flush := func() {
		if section := strings.TrimSpace(current.String()); section != "" {
			sections = append(sections, section)
		}
		current.Reset()
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			flush()
		}
		if current.Len() > 0 || strings.HasPrefix(line, "## ") {
			current.WriteString(line)
			current.WriteString("\n")
		}
	}
	flush()
	return sections
}
