package jira

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// 项目映射关系缓存
var (
	ISSUETYPE = sync.Map{} // Issue类型
	PROJECT   = sync.Map{} // 项目
	COMPONENT = sync.Map{} // 模块
	ASSIGNEE  = sync.Map{} // 经办人
	REPORTER  = sync.Map{} // 报告人：创建人 + 模块负责人
)

// 获取所有项目列表
func GetProjects(c *gin.Context) {
	client, err := NewClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	projectList, _, err := client.Project.GetList()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	type item struct {
		ID   string `json:"id"`
		Key  string `json:"key"`
		Name string `json:"name"`
	}
	var items []item
	for _, project := range *projectList {
		items = append(items, item{
			ID:   project.ID,
			Key:  project.Key,
			Name: project.Name,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": items,
			"total": len(items),
		},
		"message": "OK",
	})
}

// 获取项目所有打开问题
func GetProjectIssues(c *gin.Context) {
	projectKey := c.Param("projectKey")
	/* project := c.Query("project")
	if project == "" {
		errno.Abort(v.ErrBind, errors.New("参数project[格式：project_name（project_key）]不能为空"), c)
		return
	} */

	client, err := NewClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	jql := fmt.Sprintf("project = %s AND resolution = Unresolved", projectKey)
	// jql = `project = SPZN AND (史诗链接 = SPZN-86 AND issuetype in (事务性工作, 产品功能, 缺陷)) ORDER BY 等级 ASC`
	// jql = `project = SPZN AND (交付项目 = 雪蕾化妆 OR issueFunction in subtasksOf("交付项目 = 雪蕾化妆"))`
	issueList, err := GetAllIssues(client, jql)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	type item struct {
		ID       string `json:"id"`
		Key      string `json:"key"`
		Name     string `json:"name"`
		Summary  string `json:"summary"`
		Creator  string `json:"creator"`
		Assignee string `json:"assignee"`
	}
	var items []item
	for _, issue := range issueList {
		// 经办人
		assignee := "未分配"
		if issue.Fields.Assignee != nil {
			assignee = issue.Fields.Assignee.DisplayName
		}
		items = append(items, item{
			ID:       issue.ID,
			Key:      issue.Key,
			Name:     showSubstr(issue.Fields.Summary, 20),
			Summary:  issue.Fields.Summary,
			Creator:  issue.Fields.Creator.DisplayName,
			Assignee: assignee,
		})

		// 模块
		components := make([]string, 0)
		for _, comp := range issue.Fields.Components {
			components = append(components, comp.Name)
		}
		// 缓存
		ISSUETYPE.Store(issue.Key, issue.Fields.Type.Name)
		PROJECT.Store(projectKey, projectKey)
		COMPONENT.Store(issue.Key, components)
		REPORTER.Store(issue.Key, issue.Fields.Creator.DisplayName)
		ASSIGNEE.Store(issue.Key, assignee)
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": items,
			"total": len(items),
		},
		"message": "OK",
	})
}

// 获取项目所有打开问题
func GetRapidViewIssues(c *gin.Context) {
	query := c.Query("query")
	if query == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数query不能为空"), c)
		return
	}
	/* queryBytes, err := base64.StdEncoding.DecodeString(query)
	if err != nil {
		errno.Abort(v.ErrDataParse, err, c)
		return
	} */

	issues, err := GetRapidViewIssuesList(query)
	if err != nil {
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": issues,
			"total": len(issues),
		},
		"message": "OK",
	})
}

func showSubstr(s string, l int) string {
	if len(s) <= l {
		return s
	}
	ss, sl, rl, rs := "", 0, 0, []rune(s)
	for _, r := range rs {
		rint := int(r)
		if rint < 128 {
			rl = 1
		} else {
			rl = 2
		}

		if sl+rl > l {
			break
		}
		sl += rl
		ss += string(r)
	}
	return ss + "..."
}

type RapidViewIssuesResponse struct {
	ID       string `json:"id"`
	Key      string `json:"key"`
	Name     string `json:"name"`
	Summary  string `json:"summary"`
	Creator  string `json:"creator"`
	Assignee string `json:"assignee"`
}

