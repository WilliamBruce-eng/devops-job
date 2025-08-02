package stats

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/v"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

type statUserMilestoneMatterResult struct {
	Expired    []*matterInfo `json:"expired"`    // 已逾期
	Today      []*matterInfo `json:"today"`      // 今日待办
	Processing []*matterInfo `json:"processing"` // 进行中
	Last7      []*matterInfo `json:"last7"`      // 最近7天待办
	Complated  []*matterInfo `json:"complated"`  // 今日已处理
	Total      int           `json:"total"`      // 我的待办总计
}

type matterInfo struct {
	Index     int                       `json:"index"`     // 里程碑节点序号
	Level     int                       `json:"level"`     // 里程碑任务level
	Key       string                    `json:"key"`       // 里程碑任务节点Key
	ID        interface{}               `json:"id"`        // 里程碑任务ID或JIRA任务ID
	IDs       []interface{}             `json:"ids"`       // 级联ID
	Label     string                    `json:"label"`     // 里程碑任务名称
	Project   map[string]interface{}    `json:"project"`   // 项目信息
	Milestone map[string]interface{}    `json:"milestone"` // 里程碑信息
	Dateline  time.Time                 `json:"dateline"`  // 截止时间
	Days      float64                   `json:"days"`      // 已逾期天数
	Progress  model.ProjectProgressInfo `json:"progress"`  // 完成详情
	User      string                    `json:"user"`      // 责任人
}

// 统计指定用户里程碑任务数量
func StatMilestoneMattersByUser(c *gin.Context) {
	where := "archived = false"

	openConversationId := c.Query("openConversationId")
	if openConversationId != "" {
		where += fmt.Sprintf(" AND scenegroup = '%s'", strings.Replace(openConversationId, " ", "+", -1))
	} else {
		// 我参与的
		involved := c.Query("involved")
		if involved != "" {
			where += fmt.Sprintf(" AND ('%s' = ANY(members) OR owner like '%s:%%')", involved, involved)
		}
	}

	var ml []model.Project
	if err := orm.DB.Where(where).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	uid := c.GetInt("userid")
	smmr := &statUserMilestoneMatterResult{
		Expired:    make([]*matterInfo, 0),
		Today:      make([]*matterInfo, 0),
		Last7:      make([]*matterInfo, 0),
		Complated:  make([]*matterInfo, 0),
		Processing: make([]*matterInfo, 0),
		Total:      0,
	}

	for _, m := range ml {
		var pm model.ProjectMilestone
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID, Release: true}).First(&pm).Error; err != nil {
			continue
		}

		var milestones []struct {
			Title    string                   `json:"title"`
			Matters  []*model.MilestoneMatter `json:"matters"`
			Dateline time.Time                `json:"dateline"`
		}
		var progress model.ProjectProgress
		json.Unmarshal(pm.Milestones, &milestones)
		json.Unmarshal(m.Progress, &progress)

		for index, milestone := range milestones {
			smmr.statMatter(m.ID, m.Name, uid, index, milestone.Title, milestone.Matters, progress)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    smmr,
		"message": "OK",
	})
}

