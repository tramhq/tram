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

// Schedules lists the workers started by the blog.
func Schedules() []jobs.Schedule {
	return []jobs.Schedule{digestSchedule(DigestTrigger())}
}

func digestSchedule(expression string) jobs.Schedule {
	if expression == OnPublication {
		return jobs.OnDemand(EditorDigest)
	}
	if expression == "drain" {
		return jobs.Drain(EditorDigest)
	}
	if expression == "" {
		expression = "0 8 * * *"
	}
	return jobs.Cron(expression, EditorDigest)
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
