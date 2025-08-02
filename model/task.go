package model

import (
	"encoding/json"
	"time"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 作业
type Task struct {
	ID         int             `json:"id" gorm:"primary_key;not null"`
	ToolId     int             `json:"tool_id" gorm:"type:integer;not null;default:0" binding:"required"`           // 工具ID
	Name       string          `json:"name" gorm:"type:varchar(100);not null;default:'';unique" binding:"required"` // 名称
	Input      json.RawMessage `json:"input" gorm:"type:jsonb;not null;default:'{}'"`                               // 参数
	Output     json.RawMessage `json:"output" gorm:"type:jsonb;not null;default:'{}'"`                              // 结果
	StartedAt  time.Time       `json:"started_at" gorm:"type:timestamp without time zone;not null;default:now()"`   // 开始时间
	FinishedAt time.Time       `json:"finished_at" gorm:"type:timestamp without time zone;not null;default:now()"`  // 完成时间
	Status     string          `json:"status" gorm:"type:varchar(20);not null;default:'running'"`                   // 状态: pending(保存待运行),running(运行中),cancelled(取消),finished(完成),failed(失败)

	model.BaseModel
}

// Ansible执行结果
type AnsibleResult struct {
	ID        int             `json:"id" gorm:"primary_key;not null"`
	TaskId    int             `json:"task_id" gorm:"type:integer;not null;default:0"`                            // 作业ID（job_tasks.ID）
	Name      string          `json:"name" gorm:"type:varchar(200);not null;default:''"`                         // Ansible Task Name
	Instance  string          `json:"instance" gorm:"type:varchar(100);not null;default:''"`                     // 实例
	Message   json.RawMessage `json:"message" gorm:"type:jsonb;not null;default:'{}'"`                           // 执行结果
	Status    string          `json:"status" gorm:"type:varchar(20);not null;default:''"`                        // 执行状态：ok,failed,unreachable,skipped
	CreatedAt time.Time       `json:"created_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 创建时间
}

// Validate the fields.
func (m *Task) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
