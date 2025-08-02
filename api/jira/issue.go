package jira

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"

	"Micro/plugin/errno"
	"Micro/v"

	gojira "github.com/andygrunwald/go-jira"
	"github.com/gin-gonic/gin"
)

type IssueRequest struct {
	Summary      string `json:"summary" binding:"required"`
	Description  string `json:"description"`
	TypeId       string `json:"type_id" binding:"required"`
	ProjectId    string `json:"project_id" binding:"required"`
	PriorityId   string `json:"priority_id" binding:"required"`
	AssigneeName string `json:"assignee_name" binding:"required"`
	EpicKey      string `json:"epic_key" binding:"required"`
	SprintId     int    `json:"sprint_id"`
}

func CreateIssue(c *gin.Context) {
	var ir IssueRequest
	if err := c.Bind(&ir); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	issue, err := ir.Create()
	if err != nil {
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    issue,
		"message": "OK",
	})
}

func (ir *IssueRequest) Create() (issue *gojira.Issue, err error) {
	client, err := NewClient()
	if err != nil {
		return
	}

	i := &gojira.Issue{
		Fields: &gojira.IssueFields{
			Summary:     ir.Summary,
			Description: ir.Description,
			Type: gojira.IssueType{
				ID: ir.TypeId,
			},
			Project: gojira.Project{
				Key: ir.ProjectId,
			},
			Priority: &gojira.Priority{
				ID: ir.PriorityId,
			},
			Assignee: &gojira.User{
				Name: ir.AssigneeName,
			},
			Unknowns: map[string]interface{}{
				"customfield_10108": ir.EpicKey,
			},
		},
	}
	issue, response, err := client.Issue.Create(i)
	if err != nil {
		var errList []string
		var resBody struct {
			ErrorMessages []string          `json:"errorMessages"`
			Errors        map[string]string `json:"errors"`
		}
		s, _ := ioutil.ReadAll(response.Body)
		json.Unmarshal([]byte(s), &resBody)
		if len(resBody.Errors) > 0 {
			for k, v := range resBody.Errors {
				errList = append(errList, fmt.Sprintf("%s:%s", k, v))
			}
		} else if len(resBody.ErrorMessages) > 0 {
			errList = resBody.ErrorMessages
		}
		err = errors.New(strings.Join(errList, ";"))
		return
	}

	// 移动issue到指定sprint
	if ir.SprintId > 0 {
		_, err = client.Sprint.MoveIssuesToSprint(ir.SprintId, []string{issue.ID})
		if err != nil {
			err = errors.New("移动issue到指定sprint失败：" + err.Error())
			return
		}
	}

	return
}

func Delete(issueID string) (err error) {
	client, err := NewClient()
	if err != nil {
		return
	}

	_, err = client.Issue.Delete(issueID)

	return
}

func Update(issueID string, data map[string]interface{}) (err error) {
	client, err := NewClient()
	if err != nil {
		return
	}

	response, err := client.Issue.UpdateIssue(issueID, data)
	if err != nil {
		var errList []string
		var resBody struct {
			ErrorMessages []string          `json:"errorMessages"`
			Errors        map[string]string `json:"errors"`
		}
		s, _ := ioutil.ReadAll(response.Body)
		json.Unmarshal([]byte(s), &resBody)
		if len(resBody.Errors) > 0 {
			for k, v := range resBody.Errors {
				errList = append(errList, fmt.Sprintf("%s:%s", k, v))
			}
		} else if len(resBody.ErrorMessages) > 0 {
			errList = resBody.ErrorMessages
		}
		err = errors.New(strings.Join(errList, ";"))
	}

	return
}
