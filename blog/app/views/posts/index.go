package posts

import (
	"strconv"

	"example.com/blog/app/models"
)

type IndexData struct {
	Replies         map[int64]models.ReplySummary
	Title           string
	Posts           []models.PostSummary
	Search          string
	SearchPath      string
	ClearSearchPath string
	OpenRepliesOnly bool
	OpenRepliesPath string
	AllPath         string
	MinePath        string
	SavedPath       string
	SavedOnly       bool
	LatestPath      string
	OlderPath       string
	Email           string
	Token           string

	Message        string
	Draft          models.PostParams
	ReadingMinutes string
}

func (data IndexData) LayoutClass() string {
	if data.SavedOnly {
		return "story"
	}
	return "columns"
}

func (data IndexData) Discussion(id int64) string {
	reply := data.Replies[id]
	n, exact := reply.ExactCount()
	var count string
	switch {
	case !exact:
		count = "Over 1,000 replies"
	case n == 0:
		return "0 replies"
	case n == 1:
		count = "1 reply"
	case n == 1000:
		count = "1,000 replies"
	default:
		count = strconv.Itoa(n) + " replies"
	}
	if reply.Excerpt == "" {
		return count + " · Open the story to read the last reply."
	}
	return count + " · Last reply “" + reply.Excerpt + "”"
}

func (data IndexData) HasMoreReplies(id int64) bool {
	_, exact := data.Replies[id].ExactCount()
	return !exact
}
