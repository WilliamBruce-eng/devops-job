package model

import (
	"encoding/json"
	"math"
	"time"

	"Micro/model"

	"github.com/go-playground/validator"
	"github.com/lib/pq"
)

// 项目列表
type Project struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Type        string          `json:"type" gorm:"type:varchar(20);not null;default:''"`                                                    // 项目类型（来源于项目模板）
	Name        string          `json:"name" gorm:"type:varchar(20);not null;default:'';unique" binding:"required"`                          // 项目名称
	Description string          `json:"description" gorm:"type:varchar(100);not null;default:''"`                                            // 描述说明
	RapidView   int             `json:"rapid_view" gorm:"type:integer;not null;default:0"`                                                   // JIRA RapidView
	RapidBoard  string          `json:"rapid_board" gorm:"type:varchar(50);not null;default:''"`                                             // JIRA RapidBoard
	StartDate   time.Time       `json:"start_date" gorm:"type:timestamp without time zone;not null;default:CURRENT_DATE" binding:"required"` // 项目计划时间开始日期
	DueDate     time.Time       `json:"due_date" gorm:"type:timestamp without time zone;not null;default:CURRENT_DATE" binding:"required"`   // 项目计划时间截止日期
	Owner       string          `json:"owner" gorm:"type:varchar(50);not null;default:''" binding:"required"`                                // 项目负责人
	Members     pq.StringArray  `json:"members" gorm:"type:varchar[];not null;default:array[]::varchar[]"`                                   // 项目成员（不包含项目负责人）
	Scenegroup  string          `json:"scenegroup" gorm:"type:varchar(100);not null;default:''"`                                             // 项目钉钉群(openConversationId)
	Progress    json.RawMessage `json:"progress" gorm:"type:jsonb;not null;default:'{}'"`                                                    // 里程碑任务进展情况，格式: { '0:3': { 'status': 'complated', 'updated_at': '' }}
	Released    bool            `json:"released" gorm:"type:boolean;not null;default:false"`                                                 // 是否发布
	Archived    bool            `json:"archived" gorm:"type:boolean;not null;default:false"`                                                 // 是否归档

	// 附加信息
	Milestone  ProjectMilestone `json:"milestone" gorm:"-"`   // 项目里程碑
	Milestones interface{}      `json:"milestones" gorm:"-"`  // 里程碑历史列表
	Release    int              `json:"release" gorm:"-"`     // 发布版本
	MaxVersion int              `json:"max_version" gorm:"-"` // 最大版本

	Dingtalk       bool                      `json:"dingtalk" gorm:"-"`        // 是否创建钉钉项目群
	Status         json.RawMessage           `json:"status" gorm:"-"`          // 项目当前状态: ProjectStatusHistory
	ExpiredMatters []*expiredMilestoneMatter `json:"expired_matters" gorm:"-"` // 逾期里程碑任务列表，如责任人、截止时间等

	model.BaseModel
}

type ProjectMilestone struct {
	ID         int             `json:"id" gorm:"primary_key;not null"`
	ProjectId  int             `json:"project_id" gorm:"type:integer;not null;default:0"`                     // 项目ID
	TemplateId int             `json:"template_id" gorm:"type:integer;not null;default:0" binding:"required"` // 项目模板ID
	Milestones json.RawMessage `json:"milestones" gorm:"type:jsonb;not null;default:'[]'" binding:"required"` // 里程碑
	Roles      json.RawMessage `json:"roles" gorm:"type:jsonb;not null;default:'[]'" binding:"required"`      // 项目角色
	Version    int             `json:"version" gorm:"type:integer;not null;default:0"`                        // 版本号
	Release    bool            `json:"release" gorm:"type:boolean;not null;default:false"`                    // 是否为发布版本
	Comment    string          `json:"comment" gorm:"type:varchar(500);not null;default:''"`                  // 修改说明
	Invalids   json.RawMessage `json:"invalids" gorm:"type:jsonb;not null;default:'[]'"`                      // 表单校验异常结果

	model.BaseModel
}

