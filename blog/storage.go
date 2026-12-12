package main

import (
	"errors"

	"github.com/tramhq/tram/storage"
	"github.com/tramhq/tram/storage/s3"
)

func attachmentStore(lookup func(string) (string, bool), defaultRoot string) (storage.Store, error) {
	root, local := lookup("BLOG_STORAGE_ROOT")
	remote := false
	setting := func(name string) string {
		value, set := lookup("BLOG_S3_" + name)
		remote = remote || set
		return value
	}
	cfg := s3.Config{
		Endpoint:     setting("ENDPOINT"),
		Bucket:       setting("BUCKET"),
		Region:       setting("REGION"),
		AccessKey:    setting("ACCESS_KEY"),
		SecretKey:    setting("SECRET_KEY"),
		SessionToken: setting("SESSION_TOKEN"),
	}
	if remote {
		if local {
			return nil, errors.New("choose either BLOG_STORAGE_ROOT or BLOG_S3_*")
		}
		return s3.New(cfg)
	}
	if root == "" {
		if defaultRoot == "" {
			return nil, errors.New("BLOG_STORAGE_ROOT is required for local storage")
		}
		root = defaultRoot
	}
	return storage.Local{Root: root}, nil
}
