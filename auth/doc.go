// Package auth authenticates accounts using database-backed browser sessions.
// Your app decides which actions and records each account can access.
//
// # Add sign-in once
//
// Stop the dev server. In the app directory, check DATABASE_URL and run
//
//	go tool tram generate auth
//	go get ./cmd/migrate
//	go tool tram db:migrate
//	go tool tram test
//	go run . account:add --dev
//	go tool tram dev
//
// Sign in at /sessions. For deployment, run the binary's migrate and
// account:add commands without --dev. Use HTTPS and configure reset mail.
//
// # Protect a scaffolded form
//
// Existing actions stay public. For a Post scaffold with title:string and
// body:text, let anyone read posts but only signed-in users publish.
//
// In app/controllers/posts.go import "github.com/tramhq/tram/auth".
// The lowercase PostsController.index helper renders both the initial
// GET and a failed submission. Replace its final return with the following
// lines. [Current] returns an empty session for a guest.
//
//	session, err := auth.Current(ctx)
//	if err != nil {
//		return err
//	}
//	return ctx.HTMLStatus(statusCode, posts.Index("Posts", all, input, message, session.FormToken))
//
// In app/views/posts/index.html replace the first line with
//
//	{{ view Index(title string, items []models.Post, input Input, message string, token string) }}
//
// Wrap the New post heading and form in a condition. Add the hidden field
// just inside the form. Keep the validation message, inputs and button.
//
//	{{ if token != "" }}
//	  <h2>New post</h2>
//	  <form autocomplete="off" method="post" action="{{ routes.PostsPath() }}">
//	    <input type="hidden" name="_csrf" value="{{ token }}">
//	    <!-- Keep the rest of the form here. -->
//	  </form>
//	{{ end }}
//
// Hiding the form leaves direct POSTs possible. Start PostsController.Create
// with [Require] before writing anything.
//
//	if _, err := auth.Require(ctx); err != nil {
//		return err
//	}
//
// Leave the rest of Create in place. A blank body returns 422 with
// the submitted fields and a token for the retry. Success redirects to the
// new post. A guest POST gets 401. A signed-in POST with a missing,
// repeated or forged _csrf gets 403.
//
// Keep the posts route in config/routes.go unchanged.
// Its Permit list contains only "title" and "body". Require reads _csrf itself.
//
// For owner-only actions, keep the session returned by Require and compare
// session.ID with the stored owner. On creation set the owner from session.ID.
// Never accept an owner ID from the form.
//
// In app/controllers/posts_test.go call s.As(s.LoginAccount("first"))
// after apptest.New(t) in TestCreatePost. The test session supplies the
// token automatically. Also test a guest, a forged _csrf and a retry
// using response.FormToken() from the 422 response. Run go tool tram test to
// regenerate views and check the change.
package auth
