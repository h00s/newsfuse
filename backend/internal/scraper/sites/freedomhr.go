package sites

import (
	"context"

	"github.com/h00s/newsfuse/internal/collector"
	"github.com/h00s/newsfuse/internal/scraper"
)

const freedomURL = "https://freedom.hr"

// FreedomHr is one section of freedom.hr. Every section page shares one layout, so Hrvatska and
// Svijet differ only in their path.
type FreedomHr struct {
	scraper.Base
}

func NewFreedomHrCroatia() *FreedomHr {
	return newFreedomHr("/hrvatska")
}

func NewFreedomHrWorld() *FreedomHr {
	return newFreedomHr("/svijet")
}

func newFreedomHr(path string) *FreedomHr {
	s := &FreedomHr{
		Base: *scraper.New(
			"Freedom.hr",
			freedomURL+path,
			10,
			20,
			[]int{0, 1, 2, 3, 4, 5, 23},
		),
	}

	// The page carries its list twice: a mobile one and a desktop one (lead story, latest,
	// featured cards, then rows), both newest first. Only the desktop one is read, so no headline
	// comes twice. Class names are CSS-module hashes, so only their prefix is matched. Links are
	// site-relative.
	s.ScrapeHeadline("a[class^='ParentCategoryArchive_'][href^='/']", func(e *collector.HTMLElement) {
		s.AddHeadline(scraper.Headline{
			Title: e.ChildText("h1, h2, h3"),
			URL:   freedomURL + e.Attr("href"),
		})
	})

	return s
}

// ScrapeStory keeps the paragraphs and pull quotes; subheadings, the share buttons and the
// donation box below the text are left out.
func (s *FreedomHr) ScrapeStory(ctx context.Context, url string) (string, error) {
	return s.ScrapeStoryFrom(ctx, url, "div.article-content", "p.article-rich-paragraph, div.article-rich-quote-text", false)
}