func (m *statUserMilestoneMatterResult) statMatter(projectId int, projectName string, uid,
	index int, title string, matters []*model.MilestoneMatter, progress model.ProjectProgress) {
	project := map[string]interface{}{
		"id":   projectId,
		"name": projectName,
	}
	milestone := map[string]interface{}{
		"index": index,
		"title": title,
	}
	for _, matter := range matters {
		users := strings.Split(matter.User, ":")
		userId, _ := strconv.Atoi(users[0])
		if userId == uid {
			key := matter.Key
			if value, ok := progress[key]; ok {
				switch value.Status {
				case "complated":
					// 今日已处理
					days := math.Floor(time.Now().Sub(value.UpdatedAt).Hours() / 24)
					if days == 0 {
						m.Complated = append(m.Complated, &matterInfo{
							Key:       matter.Key,
							ID:        matter.ID,
							IDs:       matter.IDs,
							Label:     matter.Label,
							Project:   project,
							Milestone: milestone,
							Dateline:  matter.Dateline,
							Days:      days,
							Progress:  value,
							User:      matter.User,
						})
						m.Total += 1
					}

				case "processing":
					m.Processing = append(m.Processing, &matterInfo{
						Key:       matter.Key,
						ID:        matter.ID,
						IDs:       matter.IDs,
						Label:     matter.Label,
						Project:   project,
						Milestone: milestone,
						Dateline:  matter.Dateline,
						Progress:  value,
						User:      matter.User,
					})
					m.Total += 1

				default:
					// 任务未设置截止时间时year为1，跳过
					if matter.Dateline.Year() != 1 {
						days := math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
						if days > 0 {
							// 已逾期
							m.Expired = append(m.Expired, &matterInfo{
								Key:       matter.Key,
								ID:        matter.ID,
								IDs:       matter.IDs,
								Label:     matter.Label,
								Project:   project,
								Milestone: milestone,
								Dateline:  matter.Dateline,
								Days:      days,
								User:      matter.User,
							})
							m.Total += 1
						} else if days == 0 {
							// 今日待办
							m.Today = append(m.Today, &matterInfo{
								Key:       matter.Key,
								ID:        matter.ID,
								IDs:       matter.IDs,
								Label:     matter.Label,
								Project:   project,
								Milestone: milestone,
								Dateline:  matter.Dateline,
								Days:      days,
								User:      matter.User,
							})
							m.Total += 1
						} else if days > -7 {
							// 最近7天待办
							m.Last7 = append(m.Last7, &matterInfo{
								Key:       matter.Key,
								ID:        matter.ID,
								IDs:       matter.IDs,
								Label:     matter.Label,
								Project:   project,
								Milestone: milestone,
								Dateline:  matter.Dateline,
								Days:      days,
								User:      matter.User,
							})
							m.Total += 1
						}
					}
				}
			} else {
				/* 以下逻辑待删除 */
				// 任务未设置截止时间时year为1，跳过
				if matter.Dateline.Year() != 1 {
					days := math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
					if days > 0 {
						// 已逾期
						m.Expired = append(m.Expired, &matterInfo{
							Key:       matter.Key,
							ID:        matter.ID,
							IDs:       matter.IDs,
							Label:     matter.Label,
							Project:   project,
							Milestone: milestone,
							Dateline:  matter.Dateline,
							Days:      days,
							User:      matter.User,
						})
						m.Total += 1
					} else if days == 0 {
						// 今日待办
						m.Today = append(m.Today, &matterInfo{
							Key:       matter.Key,
							ID:        matter.ID,
							IDs:       matter.IDs,
							Label:     matter.Label,
							Project:   project,
							Milestone: milestone,
							Dateline:  matter.Dateline,
							Days:      days,
							User:      matter.User,
						})
						m.Total += 1
					} else if days > -7 {
						// 最近7天待办
						m.Last7 = append(m.Last7, &matterInfo{
							Key:       matter.Key,
							ID:        matter.ID,
							IDs:       matter.IDs,
							Label:     matter.Label,
							Project:   project,
							Milestone: milestone,
							Dateline:  matter.Dateline,
							Days:      days,
							User:      matter.User,
						})
						m.Total += 1
					}
				}
			}
		}

		if len(matter.Children) > 0 {
			m.statMatter(projectId, projectName, uid, index, title, matter.Children, progress)
		}
	}
}

/* 周任务看板（指定起始时间） */
type statWeeklyProjectTaskResult struct {
	ID         int             `json:"id"`         // 项目ID
	Name       string          `json:"name"`       // 项目名称
	Owner      string          `json:"owner"`      // 项目负责人
	Members    int             `json:"members"`    // 项目人数（包含项目负责人）
	Expired    []*matterInfo   `json:"expired"`    // 已逾期
	Pending    []*matterInfo   `json:"pending"`    // 待办
	Processing []*matterInfo   `json:"processing"` // 进行中
	Complated  []*matterInfo   `json:"complated"`  // 已完成
	Total      int             `json:"total"`      // 任务总数
	Milestones json.RawMessage `json:"milestones"` // 里程碑
}

