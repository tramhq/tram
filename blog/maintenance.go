package main

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"example.com/blog/app/models"
	"example.com/blog/app/views/comments"
	"example.com/blog/routes"
	"github.com/tramhq/tram/db"
)

const downtime = "The journal is down for maintenance."
const unsavedReply = downtime + " This attempt did not save your reply. Copy it before leaving this page."

func maintenance(w http.ResponseWriter, r *http.Request) {
	mediaType, message := "text/plain", downtime+" Please try again later."
	if r.Method == http.MethodPost && commentPath(r.URL.EscapedPath()) && http.NewCrossOriginProtection().Check(r) == nil {
		if r.Header.Get("Turbo-Frame") == "comments" {
			// Change only the warning. The reader may still be typing.
			if stream, err := comments.MaintenanceStream(unsavedReply).Content(); err == nil {
				mediaType, message = "text/vnd.turbo-stream.html", stream
			}
		} else if page := replyCopy(w, r); page != "" {
			mediaType, message = "text/html", page
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", mediaType+"; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusServiceUnavailable)
	io.WriteString(w, message)
}

// A native submission leaves the page. Return only the guest reply.
func replyCopy(w http.ResponseWriter, r *http.Request) string {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if r.ParseForm() != nil || len(r.PostForm["body"]) != 1 {
		return ""
	}
	if ids, ok := r.PostForm["reply_id"]; ok {
		if len(ids) != 1 || !models.ValidReplyID(ids[0]) {
			return ""
		}
		r.PostForm.Del("reply_id")
	}
	if len(r.PostForm) != 1 {
		return ""
	}
	draft := r.PostForm.Get("body")
	if draft == "" || db.ValidateText(draft) != nil {
		return ""
	}
	page, err := comments.Maintenance(unsavedReply, draft).Content()
	if err != nil {
		return ""
	}
	return page
}

func commentPath(path string) bool {
	raw, _, _ := strings.Cut(strings.TrimPrefix(path, routes.PostsPath()+"/"), "/")
	id, err := strconv.ParseInt(raw, 10, 64)
	return err == nil && id > 0 && routes.PostCommentsPath(id) == path
}
