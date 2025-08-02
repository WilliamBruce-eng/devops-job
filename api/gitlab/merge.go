package gitlab

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	microUrl "Micro/util/url"
	"Micro/v"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
	gogitlab "github.com/xanzy/go-gitlab"
)

func GetMergeRequests(c *gin.Context) {
	p, err := microUrl.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&model.CicdMergeRequest{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []model.CicdMergeRequest
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": ml,
			"total": cnt,
		},
		"message": "OK",
	})
}

func CreateMergeRequest(c *gin.Context) {
	var body struct {
		Pid         string  `json:"pid" binding:"required"`
		Title       *string `json:"title" binding:"required"`
		Description *string `json:"description" binding:"required"`
		Branch      struct {
			Source *string `json:"source" binding:"required"`
			Target *string `json:"target" binding:"required"`
		} `json:"branch" binding:"required"`
		Reviewer []string `json:"reviewer" binding:"required"`
		URL      string   `json:"url"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	client, err := createGitlabClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 提取Reviewer id
	var reviewerIDs []int
	var reviewerNames []string
	ur := &userResult{}
	for _, r := range body.Reviewer {
		rs := strings.Split(r, "(")
		username := rs[0]
		nickname := rs[1]
		if err := ur.ListGitlabUsers(username); err != nil {
			logger.Error(fmt.Sprintf("获取用户(%s)gitlab用户ID失败：%s", username, err.Error()))
			continue
		}
		logger.Info(fmt.Sprintf("获取用户(%s)gitlab用户ID：%v", username, ur.Users))
		if len(ur.Users) > 0 {
			for _, user := range ur.Users {
				if user.Username == username {
					reviewerIDs = append(reviewerIDs, user.ID)
				}
			}
		}
		reviewerNames = append(reviewerNames, strings.Replace(nickname, ")", "", 1))
	}

	opt := &gogitlab.CreateMergeRequestOptions{
		Title:        body.Title,
		Description:  body.Description,
		SourceBranch: body.Branch.Source,
		TargetBranch: body.Branch.Target,
		ReviewerIDs:  &reviewerIDs,
	}
	mergeRequest, _, err := client.MergeRequests.CreateMergeRequest(body.Pid, opt, nil)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("调用client.MergeRequests.CreateMergeRequest()出错："+err.Error()), c)
		return
	}

	/* 数据入库 */
	var m = model.CicdMergeRequest{
		URL:          mergeRequest.WebURL,
		IID:          mergeRequest.IID,
		Title:        *body.Title,
		Description:  *body.Description,
		SourceBranch: *body.Branch.Source,
		TargetBranch: *body.Branch.Target,
		Reviewers:    reviewerNames,
		CreatedBy:    c.GetString("nickname"),
	}
	if err := orm.DB.Create(&m).Error; err != nil {
		logger.Error("mergeRequest信息入库失败：" + err.Error())
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func AcceptMergeRequest(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Pid     string  `json:"pid" binding:"required"`
		Message *string `json:"message"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	client, err := createGitlabClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	opt := &gogitlab.AcceptMergeRequestOptions{
		MergeCommitMessage: body.Message,
	}
	_, _, err = client.MergeRequests.AcceptMergeRequest(body.Pid, id, opt, nil)
	if err != nil {
		err = errors.New("调用client.MergeRequests.AcceptMergeRequest()出错：" + err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 关闭MR请求
func CloseMergeRequest(pid string, id int) (err error) {
	client, err := createGitlabClient()
	if err != nil {
		err = errors.New("创建gitlab客户端连接失败：" + err.Error())
		return
	}

	stateEvent := "close"
	opt := &gogitlab.UpdateMergeRequestOptions{
		StateEvent: &stateEvent,
	}
	_, _, err = client.MergeRequests.UpdateMergeRequest(pid, id, opt, nil)
	if err != nil {
		err = errors.New("调用client.MergeRequests.UpdateMergeRequest()出错：" + err.Error())
		return
	}

	return
}
