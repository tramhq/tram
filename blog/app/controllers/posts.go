package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"example.com/blog/app/models"
	"example.com/blog/app/views/posts"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
	"github.com/tramhq/tram/db"
)

type PostsController struct{}

func (c *PostsController) Index(ctx *app.Context) error {
	session, err := auth.Current(ctx)
	if err != nil {
		return err
	}
	before, ok := postCursor(ctx)
	if !ok {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid page")
	}
	data, err := allPosts(ctx, session, before)
	if err != nil {
		return err
	}
	return ctx.HTML(posts.Index(data))
}

func allPosts(ctx *app.Context, session auth.Session, before int64) (posts.IndexData, error) {
	page, err := models.Posts().IndexPage(ctx, before)
	if err != nil {
		return posts.IndexData{}, err
	}
	return postIndex(session, "Posts", routes.PostsPath(), before, page), nil
}

func postCursor(ctx *app.Context) (int64, bool) {
	query, err := ctx.Query()
	if err != nil {
		return 0, false
	}
	values := query["before"]
	if len(values) == 0 {
		return 0, true
	}
	before, err := strconv.ParseUint(values[0], 10, 63)
	return int64(before), len(values) == 1 && err == nil && before > 0
}

func postIndex(session auth.Session, title, path string, before int64, page models.PostPage) posts.IndexData {
	data := posts.IndexData{Title: title, Posts: page.Posts, Email: session.Email, Token: session.FormToken}
	if before != 0 {
		data.LatestPath = path
	}
	if page.NextBefore != 0 {
		data.OlderPath = path + "?before=" + strconv.FormatInt(page.NextBefore, 10)
	}
	return data
}

func (c *PostsController) Create(ctx *app.Context, params models.PostParams) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	params.AuthorID = session.ID
	post, err := models.Posts().Create(ctx, params)
	if err != nil {
		var invalid app.Invalid
		if !errors.As(err, &invalid) || db.ValidateText(params.Title, params.Byline, params.Body) != nil {
			return err
		}
		data, err := allPosts(ctx, session, 0)
		if err != nil {
			return err
		}
		// The bound integer loses blanks, a leading plus and leading zeros.
		form, err := ctx.Form()
		if err != nil {
			return err
		}
		data.Message = invalid.Error()
		data.Draft = params
		data.ReadingMinutes = form.Get("reading_minutes")
		return ctx.HTMLStatus(http.StatusUnprocessableEntity, posts.Index(data))
	}
	return ctx.Redirect(routes.PostPath(post.ID))
}

func (c *PostsController) Show(ctx *app.Context, id int64) error {
	post, err := models.Posts().Find(ctx, id)
	if err != nil {
		return err
	}
	replies, err := post.PublicReplies(ctx)
	if err != nil {
		return err
	}
	file, err := post.Attachment().Info(ctx)
	if err != nil {
		return err
	}
	session, err := auth.Current(ctx)
	if err != nil {
		return err
	}
	owner := post.OwnedBy(session.ID)
	var uploadToken string
	if owner && file.Name == "" {
		uploadToken = session.FormToken
	}
	return ctx.HTML(posts.Show(post, replies, file.Name, owner, uploadToken))
}
