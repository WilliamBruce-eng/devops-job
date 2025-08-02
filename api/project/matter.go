package project

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"job/api/jira"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

func CreateProjectMilestoneMatter(c *gin.Context) {
	var m model.ProjectMilestoneMatter
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	m.BaseModel.Bind(c, "c")
	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

func GetProjectMilestoneMatterById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectMilestoneMatter
	if err := orm.DB.Where(&model.ProjectMilestoneMatter{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 判断完成标准是否为交付输出件
	var standard struct {
		Type       string `json:"type"`
		DocumentId int    `json:"document_id"`
	}
	json.Unmarshal(m.Standard, &standard)
	if standard.Type == "document" {
		// 获取输出件信息
		var pd model.ProjectDocument
		if err := orm.DB.Where(&model.ProjectDocument{ID: standard.DocumentId}).First(&pd).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		m.Document, _ = json.Marshal(pd)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

type milestone struct {
	Title   string `json:"title"`
	Matters []struct {
		ID          int    `json:"id"`           // 里程碑任务ID
		Label       string `json:"label"`        // 里程碑任务名称
		RoleId      int    `json:"role_id"`      // 项目角色ID
		User        string `json:"user"`         // 用户: userid(nickname)
		Complated   bool   `json:"complated"`    // 是否完成
		DocumentURL string `json:"document_url"` // 输出件地址
	} `json:"matters"`
	Dateline time.Time `json:"dateline"`
}

// 我的待办
func getUserPendingMatters(m model.Project, user string) (err error) {
	var milestones []milestone
	if err = json.Unmarshal(m.Milestone.Milestones, &milestones); err != nil {
		return
	}

	for _, milestone := range milestones {
		for _, matter := range milestone.Matters {
			if matter.User == user {

			}
		}
	}

	return
}

func GetProjectMilestoneMatters(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []*model.ProjectMilestoneMatter
	var cnt int
	if err := orm.DB.Model(&model.ProjectMilestoneMatter{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	for _, m := range ml {
		// 判断完成标准是否为交付输出件
		var standard struct {
			Type       string `json:"type"`
			DocumentId int    `json:"document_id"`
		}
		json.Unmarshal(m.Standard, &standard)
		if standard.Type == "document" {
			// 获取输出件信息
			var pd model.ProjectDocument
			if err := orm.DB.Where(&model.ProjectDocument{ID: standard.DocumentId}).First(&pd).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			m.Document, _ = json.Marshal(pd)
		}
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

func DeleteProjectMilestoneMatter(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectMilestoneMatter
	if err := orm.DB.Where(&model.ProjectMilestoneMatter{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func UpdateProjectMilestoneMatter(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectMilestoneMatter
	if err := orm.DB.Where(&model.ProjectMilestoneMatter{ID: id}).First(&m).Error; err != nil {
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
		"data":    m,
		"message": "OK",
	})
}

// 获取里程碑任务项清单
// 包含：里程碑任务、项目任务（L1）、JIRA任务
func GetProjectMattersById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	type item struct {
		Value    interface{} `json:"value"`
		Label    string      `json:"label"`
		Leaf     bool        `json:"leaf"`
		Detail   interface{} `json:"detail"` // 依赖项目里程碑详情; JIRA任务详情
		Children []*item     `json:"children"`
	}

	// 1.获取公共里程碑任务和项目(id)对应的私有里程碑任务
	var pmml []model.ProjectMilestoneMatter
	if err := orm.DB.Model(&model.ProjectMilestoneMatter{}).Where(&model.ProjectMilestoneMatter{Type: "public"}).
		Or("type = 'private' and ? = any(project_ids)", id).Find(&pmml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	publicMatters := make([]*item, 0)
	privateMatters := make([]*item, 0)
	for _, pmm := range pmml {
		if pmm.Type == "public" {
			publicMatters = append(publicMatters, &item{
				Value: pmm.ID,
				Label: pmm.Name,
				Leaf:  true,
			})
		} else {
			privateMatters = append(privateMatters, &item{
				Value: pmm.ID,
				Label: pmm.Name,
				Leaf:  true,
			})
		}
	}
	matter := &item{
		Value:    "matter",
		Label:    "里程碑任务",
		Leaf:     false,
		Children: []*item{},
	}
	matter.Children = append(matter.Children, &item{
		Value:    "public",
		Label:    "标准任务",
		Leaf:     false,
		Children: publicMatters,
	})
	matter.Children = append(matter.Children, &item{
		Value:    "private",
		Label:    "私有任务",
		Leaf:     false,
		Children: privateMatters,
	})

	// 2.获取其他项目L1及任务
	var projects []struct {
		ID         int             `json:"id"`
		Name       string          `json:"name"`
		Owner      string          `json:"owner"`
		Milestones json.RawMessage `json:"milestones"`
	}
	var sql = `select p.id, p.name, p.owner, pm.milestones from job_projects p, job_project_milestones pm 
		where p.id = pm.project_id and p.id <> ? and p.archived = false and pm.release = true`
	if err := orm.DB.Raw(sql, id).Scan(&projects).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	project := &item{
		Value:    "project",
		Label:    "项目任务 (L1)",
		Leaf:     false,
		Children: []*item{},
	}
	for _, p := range projects {
		var milestones []struct {
			Title   string `json:"title"`
			Matters []struct {
				Key      string    `json:"key"`
				ID       int       `json:"id"`
				Label    string    `json:"label"`
				RoleId   int       `json:"role_id"`
				User     string    `json:"user"`
				Dateline time.Time `json:"dateline"`
			} `json:"matters"`
			Dateline time.Time `json:"dateline"`
		}
		json.Unmarshal(p.Milestones, &milestones)

		milestoneItems := make([]*item, 0)
		for _, milestone := range milestones {
			milestoneItem := &item{
				Value: milestone.Title,
				Label: milestone.Title,
				Leaf:  false,
				Detail: map[string]interface{}{
					"dateline": milestone.Dateline,
				},
				Children: []*item{},
			}

			for _, matter := range milestone.Matters {
				milestoneItem.Children = append(milestoneItem.Children, &item{
					Value: matter.ID,
					Label: matter.Label,
					Leaf:  false,
					Detail: map[string]interface{}{
						"project":   p.Name,
						"milestone": milestone.Title,
						"key":       matter.Key,
						"user":      matter.User,
						"dateline":  matter.Dateline,
					},
				})
			}

			milestoneItems = append(milestoneItems, milestoneItem)
		}

		project.Children = append(project.Children, &item{
			Value: p.ID,
			Label: p.Name,
			Leaf:  false,
			Detail: map[string]interface{}{
				"owner": p.Owner,
			},
			Children: milestoneItems,
		})
	}

	// 3.获取JIRA任务
	rapidView := c.Query("rapidView")
	projectKey := c.Query("projectKey")
	jiraIssue := &item{
		Value:    "jira",
		Label:    "JIRA任务",
		Leaf:     false,
		Children: []*item{},
	}
	result, err := jira.GetRapidBoardAllData(rapidView, projectKey)
	if err != nil {
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}
	for _, issue := range result.IssuesData.Issues {
		if issue.ParentId == 0 {
			jiraIssue.Children = append(jiraIssue.Children, &item{
				Value: issue.Key,
				Label: issue.Summary,
				Leaf:  true,
				Detail: map[string]interface{}{
					"assignee":     issue.Assignee,
					"assigneeName": issue.AssigneeName,
				},
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": []*item{matter, project, jiraIssue},
		},
		"message": "OK",
	})
}