func GetRapidViewIssuesList(query string) (issues []RapidViewIssuesResponse, err error) {
	client, err := NewClient()
	if err != nil {
		return
	}

	issueList, err := GetAllIssues(client, query)
	if err != nil {
		return
	}

	for _, issue := range issueList {
		// 经办人
		assignee := "未分配"
		if issue.Fields.Assignee != nil {
			assignee = issue.Fields.Assignee.DisplayName
		}
		// fmt.Println(issue.Fields.Summary, issue.Fields.Status.Name, assignee)
		issues = append(issues, RapidViewIssuesResponse{
			ID:       issue.ID,
			Key:      issue.Key,
			Name:     showSubstr(issue.Fields.Summary, 80),
			Summary:  issue.Fields.Summary,
			Creator:  issue.Fields.Creator.DisplayName,
			Assignee: assignee,
		})
	}

	return
}

type IssueResponse struct {
	Key        string            `json:"key"`
	Summary    string            `json:"summary"`
	Type       string            `json:"type"`
	Project    map[string]string `json:"project"`
	Components []string          `json:"components"`
	Creator    string            `json:"creator"`
	Assignee   string            `json:"assignee"`
	Reporter   string            `json:"reporter"`
}

// 通过issueKey获取issue列表
func GetIssuesByKeys(keys []string) (issues []*IssueResponse, err error) {
	client, err := NewClient()
	if err != nil {
		return
	}

	jql := fmt.Sprintf("issuekey in (%s)", strings.Join(keys, ","))
	issueList, err := GetAllIssues(client, jql)
	if err != nil {
		return
	}

	for _, issue := range issueList {
		// 类型
		issueType := issue.Fields.Type.Name
		if issueType == "子任务" {
			issueType = "任务"
		}
		// 模块
		components := make([]string, 0)
		for _, comp := range issue.Fields.Components {
			components = append(components, comp.Name)
		}
		// 经办人
		assignee := "未分配"
		if issue.Fields.Assignee != nil {
			assignee = issue.Fields.Assignee.DisplayName
		}

		issues = append(issues, &IssueResponse{
			Key:     issue.Key,
			Summary: issue.Fields.Summary,
			Type:    issueType,
			Project: map[string]string{
				"key":  issue.Fields.Project.Key,
				"name": issue.Fields.Project.Name,
			},
			Components: components,
			Creator:    issue.Fields.Creator.DisplayName,
			Assignee:   assignee,
			Reporter:   issue.Fields.Reporter.DisplayName,
		})
	}

	return
}

// 获取项目中的面板列表
func GetProjectBoards(c *gin.Context) {
	projectKey := c.Param("projectKey")

	client, err := NewClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	boardList, err := GetAllBoards(client, projectKey)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	/* var rows []struct {
		ID   int    `json:"id"`
		NAME string `json:"name"`
	}
	sql := `select ID as id, NAME as name from AO_60DB71_RAPIDVIEW
		where OWNER_USER_NAME = 'JIRAUSER10268' and SWIMLANE_STRATEGY = 'assignee' order by NAME`
	if err := orm.JIRADB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	} */

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": boardList,
			"total": len(boardList),
		},
		"message": "OK",
	})
}

type RapidBoardDataResponse struct {
	ColumnsData struct {
		RapidViewId int `json:"rapidViewId"`
		Columns     []struct {
			ID                   int      `json:"id"`
			Name                 string   `json:"name"`
			StatisticsFieldValue float64  `json:"statisticsFieldValue"`
			StatusIds            []string `json:"statusIds"`
		} `json:"columns"`
	} `json:"columnsData"`

	EntityData struct {
		Statuses map[string]struct {
			StatusName string `json:"statusName"`
		} `json:"statuses"`
		Types map[string]struct {
			TypeName string `json:"typeName"`
		} `json:"types"`
	} `json:"entityData"`

	EtagData struct {
		IssueCount  float64 `json:"issueCount"`
		LastUpdated int     `json:"lastUpdated"`
	} `json:"etagData"`

	IssuesData struct {
		Issues []struct {
			ID           int    `json:"id"`
			Key          string `json:"key"`
			ParentId     int    `json:"parentId"`
			ParentKey    string `json:"parentKey"`
			Summary      string `json:"summary"`
			TypeId       string `json:"typeId"`
			PriorityId   string `json:"priorityId"`
			Assignee     string `json:"assignee"`
			AssigneeName string `json:"assigneeName"`
			StatusId     string `json:"statusId"`
			TimeInColumn struct {
				EnteredStatus      int64 `json:"enteredStatus"`
				DurationPreviously int64 `json:"durationPreviously"`
			} `json:"timeInColumn"`
		} `json:"issues"`
	} `json:"issuesData"`
}

