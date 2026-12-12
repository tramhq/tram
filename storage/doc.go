// Package storage attaches small files to saved records. The app authorizes
// uploads and downloads separately.
//
// # Connect a store
//
// For a Post scaffold with generated sign-in, add storage.Schema("posts")
// to Systems in db/setup/setup.go alongside jobs.Schema and auth.Schema.
// Both cmd/migrate/main.go and main.go pass setup.Systems... to db.Migrate.
// Without sign-in, create db/setup/setup.go in package setup with
// var Systems = []db.SystemSchema{storage.Schema("posts")} and pass
// setup.Systems... after the existing arguments in both migration calls.
//
// In main.go replace router.New(database) in the server call with
//
//	app.WithStorage(router.New(database), storage.Local{Root: "var/storage"})
//
// Import app and storage from github.com/tramhq/tram. Run go tool tram
// db:migrate. The generated test helper picks up setup.Systems and supplies
// an in-memory store automatically.
//
// # Attach a text file
//
// In app/models/post.go describe one file per post. Keep Record and Field
// stable. The database prevents deleting a post with an attachment.
//
//	func (p Post) Attachment() storage.Attachment {
//		return storage.Attachment{
//			Record: "posts", ID: p.ID, Field: "attachment",
//			MaxBytes: 1 << 20, Types: []string{"text/plain"},
//		}
//	}
//
// Add this entry to config/routes.go. Neither the file nor the session
// token needs a Permit entry.
//
//	{Name: "attachments", Under: "posts", Only: route.Index | route.Create, Form: true},
//
// In app/controllers define AttachmentsController with Create and Index,
// each taking (ctx *app.Context, postID int64) and returning error.
// For signed-in uploads, call auth.Require(ctx) first in Create and return
// any error. See go doc github.com/tramhq/tram/auth. In both actions load the post
// with models.Posts().Find(ctx, postID), returning any error. Check your
// app's permissions on that post before proceeding. Sign-in alone lets
// any account upload. Finish Create with
//
//	if err := post.Attachment().Attach(ctx, ctx.File("attachment")); err != nil {
//		return err
//	}
//	return ctx.Redirect(routes.PostPath(post.ID))
//
// Finish Index with return ctx.Download(post.Attachment()). Anyone can
// download if you skip the read check. In the post's Show action use
// record.Attachment().Info(ctx) to get the filename. An empty Name means
// no file. Add token string to the Show view parameters. Get the session
// with auth.Current(ctx) and handle the error. Pass session.FormToken
// when the viewer may upload and the field is empty, otherwise pass "".
//
//	{{ if token != "" }}
//	  <form method="post" action="{{ routes.PostAttachmentsPath(record.ID) }}" enctype="multipart/form-data">
//	    <input type="hidden" name="_csrf" value="{{ token }}">
//	    <input type="file" name="attachment" required>
//	    <button>Attach .txt</button>
//	  </form>
//	{{ end }}
//
// Link downloads to the same URL. In a signed-in test, submit
// apptest.File("testdata/notes.txt") in the "attachment" form field
// and check s.AssertStored(post.Attachment()).
// Returning the error from Attach gives HTTP 409 for a second valid upload
// and 422 for an invalid file, including one over MaxBytes. If the entire
// multipart request exceeds 6 MiB, Tram rejects the form with 413 first.
// Run go tool tram test. Also try a real upload after go tool tram dev.
//
// # Deploy
//
// Run the binary's migrate command before serving. var/storage is relative
// to the working directory. Keep it private, durable, outside the web root
// and out of Git. Stop writes to back up or restore files and database together.
package storage
