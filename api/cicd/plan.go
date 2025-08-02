package cicd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"job/api/jira"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

func CreateCicdPlan(c *gin.Context) {
	var m model.CicdPlan
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	if m.ParentId > 0 {
		// 数据处理
		var content [][]string
		json.Unmarshal(m.Content, &content)

		projectExists := make(map[string]bool)
		componentExists := make(map[string]bool)
		reporterExists := make(map[string]bool)
		assigneeExists := make(map[string]bool)
		for _, keys := range content {
			projectKey := keys[0]
			issueKey := keys[1]
			// 项目
			if _, ok1 := projectExists[projectKey]; !ok1 {
				projectExists[projectKey] = true
				if value, ok2 := jira.PROJECT.Load(projectKey); ok2 {
					m.Projects = append(m.Projects, value.(string))
				}
			}
			// 模块
			if value, ok1 := jira.COMPONENT.Load(issueKey); ok1 {
				for _, component := range value.([]string) {
					if _, ok1 := componentExists[component]; !ok1 {
						componentExists[component] = true
						m.Components = append(m.Components, component)
					}
				}
			}
			// 类型
			if value, ok := jira.ISSUETYPE.Load(issueKey); ok {
				switch value.(string) {
				case "故事":
					m.Epics += 1
				case "新功能":
					m.Features += 1
				case "缺陷":
					m.Bugs += 1
				case "改进":
					m.Improves += 1
				case "任务", "子任务":
					m.Tasks += 1
				}
			}

			// 经办人
			if value, ok1 := jira.ASSIGNEE.Load(issueKey); ok1 {
				assignee := value.(string)
				if _, ok2 := assigneeExists[assignee]; !ok2 {
					assigneeExists[assignee] = true
					m.Assignees = append(m.Assignees, assignee)
				}
			}
			// 验收人：创建人 + 模块负责人
			if value, ok1 := jira.REPORTER.Load(issueKey); ok1 {
				reporter := value.(string)
				if _, ok2 := reporterExists[reporter]; !ok2 {
					reporterExists[reporter] = true
					m.Reporters = append(m.Reporters, reporter)
				}
			}
		}
	}
	fmt.Println(m.Deadline)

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

type customSort struct {
	i    []*jira.IssueResponse
	less func(i, j *jira.IssueResponse) bool
}

func (cs customSort) Len() int {
	return len(cs.i)
}
func (cs customSort) Less(i, j int) bool {
	return cs.less(cs.i[i], cs.i[j])
}
func (cs customSort) Swap(i, j int) {
	cs.i[i], cs.i[j] = cs.i[j], cs.i[i]
}

func GetCicdPlanById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.CicdPlan
	if err := orm.DB.Debug().Where(&model.CicdPlan{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	/* 对发布计划的类型、项目、模块进行排序 */
	// 获取issue key列表
	var issueKeys []string
	var content [][]string
	json.Unmarshal(m.Content, &content)
	for _, keys := range content {
		issueKeys = append(issueKeys, keys[1])
	}
	issues, err := jira.GetIssuesByKeys(issueKeys)
	// 排序：类型type,项目project.name,第一个模块components[0]
	sort.Stable(customSort{issues, func(i, j *jira.IssueResponse) bool {
		if i.Type != j.Type {
			return i.Type < j.Type
		}
		if i.Project["name"] != j.Project["name"] {
			return i.Project["name"] < j.Project["name"]
		}
		if len(i.Components) > 0 && len(j.Components) > 0 {
			if i.Components[0] != j.Components[0] {
				return i.Components[0] < j.Components[0]
			}
		}
		return false
	}})

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": issues,
			"total": len(issues),
		},
		"message": "OK",
	})
}

func GetCicdPlans(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 以里程碑作为统计基础
	var cnt int
	if err := orm.DB.Model(&model.CicdPlan{}).Where(&model.CicdPlan{ParentId: -1}).Where(p.Where).
		Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var parentList []*model.CicdPlan
	if err := orm.DB.Where(&model.CicdPlan{ParentId: -1}).Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&parentList).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 里程碑单条记录
	var parentItem = make(map[int]*model.CicdPlan)
	// 里程碑id列表
	var parentIds []int
	for _, parent := range parentList {
		parentItem[parent.ID] = parent
		parentIds = append(parentIds, parent.ID)
		// 初始化children
		parent.Children = make([]*model.CicdPlan, 0)
	}

	// 获取里程碑id对应的发布计划列表
	var planList []*model.CicdPlan
	if err := orm.DB.Where("parent_id in (?)", parentIds).Find(&planList).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 处理
	for _, plan := range planList {
		// 子发布计划
		parentItem[plan.ParentId].Children = append(parentItem[plan.ParentId].Children, plan)
		// 统计
		parentItem[plan.ParentId].Features += plan.Features
		parentItem[plan.ParentId].Bugs += plan.Bugs
		parentItem[plan.ParentId].Improves += plan.Improves
		parentItem[plan.ParentId].Tasks += plan.Tasks
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": parentList,
			"total": cnt,
		},
		"message": "OK",
	})
}

func DeleteCicdPlan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.CicdPlan
	if err := orm.DB.Where(&model.CicdPlan{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := orm.DB.Debug().Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func UpdateCicdPlan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.CicdPlan
	if err := orm.DB.Where(&model.CicdPlan{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}
