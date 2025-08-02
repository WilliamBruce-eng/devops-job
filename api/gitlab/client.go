package gitlab

import (
	"fmt"

	"Micro/plugin/logger"

	gogitlab "github.com/xanzy/go-gitlab"
)

var (
	cmdbServe   = "http://127.0.0.1:8888"
	gitlabServe = "http://gitlab.boulderaitech.com"
	gitlabToken = "cLRZy42p8ZKzCsbvPuEe"
)

func createGitlabClient() (client *gogitlab.Client, err error) {
	client, err = gogitlab.NewClient(gitlabToken, gogitlab.WithBaseURL(gitlabServe+"/api/v4"))
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create client: %v", err))
	}

	return
}