func GetProjectBoardAllData(c *gin.Context) {
	rapidViewId := c.Param("id")
	projectKey := c.Param("projectKey")

	response, err := GetRapidBoardAllData(rapidViewId, projectKey)
	if err != nil {
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	// 统计结果
	var result struct {
		Total  float64                `json:"total"`
		Type   map[string]interface{} `json:"type"`
		Status map[string]interface{} `json:"status"`
	}

	// 1.总数
	result.Total = response.EtagData.IssueCount
	// 2.统计类型: 需求（产品功能、事务性工作）, 缺陷（缺陷）, 测试（测试用例、测试计划）
	typeMap := make(map[string]string)
	for k, v := range response.EntityData.Types {
		switch v.TypeName {
		case "缺陷":
			typeMap[k] = "缺陷"
		case "测试用例", "测试计划":
			typeMap[k] = "测试"
		default:
			typeMap[k] = "需求"
		}
	}
	typeCount := make(map[string]int)
	for _, issue := range response.IssuesData.Issues {
		if _, ok := typeCount[typeMap[issue.TypeId]]; ok {
			typeCount[typeMap[issue.TypeId]] += 1
		} else {
			typeCount[typeMap[issue.TypeId]] = 1
		}
	}
	typeResult := make(map[string]interface{})
	for k, v := range typeCount {
		typeResult[k] = v
		if result.Total > 0 {
			typeResult[k+"%"] = decimal(float64(v) / result.Total * 100)
		} else {
			typeResult[k+"%"] = 0
		}
	}
	result.Type = typeResult
	// 3.状态状态
	statusResult := make(map[string]interface{})
	for _, col := range response.ColumnsData.Columns {
		statusResult[col.Name] = int(col.StatisticsFieldValue)
		if result.Total > 0 {
			statusResult[col.Name+"%"] = decimal(col.StatisticsFieldValue / result.Total * 100)
		} else {
			statusResult[col.Name+"%"] = 0
		}
	}
	result.Status = statusResult

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    result,
		"message": "OK",
	})
}

// 获取JIRA数据
func GetRapidBoardAllData(rapidView, projectKey string) (response RapidBoardDataResponse, err error) {
	url := fmt.Sprintf("%s/rest/greenhopper/1.0/xboard/work/allData.json?rapidViewId=%s&selectedProjectKey=%s", JiraServe, rapidView, projectKey)
	reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
	reqData.Header.Set("Content-Type", "application/json")
	reqData.Header.Set("Authorization", fmt.Sprintf("Bearer %s", JiraToken))
	client := &http.Client{}
	resData, err := client.Do(reqData)
	if err != nil {
		logger.Errorf("发送http请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"resBody": string(resBody),
			"err":     err,
		})
		return
	}

	return
}

type rapidViewsResponse struct {
	Views []struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Filter struct {
			ID    int    `json:"id"`
			Name  string `json:"name"`
			Query string `json:"query"`
			Owner struct {
				UserName    string `json:"userName"`
				DisplayName string `json:"displayName"`
			} `json:"owner"`
		} `json:"filter"`
	} `json:"views"`
	StartAt int `json:"startAt"`
	Total   int `json:"total"`
}

func GetRapidViews(c *gin.Context) {
	items, err := GetRapidViewsList()
	if err != nil {
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items":  items,
			"totoal": len(items),
		},
		"message": "OK",
	})
}

type RapidViewsResponse struct {
	Name  string `json:"name"`
	Query string `json:"query"`
}

func GetRapidViewsList() (views []RapidViewsResponse, err error) {
	url := fmt.Sprintf("%s/rest/greenhopper/1.0/rapidviews/viewsData", JiraServe)
	reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
	reqData.Header.Set("Content-Type", "application/json")
	reqData.Header.Set("Authorization", fmt.Sprintf("Bearer %s", JiraToken))
	client := &http.Client{}
	resData, err := client.Do(reqData)
	if err != nil {
		logger.Errorf("发送http请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	var response rapidViewsResponse
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"resBody": string(resBody),
			"err":     err,
		})
		return
	}

	for _, view := range response.Views {
		if view.Filter.Owner.UserName == "feijie" {
			views = append(views, RapidViewsResponse{
				Name:  view.Name,
				Query: view.Filter.Query,
			})
		}
	}

	return
}

func decimal(num float64) float64 {
	num, _ = strconv.ParseFloat(fmt.Sprintf("%.2f", num), 64)
	return num
}
