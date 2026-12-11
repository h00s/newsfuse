package sites_test

import (
	"testing"

	"github.com/h00s/newsfuse/internal/scraper/sites"
)

// Markup of freedom.hr's section pages in December 2026, trimmed: the mobile list repeats the
// desktop one, and the pager and footer link elsewhere.
func TestFreedomHrHeadlines(t *testing.T) {
	url := servePage(t, `<html><body>
		<section class="MobileCategoryHomepage_shell__x1"><article class="MobileCategoryHomepage_card__ZiyYC">
			<a class="MobileCategoryHomepage_cardLink__QoVB_" href="/novi-zakon">
				<h1 class="MobileCategoryHomepage_cardTitle__jk9a2">Novi zakon za kafiće je objavljen</h1>
			</a>
		</article></section>
		<div class="hidden md:block"><div class="ParentCategoryArchive_shell__kBg0P" data-category-slug="hrvatska">
			<section class="ParentCategoryArchive_hero__l779R">
				<a class="ParentCategoryArchive_lead__sLh0R" href="/novi-zakon">
					<div class="ParentCategoryArchive_metaRow__gc9w2"><div class="ParentCategoryArchive_kicker__aa0D2">UGOSTITELJSTVO</div><time dateTime="2026-12-11T13:28:13.634Z">3 sata</time></div>
					<h1 class="ParentCategoryArchive_leadTitle__mV9x_">Novi zakon za kafiće je objavljen</h1>
					<p class="ParentCategoryArchive_leadExcerpt__FAk87">Od 1. siječnja...</p>
				</a>
				<aside class="ParentCategoryArchive_timeline__PGQnT"><h2 class="ParentCategoryArchive_timelineHeading__ZF3Q0">Posljednje vijesti</h2>
					<a class="ParentCategoryArchive_timelineItem__e8WFi" href="/plenkovic-milijarda">
						<time class="ParentCategoryArchive_timelineTime__9BSOo">5 sati</time>
						<h3 class="ParentCategoryArchive_timelineTitle__MVJFn">Plenković kaže da je Hrvatska izborila dodatnu milijardu</h3>
					</a>
				</aside>
			</section>
			<section class="ParentCategoryArchive_topGrid__i8y4s">
				<a class="ParentCategoryArchive_card__TDBAL" href="/bura"><h2 class="ParentCategoryArchive_cardTitle__c8vV_"> Bura neće stati u petak navečer </h2></a>
			</section>
			<div class="ParentCategoryArchive_sectionList__4nadf">
				<a class="ParentCategoryArchive_row__KfFxW" href="/hak-poledica"><div><h3 class="ParentCategoryArchive_rowTitle__qQsjS">HAK upozorava na poledicu</h3></div></a>
			</div>
			<nav><a aria-current="page" class="inline-flex h-11" href="/hrvatska?page=1">1</a></nav>
		</div></div>
		<footer><a href="/svijet" class="portal-footer-mobile-wheel-row is-link">Svijet</a></footer>
	</body></html>`)
	s := sites.NewFreedomHrCroatia()
	s.URL = url

	got, err := s.Scrape(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ title, url string }{
		{"Novi zakon za kafiće je objavljen", "https://freedom.hr/novi-zakon"},
		{"Plenković kaže da je Hrvatska izborila dodatnu milijardu", "https://freedom.hr/plenkovic-milijarda"},
		{"Bura neće stati u petak navečer", "https://freedom.hr/bura"},
		{"HAK upozorava na poledicu", "https://freedom.hr/hak-poledica"},
	}
	if len(got) != len(want) {
		t.Fatalf("Scrape = %+v, want the %d desktop headlines only", got, len(want))
	}
	for i, w := range want {
		if got[i].Title != w.title || got[i].URL != w.url {
			t.Errorf("headline %d = %q %q, want %q %q", i, got[i].Title, got[i].URL, w.title, w.url)
		}
	}
}

func TestFreedomHrSections(t *testing.T) {
	if got := sites.NewFreedomHrCroatia().URL; got != "https://freedom.hr/hrvatska" {
		t.Errorf("Croatia URL = %q", got)
	}
	if got := sites.NewFreedomHrWorld().URL; got != "https://freedom.hr/svijet" {
		t.Errorf("World URL = %q", got)
	}
}

func TestFreedomHrStory(t *testing.T) {
	url := servePage(t, `<html><body><article>
		<div class="article-content article-reading-column">
			<div><div class="article-body-block"><p class="article-rich-paragraph"><span>Novi </span><span class="font-bold">Zakon</span><span> objavljen je 9. prosinca.</span></p></div></div>
			<div><div class="article-body-block"><h2 class="article-rich-subheading news-font"><span>Od siječnja</span></h2></div></div>
			<div><div class="article-body-block"><blockquote class="article-rich-quote"><div class="article-rich-quote-text"><span>Sada ga ocjenjujemo neizvjesnim.</span></div></blockquote></div></div>
			<div><div class="article-body-block"><p class="article-rich-paragraph"><span>Prema </span><a href="https://narodne-novine.nn.hr/" class="article-rich-link"><span>tekstu zakona</span></a><span>, ugostitelji ne smiju.</span></p></div></div>
		</div>
		<section class="article-messaging-share"><p class="article-messaging-share-kicker">Pošaljite priču dalje</p></section>
		<section class="article-reader-support-message"><p>Freedom.hr raste svaki dan zahvaljujući svojim čitateljima.</p></section>
	</article></body></html>`)

	got, err := sites.NewFreedomHrCroatia().ScrapeStory(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	want := "<p>Novi Zakon objavljen je 9. prosinca.</p><p>Sada ga ocjenjujemo neizvjesnim.</p><p>Prema tekstu zakona, ugostitelji ne smiju.</p>"
	if got != want {
		t.Errorf("ScrapeStory = %q, want %q", got, want)
	}
}