// 项目进度情况
type ProjectProgress map[string]ProjectProgressInfo

type ProjectProgressInfo struct {
	Status    string      `json:"status"`     // 完成状态
	Standard  interface{} `json:"standard"`   // 完成标准及结果
	Duration  int         `json:"duration"`   // 完成时长
	Remark    string      `json:"remark"`     // 备注
	UpdatedBy string      `json:"updated_by"` // 操作时间
	UpdatedAt time.Time   `json:"updated_at"` // 操作人
}

// 项目过程状态
type ProjectStatusHistory struct {
	ID        int            `json:"id" gorm:"primary_key;not null"`
	ProjectId int            `json:"project_id" gorm:"type:integer;not null;default:0"`                         // 项目ID
	StatusId  int            `json:"status_id" gorm:"type:integer;not null;default:0"`                          // 项目状态ID
	Matters   pq.StringArray `json:"matters" gorm:"type:varchar[];not null;default:array[]::varchar[]"`         // 逾期的里程碑任务Key
	Comments  string         `json:"comments" gorm:"type:varchar(500);not null;default:''"`                     // 状态说明
	UpdatedAt time.Time      `json:"updated_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 状态更新时间
}

// 项目模板（按项目类型区分）
type ProjectTemplate struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Name        string          `json:"name" gorm:"type:varchar(50);not null;default:'';unique" binding:"required"` // 模板名称
	Description string          `json:"description" gorm:"type:varchar(100);not null;default:''"`                   // 描述说明
	Type        string          `json:"type" gorm:"type:varchar(20);not null;default:''" binding:"required"`        // 项目类型: 产品型、交付型、技术迭代型、技术专项型
	Milestones  json.RawMessage `json:"milestones" gorm:"type:jsonb;not null;default:'[]'" binding:"required"`      // 里程碑配置

	model.BaseModel
}

// 项目里程碑关键事项
type ProjectMilestoneMatter struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Name        string          `json:"name" gorm:"type:varchar(100);not null;default:'';unique" binding:"required"` // 名称
	Description string          `json:"description" gorm:"type:varchar(100);not null;default:''"`                    // 描述
	Standard    json.RawMessage `json:"standard" gorm:"type:jsonb;not null;default:'{}'" binding:"required"`         // 验证标准
	Type        string          `json:"type" gorm:"type:varchar(20);not null;default:'public'"`                      // 类型: public(标准任务)、private(私有任务)
	ProjectIds  pq.Int64Array   `json:"project_ids" gorm:"type:integer[];not null;default:array[]::integer[]"`       // 项目IDs，当类型为private时使用

	// 附加信息
	Document json.RawMessage `json:"document" gorm:"-"` // 输出件信息（完成标准为交付输出件）: ProjectDocument

	model.BaseModel
}

// 项目角色
type ProjectRole struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Name        string          `json:"name" gorm:"type:varchar(20);not null;default:'';unique" binding:"required"` // 名称
	Description string          `json:"description" gorm:"type:varchar(100);not null;default:''"`                   // 描述
	Duty        json.RawMessage `json:"duty" gorm:"type:jsonb;not null;default:'[]'" binding:"required"`            // 职责

	model.BaseModel
}

// 项目输出件
type ProjectDocument struct {
	ID           int    `json:"id" gorm:"primary_key;not null"`
	Stage        string `json:"stage" gorm:"type:varchar(20);not null;default:''" binding:"required"`       // 阶段
	Name         string `json:"name" gorm:"type:varchar(50);not null;default:'';unique" binding:"required"` // 名称
	Description  string `json:"description" gorm:"type:varchar(100);not null;default:''"`                   // 描述
	TemplateName string `json:"template_name" gorm:"type:varchar(50);not null;default:''"`                  // 模板名称
	TemplateURL  string `json:"template_url" gorm:"type:varchar(500);not null;default:''"`                  // 模板地址
	RoleId       int    `json:"role_id" gorm:"type:int;not null;default:0"`                                 // 责任人（角色）

	model.BaseModel
}

// 项目状态
type ProjectStatus struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Name        string          `json:"name" gorm:"type:varchar(20);not null;default:'';unique" binding:"required"`              // 名称
	Description string          `json:"description" gorm:"type:varchar(100);not null;default:''"`                                // 描述
	Icon        string          `json:"icon" gorm:"type:varchar(100);not null;default:''" binding:"required"`                    // 图标
	Color       string          `json:"color" gorm:"type:varchar(50);not null;default:''" binding:"required"`                    // 颜色
	Conditions  pq.StringArray  `json:"conditions" gorm:"type:varchar[];not null;default:array[]::varchar[]" binding:"required"` // 判断条件
	Parameter   json.RawMessage `json:"parameter" gorm:"type:jsonb;not null;default:'{}'"`                                       // 参数值

	model.BaseModel
}

// Validate the fields.
func (m *Project) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *ProjectTemplate) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *ProjectRole) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *ProjectMilestoneMatter) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *ProjectDocument) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *ProjectStatus) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

// 里程碑任务
type MilestoneMatter struct {
	Key       string             `json:"key"`
	ID        interface{}        `json:"id"`
	IDs       []interface{}      `json:"ids"`
	Label     string             `json:"label"`
	RoleId    int                `json:"role_id"`
	User      string             `json:"user"`
	Dateline  time.Time          `json:"dateline"`
	Detail    json.RawMessage    `json:"detail"`
	CreatedBy int                `json:"created_by"`
	Children  []*MilestoneMatter `json:"children"`
}

// 已逾期的里程碑任务信息
type expiredMilestoneMatter struct {
	Key       string                 `json:"key"`       // 里程碑任务Key
	ID        interface{}            `json:"id"`        // 里程碑任务ID或JIRA任务ID
	IDs       []interface{}          `json:"ids"`       // 级联ID
	Label     string                 `json:"label"`     // 里程碑任务名称
	Milestone map[string]interface{} `json:"milestone"` // 里程碑节点
	User      string                 `json:"user"`      // 责任人
	Dateline  time.Time              `json:"dateline"`  // 截止时间
	Days      float64                `json:"days"`      // 已逾期天数
}

// 获取项目里所有已逾期里程碑任务信息
func (m *Project) GetExpiredMattersInfo() {
	var milestones []struct {
		Title    string             `json:"title"`
		Matters  []*MilestoneMatter `json:"matters"`
		Dateline time.Time          `json:"dateline"`
	}
	json.Unmarshal(m.Milestone.Milestones, &milestones)

	for index, milestone := range milestones {
		m.getMatterInfo(index, milestone.Title, milestone.Matters)
	}
}

func (m *Project) getMatterInfo(index int, title string, matters []*MilestoneMatter) {
	milestone := map[string]interface{}{
		"index": index,
		"title": title,
	}
	var status ProjectStatusHistory
	json.Unmarshal(m.Status, &status)
	for _, matter := range matters {
		if indexOf(status.Matters, matter.Key) > -1 {
			m.ExpiredMatters = append(m.ExpiredMatters, &expiredMilestoneMatter{
				Key:       matter.Key,
				ID:        matter.ID,
				IDs:       matter.IDs,
				Label:     matter.Label,
				Milestone: milestone,
				User:      matter.User,
				Dateline:  matter.Dateline,
				Days:      math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24),
			})
		}

		if len(matter.Children) > 0 {
			m.getMatterInfo(index, title, matter.Children)
		}
	}
}

func indexOf(arr []string, x string) int {
	for index, s := range arr {
		if s == x {
			return index
		}
	}

	return -1
}
