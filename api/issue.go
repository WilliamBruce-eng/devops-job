package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"job/api/jira"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

func CreateIssue(c *gin.Context) {
	var m model.Issue
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	// 创建Jira issue
	ir := jira.IssueRequest{
		ProjectId:    "SPZN",
		Summary:      m.Title,
		Description:  m.Description,
		TypeId:       m.Type,
		PriorityId:   m.Priority, // 2高、3中、4低
		AssigneeName: "xiangjing",
		EpicKey:      "SPZN-93",
		SprintId:     141,
	}

	issue, err := ir.Create()
	if err != nil {
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}
	fmt.Println(issue)

	m.IssueId = issue.ID
	m.IssueKey = issue.Key
	m.BaseModel.Bind(c, "c")
	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func GetIssueById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Issue
	if err := orm.DB.Where(&model.Issue{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

func GetIssues(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 系统
	sid := c.DefaultQuery("service", "0")
	if sid != "0" {
		p.Where += " service = " + sid
	}

	var ml []model.Issue
	var cnt int
	if err := orm.DB.Model(&model.Issue{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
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

func DeleteIssue(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Issue
	if err := orm.DB.Where(&model.Issue{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := tx.Delete(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if err := jira.Delete(m.IssueId); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func UpdateIssue(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Issue
	if err := orm.DB.Where(&model.Issue{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	// 开启事务
	tx := orm.DB.Begin()

	m.BaseModel.Bind(c, "u")
	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	data := map[string]interface{}{
		"fields": map[string]interface{}{
			"summary":     m.Title,
			"description": m.Description,
			"priority":    m.Priority,
		},
	}
	if err := jira.Update(m.IssueId, data); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func GetIssueTransitions(c *gin.Context) {
	issueId := c.Param("id")

	client, err := jira.NewClient()
	if err != nil {
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	transitions, response, err := client.Issue.GetTransitions(issueId)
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
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    transitions,
		"message": "OK",
	})
}

func PatchIssue(c *gin.Context) {
	_, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Issue
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := orm.DB.Model(&m).Update(&model.Issue{Status: m.Status, ResponseContent: m.ResponseContent,
		PlannedDate: m.PlannedDate, ResponsedAt: time.Now()}).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}
