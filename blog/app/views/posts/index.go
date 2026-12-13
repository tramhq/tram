package posts

import "example.com/blog/app/models"

type IndexData struct {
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