//【本周任务看板】统计所有项目本周的任务数量
func StatWeeklyProjectTasks(c *gin.Context) {
	startTimeStr := c.Query("start_time")
	if startTimeStr == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数start_time不能为空"), c)
		return
	}
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", startTimeStr, time.Local)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("请求参数start_time不是时间"), c)
		return
	}
	endTimeStr := c.Query("end_time")
	if endTimeStr == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数end_time不能为空"), c)
		return
	}
	endTime, err := time.ParseInLocation("2006-01-02 15:04:05", endTimeStr, time.Local)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("请求参数end_time不是时间"), c)
		return
	}

	where := "archived = false AND released = true"
	projectType := c.Query("type")
	if projectType != "" {
		where += fmt.Sprintf(" AND type = '%s'", projectType)
	}
	// 我参与的
	involved := c.Query("involved")
	if involved != "" {
		where += fmt.Sprintf(" AND ('%s' = ANY(members) OR owner like '%s:%%')", involved, involved)
	}

	var ml []model.Project
	if err := orm.DB.Where(where).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var items []*statWeeklyProjectTaskResult
	for _, m := range ml {
		var pm model.ProjectMilestone
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID, Release: true}).First(&pm).Error; err != nil {
			continue
		}

		var roles []struct {
			ID      int      `json:"id"`
			Members []string `json:"members"`
		}
		var milestones []struct {
			Title    string                   `json:"title"`
			Matters  []*model.MilestoneMatter `json:"matters"`
			Dateline time.Time                `json:"dateline"`
		}
		var progress model.ProjectProgress
		json.Unmarshal(pm.Roles, &roles)
		json.Unmarshal(pm.Milestones, &milestones)
		json.Unmarshal(m.Progress, &progress)

		// 统计项目人数
		members := make(map[string]bool)
		members[m.Owner] = true
		for _, role := range roles {
			for _, member := range role.Members {
				members[member] = true
			}
		}

		wpt := &statWeeklyProjectTaskResult{
			ID:         m.ID,
			Name:       m.Name,
			Owner:      m.Owner,
			Members:    len(members),
			Expired:    make([]*matterInfo, 0),
			Pending:    make([]*matterInfo, 0),
			Processing: make([]*matterInfo, 0),
			Complated:  make([]*matterInfo, 0),
			Total:      0,
			Milestones: pm.Milestones,
		}
		for index, milestone := range milestones {
			level := 1
			wpt.statTask(index, level, milestone.Title, milestone.Matters, progress, startTime, endTime)
		}

		items = append(items, wpt)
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

