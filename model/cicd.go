package model

import (
	"encoding/json"
	"time"

	"Micro/model"

	"github.com/go-playground/validator"
	"github.com/lib/pq"
)

// 发布计划
type CicdPlan struct {
	ID         int             `json:"id" gorm:"primary_key;not null"`
	ParentId   int             `json:"parent_id" gorm:"type:integer;not null;default:-1" binding:"required"`       // 父节点ID
	Name       string          `json:"name" gorm:"type:varchar(100);not null;default:''" binding:"required"`       // 名称
	Content    json.RawMessage `json:"content" gorm:"type:jsonb;not null;default:'[]'"`                            // 发布内容
	Deadline   string          `json:"deadline" gorm:"type:date;not null;default:CURRENT_DATE" binding:"required"` // 截止时间
	Projects   pq.StringArray  `json:"projects" gorm:"type:varchar[];not null;default:array[]::varchar[]"`         // 项目
	Components pq.StringArray  `json:"components" gorm:"type:varchar[];not null;default:array[]::varchar[]"`       // 模块
	Epics      int             `json:"epics" gorm:"type:integer;not null;default:0"`                               // 故事数量
	Features   int             `json:"features" gorm:"type:integer;not null;default:0"`                            // 新功能数量
	Bugs       int             `json:"bugs" gorm:"type:integer;not null;default:0"`                                // 缺陷数量
	Improves   int             `json:"improves" gorm:"type:integer;not null;default:0"`                            // 改进数量
	Tasks      int             `json:"tasks" gorm:"type:integer;not null;default:0"`                               // 任务数量
	Assignees  pq.StringArray  `json:"assignees" gorm:"type:varchar[];not null;default:array[]::varchar[]"`        // 经办人
	Reporters  pq.StringArray  `json:"reporters" gorm:"type:varchar[];not null;default:array[]::varchar[]"`        // 报告人：创建人 + 模块负责人
	Status     string          `json:"status" gorm:"type:varchar(20);not null;default:'activing'"`                 // 状态: activing(有效),cancelled(取消),finished(完成),expired(已过期)

	// 里程碑下子计划列表
	Children []*CicdPlan `json:"children" gorm:"-"`

	model.BaseModel
}

// 分支合并
type CicdMergeRequest struct {
	ID           int            `json:"id" gorm:"primary_key;not null"`
	URL          string         `json:"url" gorm:"type:varchar(200);not null;default:'';unique"`                   // merge地址
	IID          int            `json:"iid" gorm:"column:iid;type:integer;not null;default:0"`                     // merge request id（来自Gitlab）
	Title        string         `json:"title" gorm:"type:varchar(100);not null;default:''"`                        // 标题
	Description  string         `json:"description" gorm:"type:varchar(500);not null;default:''"`                  // 描述
	SourceBranch string         `json:"source_branch" gorm:"type:varchar(100);not null;default:''"`                // 源分支，如develop
	TargetBranch string         `json:"target_branch" gorm:"type:varchar(100);not null;default:''"`                // 目标分支，如master
	Reviewers    pq.StringArray `json:"reviewers" gorm:"type:varchar[];not null;default:array[]::varchar[]"`       // CodeView人员列表
	CreatedAt    time.Time      `json:"created_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 发起时间
	CreatedBy    string         `json:"created_by" gorm:"type:varchar(20);not null;default:''"`                    // 发起人
	MergedBy     string         `json:"merged_by" gorm:"type:varchar(20);not null;default:''"`                     // 合并操作人
	State        string         `json:"state" gorm:"type:varchar(20);not null;default:'opened'"`                   // 合并状态: opened,merged,closed
}

// 代码review
type CicdCodeReview struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	MergeId     int             `json:"merge_id" gorm:"type:integer;not null;default:0"`                           // cicd_merge_requests.id
	Note        string          `json:"note" gorm:"type:varchar(1000);not null;default:''"`                        // review note
	Description string          `json:"description" gorm:"type:varchar(1000);not null;default:''"`                 // review description
	URL         string          `json:"url" gorm:"type:varchar(200);not null;default:''"`                          // review地址
	Issue       json.RawMessage `json:"issue" gorm:"type:jsonb;not null;default:'{}'"`                             // Jira Issue信息: {id: '1', url: 'xxx', type: '10100', priority: '2'}
	Reviewer    string          `json:"reviewer" gorm:"type:varchar(50);not null;default:''"`                      // CodeView人员
	CreatedAt   string          `json:"created_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 创建时间
	UpdatedAt   string          `json:"updated_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 更新时间
}

// 积分规则
type CicdPointsRule struct {
	ID     int             `json:"id" gorm:"primary_key;not null"`
	Config json.RawMessage `json:"config" gorm:"type:jsonb;not null;default:'{}'" binding:"required"` // 规则配置

	model.BaseModel
}

// Validate the fields.
func (m *CicdPlan) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *CicdMergeRequest) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *CicdPointsRule) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
