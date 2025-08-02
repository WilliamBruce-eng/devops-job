package jira

import (
	"encoding/json"

	"Micro/plugin/logger"
	"job/model"
	"job/orm"
)

type Job struct {
	EntryId int
}

func (j *Job) Run() {
	logger.Info("同步Reviewer生成的Jira Issue信息")

	// 从效能平台获取Review IssueID列表
	var crl []model.CicdCodeReview
	if err := orm.DB.Select("id,issue").Where("").Find(&crl).Error; err != nil {
		logger.Error("从效能平台获取Review IssueID列表失败：" + err.Error())
		return
	}

	if len(crl) > 0 {
		var issueIDs []string
		var issue struct {
			ID string `json:"id"`
		}
		for _, cr := range crl {
			json.Unmarshal(cr.Issue, &issue)
			issueIDs = append(issueIDs, issue.ID)
		}

		// 从jira系统获取issue信息
		type row struct {
			ID          int    `json:"id"`
			Issuetype   string `json:"issuetype"`
			Priority    string `json:"priority"`
			Issuestatus string `json:"issuestatus"`
		}
		var rows []row
		var sql = "select id,issuetype,priority,issuestatus from jiraissue where id in (?)"
		if err := orm.JIRADB.Raw(sql, issueIDs).Scan(&rows).Error; err != nil {
			logger.Error("从jira系统获取issue信息失败：" + err.Error())
		}

		// 更新效能平台issue信息
		for _, row := range rows {
			data := map[string]string{
				"type":     row.Issuetype,
				"priority": row.Priority,
			}
			dataByte, _ := json.Marshal(data)
			sql = "update job_cicd_code_reviews set issue = issue || ?::jsonb, updated_at = now() where issue->>'id' = ?"
			if err := orm.DB.Exec(sql, dataByte, row.ID).Error; err != nil {
				logger.Error("更新效能平台issue信息失败：" + err.Error())
			}
		}
	}
}