func (m *statWeeklyProjectTaskResult) statTask(index, level int, title string,
	matters []*model.MilestoneMatter, progress model.ProjectProgress, startTime, endTime time.Time) {
	// 里程碑信息
	milestone := map[string]interface{}{
		"index": index,
		"title": title,
	}

	for _, matter := range matters {
		key := matter.Key
		if value, ok := progress[key]; ok {
			matterInfo := &matterInfo{
				Index:     index,
				Level:     level,
				Key:       matter.Key,
				ID:        matter.ID,
				IDs:       matter.IDs,
				Label:     matter.Label,
				Milestone: milestone,
				Dateline:  matter.Dateline,
				Progress:  value,
				User:      matter.User,
			}
			if value.Status == "expired" {
				matterInfo.Days = math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
				m.Expired = append(m.Expired, matterInfo)
				m.Total += 1
			} else {
				if inDuration(matter.Dateline, startTime, endTime) {
					switch value.Status {
					case "complated":
						m.Complated = append(m.Complated, matterInfo)
						m.Total += 1
					case "processing":
						m.Processing = append(m.Processing, matterInfo)
						m.Total += 1
					case "pending":
						m.Pending = append(m.Pending, matterInfo)
						m.Total += 1
					}
				}
			}
		} else {
			// 任务未设置截止时间时year为1，跳过
			if matter.Dateline.Year() != 1 {
				days := math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
				if days > 0 {
					// 已逾期
					m.Expired = append(m.Expired, &matterInfo{
						Index:     index,
						Level:     level,
						Key:       matter.Key,
						ID:        matter.ID,
						IDs:       matter.IDs,
						Label:     matter.Label,
						Milestone: milestone,
						Dateline:  matter.Dateline,
						Days:      days,
						User:      matter.User,
					})
					m.Total += 1
				} else if inDuration(matter.Dateline, startTime, endTime) {
					// 待办
					m.Pending = append(m.Pending, &matterInfo{
						Index:     index,
						Level:     level,
						Key:       matter.Key,
						ID:        matter.ID,
						IDs:       matter.IDs,
						Label:     matter.Label,
						Milestone: milestone,
						Dateline:  matter.Dateline,
						User:      matter.User,
					})
					m.Total += 1
				}
			}
		}

		if len(matter.Children) > 0 {
			m.statTask(index, level+1, title, matter.Children, progress, startTime, endTime)
		}
	}
}

type statWeeklyUserTaskResult struct {
	User map[string]*weeklyUserTaskResult `json:"user"`
}

type weeklyUserTaskResult struct {
	User       string          `json:"user"`       // 用户
	Expired    []*matterInfo   `json:"expired"`    // 已逾期
	Pending    []*matterInfo   `json:"pending"`    // 待办
	Processing []*matterInfo   `json:"processing"` // 处理中
	Complated  []*matterInfo   `json:"complated"`  // 已完成
	Project    map[string]bool `json:"project"`    // 参与项目
	Projects   []string        `json:"projects"`   // 参与项目
	Total      int             `json:"total"`      // 任务总数
}

