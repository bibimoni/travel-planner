package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const faqFixture = `# Câu hỏi thường gặp

Giới thiệu không thuộc mục nào.

## Giữ phương án

Trang: /help/giu-phuong-an

Bấm Giữ để lưu phương án.

## Điều khoản sử dụng

Trang: /terms

Đồng ý điều khoản khi tạo tài khoản.
`

func writeFAQ(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "faq.md")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func TestFAQSearchReturnsOneSectionPerMatch(t *testing.T) {
	service := NewFAQService(writeFAQ(t, faqFixture))

	sections, err := service.Search(context.Background(), "phương án")

	require.NoError(t, err)
	require.Len(t, sections, 1)
	assert.Contains(t, sections[0], "Giữ phương án")
	assert.Contains(t, sections[0], "/help/giu-phuong-an")
	assert.NotContains(t, sections[0], "Điều khoản", "a section never bleeds into the next one")
	assert.NotContains(t, sections[0], "Giới thiệu", "text before the first heading is not a section")
}

func TestFAQSearchIsCaseAndWordOrderInsensitive(t *testing.T) {
	service := NewFAQService(writeFAQ(t, faqFixture))

	sections, err := service.Search(context.Background(), "ĐIỀU KHOẢN tài khoản")

	require.NoError(t, err)
	require.Len(t, sections, 1)
	assert.Contains(t, sections[0], "/terms")
}

func TestFAQSearchWithoutWordsReturnsEverySection(t *testing.T) {
	service := NewFAQService(writeFAQ(t, faqFixture))

	sections, err := service.Search(context.Background(), "  ")

	require.NoError(t, err)
	assert.Len(t, sections, 2)
}

func TestFAQSearchReloadsAnEditedFile(t *testing.T) {
	path := writeFAQ(t, faqFixture)
	service := NewFAQService(path)

	_, err := service.Search(context.Background(), "chính sách")
	require.NoError(t, err)
	sections, err := service.Search(context.Background(), "chính sách")
	require.NoError(t, err)
	require.Empty(t, sections, "no section matches yet")

	edited := faqFixture + "\n## Chính sách riêng tư\n\nTrang: /privacy\n"
	require.NoError(t, os.WriteFile(path, []byte(edited), 0o600))
	// The cache keys on the file's modification time, so the edit must be visible.
	modified := time.Now().Add(time.Second)
	require.NoError(t, os.Chtimes(path, modified, modified))

	sections, err = service.Search(context.Background(), "chính sách")
	require.NoError(t, err)
	require.Len(t, sections, 1, "the content team's edit is picked up without a rebuild")
	assert.Contains(t, sections[0], "/privacy")
}

func TestFAQSearchReportsAMissingFile(t *testing.T) {
	service := NewFAQService(filepath.Join(t.TempDir(), "absent.md"))

	_, err := service.Search(context.Background(), "bất kỳ")

	assert.Error(t, err)
}
