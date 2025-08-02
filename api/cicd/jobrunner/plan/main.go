package plan

import (
	"Micro/plugin/logger"
	"job/model"
	"job/orm"
)

type Job struct {
	EntryId int
}

func (j *Job) Run() {
	if err := orm.DB.Debug().Model(&model.CicdPlan{}).Where("deadline + time '23:59:59' < now()").
		Update(&model.CicdPlan{Status: "expired"}).Error; err != nil {
		logger.Error("更新里程碑和发布计划状态失败：" + err.Error())
	}
}