//【本周任务看板】统计所有人员本周的任务数量
func StatWeeklyUserTasks(c *gin.Context) {
	startTimeStr := c.Query("start_time")
	if startTimeStr == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数start_time不能为空"), c)
		return
	}
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", startTimeStr, time.Local)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("请求参数start_time不是时间"), c)
		return
	}
	endTimeStr := c.Query("end_time")
	if endTimeStr == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数end_time不能为空"), c)
		return
	}
	endTime, err := time.ParseInLocation("2006-01-02 15:04:05", endTimeStr, time.Local)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("请求参数end_time不是时间"), c)
		return
	}

	where := "released = true AND archived = false"
	projectId := c.Query("project_id")
	if projectId != "" {
		where += fmt.Sprintf(" AND id = %v", projectId)
	}
	// 我参与的
	involved := c.Query("involved")
	if involved != "" {
		where += fmt.Sprintf(" AND ('%s' = ANY(members) OR owner like '%s:%%')", involved, involved)
	}

	var ml []model.Project
	if err := orm.DB.Where(where).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	wut := &statWeeklyUserTaskResult{
		User: make(map[string]*weeklyUserTaskResult),
	}

	for _, m := range ml {
		var pm model.ProjectMilestone
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID, Release: true}).First(&pm).Error; err != nil {
			continue
		}

		var milestones []struct {
			Title    string                   `json:"title"`
			Matters  []*model.MilestoneMatter `json:"matters"`
			Dateline time.Time                `json:"dateline"`
		}
		var progress model.ProjectProgress
		json.Unmarshal(pm.Milestones, &milestones)
		json.Unmarshal(m.Progress, &progress)

		for index, milestone := range milestones {
			wut.statTask(m.ID, m.Name, index, milestone.Title, milestone.Matters, progress, startTime, endTime)
		}
	}

	var items []*weeklyUserTaskResult
	for k, v := range wut.User {
		v.User = k
		for name, _ := range v.Project {
			v.Projects = append(v.Projects, name)
		}
		items = append(items, v)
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

func (m *statWeeklyUserTaskResult) statTask(projectId int, projectName string, index int,
	title string, matters []*model.MilestoneMatter, progress model.ProjectProgress, startTime, endTime time.Time) {
	// 项目信息
	project := map[string]interface{}{
		"id":   projectId,
		"name": projectName,
	}
	// 里程碑信息
	milestone := map[string]interface{}{
		"index": index,
		"title": title,
	}

	for _, matter := range matters {
		key := matter.Key
		users := strings.Split(matter.User, ":")
		nickname := "未分配"
		if len(users) == 3 {
			nickname = users[2]
		}

		if _, ok := m.User[nickname]; !ok {
			m.User[nickname] = &weeklyUserTaskResult{
				Expired:    make([]*matterInfo, 0),
				Pending:    make([]*matterInfo, 0),
				Processing: make([]*matterInfo, 0),
				Complated:  make([]*matterInfo, 0),
				Project:    make(map[string]bool),
				Projects:   make([]string, 0),
				Total:      0,
			}
		}

		if value, ok := progress[key]; ok {
			matterInfo := &matterInfo{
				Key:       matter.Key,
				ID:        matter.ID,
				IDs:       matter.IDs,
				Label:     matter.Label,
				Project:   project,
				Milestone: milestone,
				Dateline:  matter.Dateline,
				Progress:  value,
				User:      matter.User,
			}
			if value.Status == "expired" {
				matterInfo.Days = math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
				m.User[nickname].Expired = append(m.User[nickname].Expired, matterInfo)
				m.User[nickname].Project[projectName] = true
				m.User[nickname].Total += 1
			} else {
				if inDuration(matter.Dateline, startTime, endTime) {
					switch value.Status {
					case "complated":
						m.User[nickname].Complated = append(m.User[nickname].Complated, matterInfo)
						m.User[nickname].Project[projectName] = true
						m.User[nickname].Total += 1
					case "processing":
						m.User[nickname].Processing = append(m.User[nickname].Processing, matterInfo)
						m.User[nickname].Project[projectName] = true
						m.User[nickname].Total += 1
					case "pending":
						m.User[nickname].Pending = append(m.User[nickname].Pending, matterInfo)
						m.User[nickname].Project[projectName] = true
						m.User[nickname].Total += 1
					}
				}
			}
		} else {
			// 任务未设置截止时间时year为1，跳过
			if matter.Dateline.Year() != 1 {
				days := math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
				if days > 0 {
					// 已逾期
					m.User[nickname].Expired = append(m.User[nickname].Expired, &matterInfo{
						Key:       matter.Key,
						ID:        matter.ID,
						IDs:       matter.IDs,
						Label:     matter.Label,
						Project:   project,
						Milestone: milestone,
						Dateline:  matter.Dateline,
						Days:      days,
						User:      matter.User,
					})
					m.User[nickname].Project[projectName] = true
					m.User[nickname].Total += 1
				} else if inDuration(matter.Dateline, startTime, endTime) {
					// 待办
					m.User[nickname].Pending = append(m.User[nickname].Pending, &matterInfo{
						Key:       matter.Key,
						ID:        matter.ID,
						IDs:       matter.IDs,
						Label:     matter.Label,
						Project:   project,
						Milestone: milestone,
						Dateline:  matter.Dateline,
						User:      matter.User,
					})
					m.User[nickname].Project[projectName] = true
					m.User[nickname].Total += 1
				}
			}
		}

		if len(matter.Children) > 0 {
			m.statTask(projectId, projectName, index, title, matter.Children, progress, startTime, endTime)
		}
	}
}

// 判断任务时间是否在给定时间范围内
func inDuration(taskTime, startTime, endTime time.Time) bool {
	return taskTime.Sub(startTime).Seconds() > 0 && taskTime.Sub(endTime).Seconds() < 24*3600-1
}
