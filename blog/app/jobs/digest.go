package jobs

import (
	"os"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/jobs"
)

const OnPublication = "publication"

func DigestTrigger() string {
	return os.Getenv("BLOG_DIGEST_CRON")
}

var EditorDigest = jobs.Define("editor_digest", func(tx *app.Tx) error {
	activity, err := models.JournalActivity(tx)
	if err != nil {
		return err
	}
	if activity.Posts == 0 {
		return nil
	}
	return mailers.EditorDigest(activity).DeliverLater(tx)
})
