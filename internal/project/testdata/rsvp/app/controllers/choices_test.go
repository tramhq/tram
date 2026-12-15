package controllers_test

import (
	"strings"
	"testing"

	"example.com/rsvp/apptest"
	"github.com/PuerkitoBio/goquery"
	"github.com/andybalholm/cascadia"
)

func TestGuestChoices(t *testing.T) {
	const question = "How many guests are you bringing?"
	want := []struct{ guests, seats string }{{"0", "1"}, {"1", "2"}, {"2", "3"}, {"3", "4"}}

	page := apptest.New(t).Get("/reservations").AssertStatus(200)
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page.Body()))
	if err != nil {
		t.Fatal(err)
	}

	// This form has no ID, so controls elsewhere cannot join it by ID.
	form := doc.Find(`form[method=post][action="/reservations"]`)
	if form.Length() != 1 || form.IsMatcher(cascadia.MustCompile("[id], [enctype], [novalidate]")) {
		t.Fatal("review the reservation form's ownership, encoding and validation")
	}
	menu := form.Find("select[name=seats][required]")
	submit := form.Find("button")
	controls := form.Find("input, textarea, select, button, [name]")
	if controls.Length() != 2 || menu.Length() != 1 || submit.Length() != 1 {
		t.Fatal("want just a required seats menu and one submit button")
	}
	overrides := cascadia.MustCompile("[form], [formaction], [formmethod], [formenctype], [formtarget], [formnovalidate], [dirname]")
	if controls.IsMatcher(overrides) || !submit.Is("button:not([type]):not([name])") {
		t.Fatal("review what the reservation button submits and where")
	}
	blocked := cascadia.MustCompile("[hidden], [disabled], [inert], [aria-hidden], [aria-disabled], template")
	if controls.IsMatcher(blocked) || controls.ParentsMatcher(blocked).Length() != 0 {
		t.Fatal("want an enabled menu and an enabled submit button")
	}
	// An ID would let a second label elsewhere ask a different question.
	if menu.IsMatcher(cascadia.MustCompile("[id], [multiple], [size]")) {
		t.Fatal("want a single choice with only its wrapping label")
	}

	// Keep the visible names. Review changes that could replace them for screen readers.
	label := menu.Closest("label")
	captions := label.AddSelection(submit)
	renamed := cascadia.MustCompile("[aria-label], [aria-labelledby]")
	if captions.IsMatcher(renamed) || captions.FindMatcher(renamed).Length() != 0 ||
		captions.FindMatcher(blocked).Length() != 0 || strings.TrimSpace(submit.Text()) == "" {
		t.Fatal("review the accessible question, choices and submit button")
	}
	label = label.Clone()
	label.Find("select").Remove()
	if label.IsMatcher(cascadia.MustCompile("[for]")) ||
		strings.Join(strings.Fields(label.Text()), " ") != question {
		t.Fatal("review the question and whether the answer includes the person booking")
	}

	options := menu.Children()
	if options.Length() != len(want)+1 || options.Not("option").Length() != 0 {
		t.Fatal("want a prompt followed by four guest choices")
	}
	if !options.First().Is(`[value=""]`) || options.IsMatcher(cascadia.MustCompile("[label]")) {
		t.Fatal("start on an empty prompt and keep all choices enabled with their own text")
	}
	for i, pair := range want {
		option := options.Eq(i + 1)
		if !option.Is("option:not([selected])") || strings.TrimSpace(option.Text()) != pair.guests ||
			option.AttrOr("value", "") != pair.seats {
			t.Errorf("choice %d should offer %s guests unselected and submit seats=%s", i+1, pair.guests, pair.seats)
		}
	}
}
