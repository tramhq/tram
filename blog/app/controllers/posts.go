package controllers

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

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
	filter, ok := postFilter(ctx)
	if !ok {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid page")
	}
	data, err := allPosts(ctx, session, filter)
	if err != nil {
		return err
	}
	return ctx.HTML(posts.Index(data))
}

func allPosts(ctx *app.Context, session auth.Session, filter models.PostFilter) (posts.IndexData, error) {
	page, err := models.Posts().IndexPage(ctx, filter)
	if err != nil {
		return posts.IndexData{}, err
	}
	return postIndex(session, "Posts", routes.PostsPath(), filter, page), nil
}

func postFilter(ctx *app.Context) (models.PostFilter, bool) {
	return parsePostFilter(ctx.Query())
}

func parsePostFilter(query url.Values, err error) (models.PostFilter, bool) {
	if err != nil || len(query["q"]) > 1 {
		return models.PostFilter{}, false
	}
	title := query.Get("q")
	// A single-line search input strips carriage returns and line feeds.
	if strings.ContainsAny(title, "\r\n") || db.ValidateText(title) != nil {
		return models.PostFilter{}, false
	}
	filter := models.PostFilter{TitleContains: title}
	if values := query["before"]; len(values) > 0 {
		before, err := strconv.ParseUint(values[0], 10, 63)
		if len(values) != 1 || err != nil || before == 0 {
			return models.PostFilter{}, false
		}
		filter.Before = int64(before)
	}
	return filter, true
}

func postQuery(filter models.PostFilter) string {
	query := url.Values{}
	if filter.TitleContains != "" {
		query.Set("q", filter.TitleContains)
	}
	if filter.OpenRepliesOnly {
		query.Set("replies", "open")
	}
	if filter.Before != 0 {
		query.Set("before", strconv.FormatInt(filter.Before, 10))
	}
	if len(query) == 0 {
		return ""
	}
	return "?" + query.Encode()
}

func postIndex(session auth.Session, title, path string, filter models.PostFilter, page models.PostPage) posts.IndexData {
	search := postQuery(models.PostFilter{TitleContains: filter.TitleContains})
	data := posts.IndexData{
		Title: title, Posts: page.Posts, Email: session.Email, Token: session.FormToken,
		SearchPath: path, ClearSearchPath: path, Search: filter.TitleContains,
		AllPath: routes.PostsPath() + search, MinePath: routes.MyPostsPath() + search,
		SavedPath: routes.BookmarksPath() + search,
	}
	if filter.Before != 0 {
		filter.Before = 0
		data.LatestPath = path + postQuery(filter)
	}
	if page.NextBefore != 0 {
		filter.Before = page.NextBefore
		data.OlderPath = path + postQuery(filter)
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
		data, err := allPosts(ctx, session, models.PostFilter{})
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
	return ctx.HTML(posts.Show(post, replies, file.Name, session.ID != "", owner, uploadToken))
}

func ownedPost(ctx *app.Context, postID int64) (models.Post, string, error) {
	session, err := auth.Require(ctx)
	if err != nil {
		return models.Post{}, "", err
	}
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return models.Post{}, "", err
	}
	if !post.OwnedBy(session.ID) {
		return models.Post{}, "", app.Forbidden
	}
	return post, session.FormToken, nil
}
