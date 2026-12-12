package posts

import "example.com/blog/app/models"

type IndexData struct {
	Title      string
	Posts      []models.PostSummary
	Search     string
	SearchPath string
	AllPath    string
	MinePath   string
	LatestPath string
	OlderPath  string
	Email      string
	Token      string

	Message        string
	Draft          models.PostParams
	ReadingMinutes string
}
