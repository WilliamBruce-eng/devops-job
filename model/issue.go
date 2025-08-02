package model

import (
	"Micro/model"
	"time"

	"github.com/go-playground/validator"
)

// 需求建议
type Issue struct {
	ID              int       `json:"id" gorm:"primary_key;not null"`
	IssueId         string    `json:"issue_id" gorm:"type:varchar(20);not null;default:''"`                    // Jira issueID，用于更新、删除
	IssueKey        string    `json:"issue_key" gorm:"type:varchar(20);not null;default:''"`                   // Jira issueKey，用于访问
	WebId           int       `json:"web_id" gorm:"type:integer;not null;default:0" binding:"required"`        // 前端应用ID
	Title           string    `json:"title" gorm:"type:varchar(100);not null;default:''" binding:"required"`   // 标题
	Type            string    `json:"type" gorm:"type:varchar(20);not null;default:''" binding:"required"`     // 类型
	Description     string    `json:"description" gorm:"type:text;not null;default:''"`                        // 详情
	Priority        string    `json:"priority" gorm:"type:varchar(10);not null;default:''" binding:"required"` // 优先级
	Block           bool      `json:"block" gorm:"type:boolean;not null;default:false"`                        // 是否阻断工作
	ExpectedDate    time.Time `json:"expected_date" gorm:"type:date;not null"`                                 // 期望完成时间
	ResponsedAt     time.Time `json:"responsed_at" gorm:"type:timestamp without time zone;not null"`           // 响应时间
	ResponseContent string    `json:"response_content" gorm:"type:text;not null;default:''"`                   // 回复内容
	PlannedDate     time.Time `json:"planned_date" gorm:"type:date;not null"`                                  // 计划完成时间
	Status          string    `json:"status" gorm:"type:varchar(10);not null;default:'10000'"`                 // 状态，10000-待办|3-研发处理中|10113-UAT验收中|10119-线上验收中|10001-完成

	model.BaseModel
}

// Validate the fields.
func (m *Issue) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
