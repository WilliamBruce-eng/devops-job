package status

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"time"

	"Micro/plugin/logger"
	"job/api/jira"
	"job/api/project"
	"job/model"
	"job/orm"
)

type Job struct {
	EntryId int
}

func (j *Job) Run() {
	logger.Info("统计里程碑任务逾期情况，更新项目状态")

	// 获取未归档的项目列表
	var pl []model.Project
	if err := orm.DB.Where("archived = false").Find(&pl).Error; err != nil {
		logger.Error("获取项目列表失败：" + err.Error())
		return
	}

	// 获取里程碑任务列表
	var pmml []model.ProjectMilestoneMatter
	if err := orm.DB.Find(&pmml).Error; err != nil {
		logger.Error("获取里程碑任务列表失败：" + err.Error())
		return
	}
	// 获取里程碑任务standard信息
	standard := make(map[int]interface{})
	for _, pmm := range pmml {
		standard[pmm.ID] = pmm.Standard
	}

	for _, p := range pl {
		// 获取里程碑数据
		var pm model.ProjectMilestone
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: p.ID, Release: true}).First(&pm).Error; err != nil {
			continue
		}
		p.Milestone = pm

		// 获取并更新项目里程碑任务状态
		progress, err := refreshProgress(p, standard)
		if err != nil {
			logger.Error("统计里程碑任务状态信息失败：" + err.Error())
			return
		}
		// 更新progress
		p.Progress, _ = json.Marshal(progress)
		if err := orm.DB.Save(&p).Error; err != nil {
			logger.Error("更新项目progress失败：" + err.Error())
		}
		// 根据项目状态规则，获取状态ID
		expiredMatters := make([]string, 0)
		for k, v := range progress {
			if v.Status == "expired" {
				expiredMatters = append(expiredMatters, k)
			}
		}
		statudId, err := project.GetStatusId(len(expiredMatters))
		if err != nil {
			logger.Error("根据里程碑任务逾期情况获取项目状态ID失败：" + err.Error())
			return
		}
		// 创建项目状态记录
		var psh = model.ProjectStatusHistory{
			ProjectId: p.ID,
			StatusId:  statudId,
			Matters:   expiredMatters,
		}
		if err := orm.DB.Create(&psh).Error; err != nil {
			logger.Error("创建项目状态失败：" + err.Error())
			return
		}
	}
}

type issueStatus struct {
	StatusId  string    `json:"statusId"`
	Duration  int       `json:"duration"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// issue状态: 10000-待办|3-研发处理中|10113-UAT验收中|10119-线上验收中|10001-完成
var issueStatusMap = map[string]string{
	"10000": "pending",
	"3":     "processing",
	"10113": "processing",
	"10119": "processing",
	"10001": "complated",
}

// 刷新项目里程碑任务进度
func refreshProgress(m model.Project, standard map[int]interface{}) (progress model.ProjectProgress, err error) {
	var milestones []struct {
		Title    string                   `json:"title"`
		Matters  []*model.MilestoneMatter `json:"matters"`
		Dateline time.Time                `json:"dateline"`
	}
	// var progress model.ProjectProgress
	json.Unmarshal(m.Milestone.Milestones, &milestones)
	json.Unmarshal(m.Progress, &progress)

	// Jira任务
	issueTask := make(map[string]issueStatus)

	for index, ms := range milestones {
		handleMatterStatus(index, m.RapidView, ms.Matters, progress, standard, issueTask)
	}

	return
}

// 处理任务状态
func handleMatterStatus(index, rapidView int, matters []*model.MilestoneMatter, progress model.ProjectProgress,
	standard map[int]interface{}, issueTask map[string]issueStatus) {
	for _, matter := range matters {
		if len(matter.IDs) > 0 {
			matterKey := matter.Key
			switch matter.IDs[0] {
			case "matter":
				matterId := int(matter.ID.(float64))
				if value, ok := progress[matterKey]; ok {
					if value.Status == "complated" || value.Status == "processing" {
						continue
					}
					// 任务未设置截止时间时year为1，状态设为pending
					if matter.Dateline.Year() == 1 {
						progress[matterKey] = model.ProjectProgressInfo{
							Status:    "pending",
							Standard:  standard[matterId],
							UpdatedAt: time.Now(),
						}
					} else {
						days := math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
						if days > 1 {
							progress[matterKey] = model.ProjectProgressInfo{
								Status:    "expired",
								Standard:  standard[matterId],
								UpdatedAt: time.Now(),
							}
						}
					}
				} else {
					progress[matterKey] = model.ProjectProgressInfo{
						Status:    "pending",
						Standard:  standard[matterId],
						UpdatedAt: time.Now(),
					}
				}

			case "project":
				projectId := int(matter.IDs[1].(float64))
				pi, err := getMatterProgress(projectId, matterKey)
				if err != nil {
					logger.Error("获取项目依赖任务状态失败：" + err.Error())
					continue
				}
				progress[matterKey] = pi

			case "jira":
				matterId := matter.ID.(string)
				// 获取Jira任务状态
				if len(issueTask) == 0 {
					response, err := jira.GetRapidBoardAllData(strconv.Itoa(rapidView), "SPZN")
					if err != nil {
						logger.Error("获取Jira任务状态失败：" + err.Error())
						continue
					}
					for _, i := range response.IssuesData.Issues {
						updateAt := time.Unix(i.TimeInColumn.EnteredStatus/1000, 0)
						duration := int(i.TimeInColumn.DurationPreviously / (1000 * 3600))
						issueTask[i.Key] = issueStatus{
							StatusId:  i.StatusId,
							Duration:  duration,
							UpdatedAt: updateAt,
						}
						if i.Key == matterId {
							progress[matterKey] = model.ProjectProgressInfo{
								Status:    issueStatusMap[i.StatusId],
								Standard:  make(map[string]interface{}),
								Duration:  duration,
								UpdatedAt: updateAt,
							}
						}
					}
				} else {
					for k, v := range issueTask {
						if k == matterId {
							progress[matterKey] = model.ProjectProgressInfo{
								Status:    issueStatusMap[v.StatusId],
								Standard:  make(map[string]interface{}),
								Duration:  v.Duration,
								UpdatedAt: v.UpdatedAt,
							}
						}
					}
				}
			}
		}

		if len(matter.Children) > 0 {
			handleMatterStatus(index, rapidView, matter.Children, progress, standard, issueTask)
		}
	}
}

// 获取指定里程碑任务progress信息
func getMatterProgress(id int, key string) (pi model.ProjectProgressInfo, err error) {
	var p model.Project
	if err = orm.DB.Select("progress").Where(&model.Project{ID: id}).First(&p).Error; err != nil {
		return
	}
	var pp model.ProjectProgress
	if err = json.Unmarshal(p.Progress, &pp); err != nil {
		return
	}
	var ok bool
	if pi, ok = pp[key]; !ok {
		err = errors.New("未找到key对应的任务进度信息")
	}

	return
}
