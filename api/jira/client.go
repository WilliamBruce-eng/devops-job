package jira

import gojira "github.com/andygrunwald/go-jira"

var (
	JiraServe = "http://jira.boulderaitech.com"
	JiraToken = ""
)

func NewClient() (client *gojira.Client, err error) {
	tp := gojira.BearerAuthTransport{
		Token: JiraToken,
	}
	client, err = gojira.NewClient(tp.Client(), JiraServe)

	return
}
