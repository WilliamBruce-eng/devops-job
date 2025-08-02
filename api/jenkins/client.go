package jenkins

import (
	"context"

	"github.com/bndr/gojenkins"
)

var (
	user         = "xiangjing"
	jenkinsServe = "http://jenkins.boulderaitech.com"
	token        = "11bb0b4e77effd993b1b6d3bb0ebd5d881"
	// jenkinsServe = "http://127.0.0.1:9003"
	// token        = "115c3e0608a380ed4c695daff198ef8575"
)

func createJenkinsClient() (*gojenkins.Jenkins, error) {
	ctx := context.Background()
	jenkins, err := gojenkins.CreateJenkins(nil, jenkinsServe, user, token).Init(ctx)

	return jenkins, err
}
