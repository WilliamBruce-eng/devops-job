package gitlab

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"job/api"
	"job/api/jenkins"
	"job/api/jira"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

type webhookRequest struct {
	ObjectKind string `json:"object_kind"`
	Ref        string `json:"ref"`
	After      string `json:"after"`
	User       struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Username string `json:"username"`
	} `json:"user"`
	Project struct {
		Name              string `json:"name"`
		Namespace         string `json:"namespace"`
		PathWithNamespace string `json:"path_with_namespace"`
		GitHttpUrl        string `json:"git_http_url"`
	} `json:"project"`
	Commits []struct {
		Author struct {
			Name string `json:"name"`
		} `json:"author"`
		Message   string    `json:"message"`
		Timestamp time.Time `json:"timestamp"`
	} `json:"commits"`
	ObjectAttributes struct {
		URL         string `json:"url"`
		Description string `json:"description"`
		// merge_request
		IID          int    `json:"iid"`
		Title        string `json:"title"`
		SourceBranch string `json:"source_branch"`
		TargetBranch string `json:"target_branch"`
		State        string `json:"state"`
		LastCommit   struct {
			Message string `json:"message"`
			Title   string `json:"title"`
			Author  struct {
				Name  string `json:"name"`
				Email string `json:"email"`
			} `json:"author"`
		} `json:"last_commit"`
		// review note
		Type      string `json:"type"`
		Note      string `json:"note"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	} `json:"object_attributes"`
	MergeRequest struct {
		URL        string `json:"url"`
		LastCommit struct {
			Author struct {
				Name  string `json:"name"`
				Email string `json:"email"`
			} `json:"author"`
		} `json:"last_commit"`
	} `json:"merge_request"`
}

func HandleWebhook(c *gin.Context) {
	var wr webhookRequest
	if err := c.Bind(&wr); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	switch wr.ObjectKind {
	case "push":
		if wr.After == "0000000000000000000000000000000000000000" {
			// 该情况为merge合并删除源分支，跳过
			c.JSON(http.StatusOK, gin.H{
				"code":    20000,
				"message": "OK",
			})
			return
		}

		var authors []string
		var messages []string
		for _, commit := range wr.Commits {
			authors = append(authors, commit.Author.Name)
			messages = append(messages, commit.Message)
		}
		var j = jenkins.JobBuild{
			BuildMode: wr.ObjectKind,
			GitUrl:    wr.Project.GitHttpUrl,
			Branch:    strings.Replace(wr.Ref, "refs/heads/", "", 1),
			Authors:   authors,
			Messages:  messages,
		}
		if err := j.WebhookJobBuild(); err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

	case "merge_request":
		// 获取或创建MergeRequest记录
		var m = model.CicdMergeRequest{
			IID:          wr.ObjectAttributes.IID,
			URL:          wr.ObjectAttributes.URL,
			Title:        wr.ObjectAttributes.Title,
			Description:  wr.ObjectAttributes.Description,
			SourceBranch: wr.ObjectAttributes.SourceBranch,
			TargetBranch: wr.ObjectAttributes.TargetBranch,
			CreatedBy:    wr.User.Name,
			State:        wr.ObjectAttributes.State,
		}
		if err := orm.DB.Where(&model.CicdMergeRequest{URL: wr.ObjectAttributes.URL}).FirstOrCreate(&m).Error; err != nil {
			logger.Error("获取或创建MergeRequest记录状态失败：" + err.Error())
		}

		switch wr.ObjectAttributes.State {
		case "opened":
			// 更新reviewers
			reviewers, err := wr.getReviewers()
			if err == nil && len(reviewers) > 0 {
				m.Reviewers = reviewers
				if err := orm.DB.Save(&m).Error; err != nil {
					logger.Error("更新MergeRequest reviewers信息失败：" + err.Error())
				}
			}

			// 发起构建任务进行自动化测试
			var j = jenkins.JobBuild{
				BuildMode: wr.ObjectKind,
				GitUrl:    wr.Project.GitHttpUrl,
				Branch:    wr.ObjectAttributes.SourceBranch, // 注意：这里是对源分支编译进行自动化测试，不是目标分支
				Authors:   []string{wr.ObjectAttributes.LastCommit.Author.Name},
				Messages:  []string{wr.ObjectAttributes.LastCommit.Message},
			}
			if err := j.WebhookJobBuild(); err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			// 给Reviewer发送钉钉通知
			if err := wr.sentMessageToReviewer(reviewers); err != nil {
				logger.Error(err)
			}

		case "closed", "merged":
			// 更新MergeRequest记录状态
			m.MergedBy = wr.User.Name
			m.State = wr.ObjectAttributes.State
			if err := orm.DB.Save(&m).Error; err != nil {
				logger.Error("更新MergeRequest记录状态失败：" + err.Error())
			}
			// 发送通知
			if err := wr.sendFeedbackToRequestor(); err != nil {
				logger.Error(err)
			}

		default:
			logger.Error("merge状态：" + wr.ObjectAttributes.State)
		}

	case "note":
		// 创建jira issue
		var issueURL string
		var jr = &jira.IssueRequest{
			Summary:      wr.ObjectAttributes.Note,
			TypeId:       "10100", // 10100-缺陷,10005-改进,10006-新功能
			ProjectId:    "10128", // 10128-EIMOS缺陷管理列表,10132-硕磐智能
			PriorityId:   "2",     // 1-Highest,2-高,3-中,4-低,5-Lowest
			Description:  wr.ObjectAttributes.Description + "\n" + wr.ObjectAttributes.URL,
			AssigneeName: wr.User.Username,
		}
		issue, err := jr.Create()
		if err != nil {
			logger.Error("创建Jira Issue失败：" + err.Error())
		} else {
			issueURL = fmt.Sprintf("%s/browse/%s", jira.JiraServe, issue.Key)
		}

		// 发送Issue缺陷钉钉通知
		if err := wr.sendIssueMessageToCommiter(issueURL); err != nil {
			logger.Error(err)
		}

		// 数据入库
		if err := wr.storeCodeReview(issue.ID, issueURL, jr); err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 获取reviewers
func (wr webhookRequest) getReviewers() (reviewers []string, err error) {
	// 1.先从gitlab merge_request信息中获取
	client, err := createGitlabClient()
	if err != nil {
		err = errors.New("创建gitlab client失败：" + err.Error())
		return
	}
	mr, _, err := client.MergeRequests.GetMergeRequest(wr.Project.PathWithNamespace, wr.ObjectAttributes.IID, nil, nil)
	if err == nil {
		for _, review := range mr.Reviewers {
			reviewers = append(reviewers, review.Name)
		}
	} else {
		logger.Error("从gitlab merge_request信息中获取reviewer信息失败：" + err.Error())
	}

	if len(reviewers) > 0 {
		return
	}

	// 2.从cmdb中获取：若未配置reviewer，则获取应用负责人
	// 通过giturl获取应用信息
	url := fmt.Sprintf("%s/v1/openapi/repository/appinfo?repository=%s", cmdbServe, wr.Project.GitHttpUrl)
	reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
	reqData.Header.Set("Content-Type", "application/json")
	httpClient := &http.Client{}
	resData, err := httpClient.Do(reqData)
	if err != nil {
		err = errors.New("发送http请求失败：" + err.Error())
		return
	}
	defer resData.Body.Close()

	var response struct {
		Data struct {
			Reviewer []string `json:"reviewer"`
			SO       []string `json:"so"`
		} `json:"data"`
	}
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		err = errors.New("接口返回数据序列化失败：" + err.Error())
	}

	if len(response.Data.Reviewer) > 0 {
		for _, reviewer := range response.Data.Reviewer {
			rs := strings.Split(reviewer, "(")
			reviewers = append(reviewers, strings.Replace(rs[1], ")", "", 1))
		}
	} else if len(response.Data.SO) > 0 {
		for _, so := range response.Data.SO {
			ss := strings.Split(so, "(")
			reviewers = append(reviewers, strings.Replace(ss[1], ")", "", 1))
		}
	}

	return
}

// mergeRequest信息入库
func (wr webhookRequest) storeCodeReview(issueId, issueURL string, issue *jira.IssueRequest) (err error) {
	// 根据merge_request url获取merge_request记录ID
	var mr model.CicdMergeRequest
	if err = orm.DB.Select("id").Where(&model.CicdMergeRequest{URL: wr.MergeRequest.URL}).First(&mr).Error; err != nil {
		err = errors.New("获取merge_request记录ID失败：" + err.Error())
		return
	}

	// issue信息
	issueData := map[string]string{
		"id":       issueId,
		"url":      issueURL,
		"type":     issue.TypeId,
		"priority": issue.PriorityId,
	}
	issueByte, _ := json.Marshal(issueData)
	// CodeView信息入库
	var cv = model.CicdCodeReview{
		MergeId:     mr.ID,
		Note:        wr.ObjectAttributes.Note,
		Description: wr.ObjectAttributes.Description,
		URL:         wr.ObjectAttributes.URL,
		Issue:       issueByte,
		Reviewer:    wr.User.Name,
		CreatedAt:   wr.ObjectAttributes.CreatedAt,
		UpdatedAt:   wr.ObjectAttributes.UpdatedAt,
	}
	if err = orm.DB.Create(&cv).Error; err != nil {
		err = errors.New("CodeView信息入库失败：" + err.Error())
		return
	}

	return
}

// 给Reviewer发送钉钉通知提醒代码REVIEW
func (wr webhookRequest) sentMessageToReviewer(reviewers []string) (err error) {
	// 1.获取Reviewer钉钉userId
	var userIds []*string
	for _, name := range reviewers {
		userId, err := api.GetUserDingtalkUserId(name)
		if err != nil {
			logger.Error(fmt.Sprintf("获取Reviewer(%s)对应的钉钉userId失败：%s", name, err.Error()))
			continue
		}
		userIds = append(userIds, &userId)
	}

	if len(userIds) > 0 {
		// 2.发送钉钉通知
		title := fmt.Sprintf("【代码REVIEW】%s申请合并分支", wr.User.Name)
		text := fmt.Sprintf(`
#### %s
---
- **标题:**  %s <br>
- **描述:**  %s <br>
- **应用:**  %s <br>
- **请求:**  merge %s into %s`,
			title, wr.ObjectAttributes.Title, wr.ObjectAttributes.Description,
			wr.Project.PathWithNamespace, wr.ObjectAttributes.SourceBranch, wr.ObjectAttributes.TargetBranch)
		singleURL := fmt.Sprintf("dingtalk://dingtalkclient/page/link?url=%s&pc_slide=false", url.QueryEscape(wr.ObjectAttributes.URL+"/diffs"))

		ding := &api.DingtalkRobotSampleActionCard{
			Title:       title,
			Text:        text,
			SingleTitle: "代码REVIEW & 分支合并",
			SingleURL:   singleURL,
		}
		if err = ding.SendSampleActionCard(userIds); err != nil {
			err = errors.New("发送钉钉通知失败：" + err.Error())
		}
	} else {
		err = errors.New("Reviewer对应的钉钉userId为空，未能发送钉钉通知")
	}

	return
}

// 给Merge申请人发送钉钉通知反馈Merge结果
func (wr webhookRequest) sendFeedbackToRequestor() (err error) {
	// 1.获取钉钉userId
	var userIds []*string
	userId, err := api.GetUserDingtalkUserId(wr.User.Name)
	if err != nil {
		logger.Error(fmt.Sprintf("获取MergeRequestor(%s)对应的钉钉userId失败：%s", wr.User.Name, err.Error()))
	}
	userIds = append(userIds, &userId)

	// 2.发送钉钉通知
	if len(userIds) > 0 {
		var color string
		switch wr.ObjectAttributes.State {
		case "merged":
			color = "#2FD163"
		case "closed":
			color = "#FF4D4F"
		default:
			color = "#A7A8AD"
		}
		title := fmt.Sprintf("【%s】合并分支申请结果反馈", strings.ToUpper(wr.ObjectAttributes.State))
		text := fmt.Sprintf(`
#### <font color="%s">%s</font>
---
- **标题:**  %s <br>
- **描述:**  %s <br>
- **应用:**  %s <br>
- **请求:**  merge %s into %s`,
			color, title, wr.ObjectAttributes.Title, wr.ObjectAttributes.Description,
			wr.Project.PathWithNamespace, wr.ObjectAttributes.SourceBranch, wr.ObjectAttributes.TargetBranch)
		singleURL := fmt.Sprintf("dingtalk://dingtalkclient/page/link?url=%s&pc_slide=false", url.QueryEscape(wr.ObjectAttributes.URL))

		ding := &api.DingtalkRobotSampleActionCard{
			Title:       title,
			Text:        text,
			SingleTitle: "查看详情",
			SingleURL:   singleURL,
		}
		if err = ding.SendSampleActionCard(userIds); err != nil {
			err = errors.New("发送钉钉通知失败：" + err.Error())
		}
	} else {
		err = errors.New("Reviewer对应的钉钉userId为空，未能发送钉钉通知")
	}

	return
}

// 给commiter发送Jira缺陷通知
func (wr webhookRequest) sendIssueMessageToCommiter(issueURL string) (err error) {
	// 1.获取钉钉userId
	var commiter = wr.MergeRequest.LastCommit.Author.Name
	var userIds []*string
	userId, err := api.GetUserDingtalkUserId(commiter)
	if err != nil {
		logger.Error(fmt.Sprintf("获取Commiter(%s)对应的钉钉userId失败：%s", commiter, err.Error()))
	}
	userIds = append(userIds, &userId)

	// 2.发送钉钉通知
	if len(userIds) > 0 {
		var text string
		title := fmt.Sprintf("【ISSUE】来自代码REVIEW")
		if wr.ObjectAttributes.Note == wr.ObjectAttributes.Description {
			text = fmt.Sprintf(`
#### %s
---
- **概要:**  %s <br>
- **应用:**  %s <br>
- **Reviewer:**  %s`,
				title, wr.ObjectAttributes.Note, wr.Project.PathWithNamespace, wr.User.Name)
		} else {
			text = fmt.Sprintf(`
#### %s
---
- **概要:**  %s <br>
- **描述:**  %s <br>
- **应用:**  %s <br>
- **Reviewer:**  %s`,
				title, wr.ObjectAttributes.Note, wr.ObjectAttributes.Description, wr.Project.PathWithNamespace, wr.User.Name)
		}
		singleURL := fmt.Sprintf("dingtalk://dingtalkclient/page/link?url=%s&pc_slide=false", url.QueryEscape(issueURL))

		ding := &api.DingtalkRobotSampleActionCard{
			Title:       title,
			Text:        text,
			SingleTitle: "立即处理",
			SingleURL:   singleURL,
		}
		if err = ding.SendSampleActionCard(userIds); err != nil {
			err = errors.New("发送钉钉通知失败：" + err.Error())
		}
	}

	return
}
