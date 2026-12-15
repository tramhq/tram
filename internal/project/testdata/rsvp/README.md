# Keep the seats someone chose

An open reservation can outlive the server that showed it. A table seats one to four people. Both releases take `POST /reservations` with one field, `seats`. Always send the **total including the person booking**.

## What the app keeps

* [The menu](app/views/reservations/index.html) can ask for guests and show 0 through 3. The option values are still 1 through 4. [Check the range on the server](app/models/reservation.go) too.
* [TestGuestChoices](app/controllers/choices_test.go) checks the actual question and the visible numbers paired with the submitted totals. Review both together when changing the copy. Keep the first empty option enabled. Disabling it can select zero guests before anyone answers. The expected pairs are written independently of the view.
* [TestSeatTotals](app/controllers/reservations_test.go) posts each total a previous tab could send. Check the saved row and the confirmation. This test should survive changes of wording.

These are ordinary app tests. A changed question needs review even if it means the same thing. The menu test expects one small form with a wrapping label, an empty prompt, a required menu and a plain button. It asks for review if you add a control, give the form or menu an ID or change the encoding. For example, another control anywhere on the page can use the form ID to send a second value. In the browser, compare the visible question with the name of the menu in the accessibility tree. Both should ask the same question. Try reaching the menu and button with the keyboard. The static test cannot tell you how a browser, a screen reader, CSS or a script will present the form. Run `go tool tram test` after an edit. For a quick recheck against current generated files run `go test -count=1 ./app/controllers`. No running server, previous build or browser is needed.

## Try the two releases

Use only synthetic data. This example accepts public reservations. Start in a copy of this folder on Linux. These two published commits were available as Go modules. Keep Go’s module proxy available during installation and upgrade. Even with a warm cache, our install needed module metadata. For a release rehearsal substitute the actual versions, including the candidate.

```sh
sample=$PWD
work=$(mktemp -d)
cd "$work"
mkdir tools service
export GOBIN="$work/tools" GOWORK=off CGO_ENABLED=0
unset DATABASE_URL TRAM_TEST_POSTGRES_URL
old=v0.0.0-20261215015528-9aafafde0df6
new=v0.0.0-20261215114514-0df530c25c11
go install "github.com/tramhq/tram/cmd/tram@$old"
"$GOBIN/tram" new rsvp
cd rsvp
go tool tram generate scaffold Reservation seats:integer
go tool tram db:migrate
cp -R "$sample/app/." app/
go mod edit -require=github.com/PuerkitoBio/goquery@v1.14.0
go mod tidy
```

For the **old** app, change the question to “How many people, including you?” in `app/views/reservations/index.html` and `app/controllers/choices_test.go`. Change the four visible choices to 1 through 4. Use the same numbers in the first column of the expected pairs. Leave the posted values, the direct submission test and the rest of the app alone.

```sh
go tool tram test
go build -o ../service/people .
go get "github.com/tramhq/tram@$new"
go mod tidy
cp -R "$sample/app/." app/
go tool tram db:migrate
go tool tram test
go build -o ../service/guests .
cd ../service
go version -m people guests
export ADDR=127.0.0.1:3000
./people migrate
./people
```

1. Visit [the reservation page](http://127.0.0.1:3000/reservations). Click Add reservation before choosing. Expect no booking. Choose 2 and leave it open. Stop the server with Ctrl+C. Run `./guests migrate` then `./guests` in the same directory.
2. Submit the old form without refreshing. Expect two seats. Check the confirmation and the first row **before continuing**.
3. Open the guest form. Try submitting without choosing. Expect no new booking. Choose 2 and leave it open. Stop the server. Run `./people` against the same data. Submit the guest form. Expect three seats. The first reservation must still show two.
4. Return to the guest build for a new form and try zero guests. Expect one seat. Keep both forms open in separate tabs and submit them in each order against each build. Check which form supplied each answer.

In the browser’s Network panel, check each POST as well. Both questions should send just one `seats` value to `/reservations`. A choice of 2 should send `seats=2` for the earlier question and `seats=3` for the new one.

Read `SELECT id, seats FROM reservations ORDER BY id` on the service’s `tram.sqlite3`. On PostgreSQL use a separate empty test database, setting `DATABASE_URL` for both service binaries before `./people migrate`.

**Make it fail.** In the guest app change the submitted values to 0 through 3 and add `submitted.Seats++` at the start of `Create` in `app/controllers/reservations.go`. A new submission to this same build can still book the right number. Both the menu test and the old submission test should fail. Restore both files before retrying.
