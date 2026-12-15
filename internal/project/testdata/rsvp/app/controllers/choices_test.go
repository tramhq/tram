package controllers_test

import (
	"strings"
	"testing"

	"example.com/rsvp/apptest"
	"github.com/PuerkitoBio/goquery"
)

func TestGuestChoices(t *testing.T) {
	page := apptest.New(t).Get("/reservations").AssertStatus(200)
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page.Body()))
	if err != nil {
		t.Fatal(err)
	}
	form := doc.Find(`form[method=post][action="/reservations"]`)
	if form.Find("[name=seats]").Length() != 1 {
		t.Fatal("want exactly one control named seats")
	}
	menu := form.Find("label > select[name=seats]")
	if menu.Length() != 1 || menu.Is("[disabled],[hidden],[multiple]") {
		t.Fatal("want one enabled seat selector")
	}
	label := menu.Parent().Clone()
	label.Find("select").Remove()
	if strings.TrimSpace(label.Text()) != "How many guests are you bringing?" {
		t.Fatal("review the question and whether the answer includes the person booking")
	}

	want := []struct{ guests, seats string }{{"0", "1"}, {"1", "2"}, {"2", "3"}, {"3", "4"}}
	options := menu.Children()
	if options.Length() != len(want)+1 || options.Not("option").Length() != 0 {
		t.Fatal("want a prompt followed by four guest choices")
	}
	prompt := options.First()
	if !menu.Is("[required]") || !prompt.Is(`[value=""]:not([disabled])`) || prompt.NextAll().Is("[selected]") {
		t.Fatal("require a choice and start on an enabled empty prompt, with no guest count selected")
	}
	for i, pair := range want {
		option := options.Eq(i + 1)
		if option.Is("[disabled],[hidden],[label]") || option.Text() != pair.guests || option.AttrOr("value", "") != pair.seats {
			t.Errorf("choice %d should offer %s guests and submit seats=%s", i+1, pair.guests, pair.seats)
		}
	}
}
