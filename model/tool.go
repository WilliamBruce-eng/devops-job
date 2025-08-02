package model

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 工具
type Tool struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Name        string          `json:"name" gorm:"type:varchar(100);not null;default:'';unique" binding:"required"` // 名称
	Description string          `json:"description" gorm:"type:text;not null;default:''"`                            // 描述
	Type        string          `json:"type" gorm:"type:varchar(10);not null;default:'ansible'"`                     // 类型: api,ansible,jenkins,script
	Config      json.RawMessage `json:"config" gorm:"type:jsonb;not null;default:'{}'"`                              // 配置
	Input       json.RawMessage `json:"input" gorm:"type:jsonb;not null;default:'{}'"`                               // 输入参数
	Output      json.RawMessage `json:"output" gorm:"type:jsonb;not null;default:'{}'"`                              // 输出参数
	Version     int             `json:"version" gorm:"type:smallint;not null;default:1"`                             // 版本
	Status      string          `json:"status" gorm:"type:varchar(20);not null;default:'pending'"`                   // 状态: pending(待审核),running(启用),disable(禁用),reject(驳回修改)

	model.BaseModel
}

// Validate the fields.
func (m *Tool) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
