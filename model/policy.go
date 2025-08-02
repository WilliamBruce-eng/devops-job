package model

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 策略
type Policy struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Type        string          `json:"type" gorm:"type:varchar(10);not null;default:'tag'"`                                                         // 类型: catalog(目录),tag(策略)
	ParentId    int             `json:"parent_id" gorm:"type:integer;not null;default:-1;unique_index:uni_job_policies_pid_name" binding:"required"` // 父ID
	Name        string          `json:"name" gorm:"type:varchar(100);not null;default:'';unique_index:uni_job_policies_pid_name" binding:"required"` // 名称
	Description string          `json:"description" gorm:"type:text;not null;default:''"`                                                            // 备注说明
	Object      json.RawMessage `json:"object" gorm:"type:jsonb;not null;default:'[]'"`                                                              // 对象: ['cmdb', 1]
	Rules       json.RawMessage `json:"rules" gorm:"type:jsonb;not null;default:'[]'"`                                                               // 策略计算规则
	UpdateMode  string          `json:"update_mode" gorm:"type:varchar(10);not null;default:'manual'"`                                               // 更新方式: manual(手动),cron(周期性)
	Processes   json.RawMessage `json:"processes" gorm:"type:jsonb;not null;default:'[]'"`                                                           // 工作流
	Status      string          `json:"status" gorm:"type:varchar(20);not null;default:'preserve'"`                                                  // 状态: preserve(保存，未提交审核),pending(待审核),approved(审核通过),unapproved(审核不通过)
	Sort        int             `json:"sort" gorm:"type:integer;not null;default:0"`                                                                 // 排序
	Children    []*Policy       `json:"children" gorm:"-"`                                                                                           // 树子节点

	model.BaseModel
}

// Validate the fields.
func (m *Policy) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

// 生成策略树
func GeneratePolicyTree(ml []Policy) (routes []*Policy) {
	// 根节点（parent_id=-1）
	for _, m := range ml {
		if m.ParentId == -1 {
			treeNode := m
			// 递归获取子节点
			recursivePolicyChildren(m.ID, ml, &treeNode)

			// 可以存在多个一级节点
			routes = append(routes, &treeNode)
		}
	}

	return
}

// 递归获取子节点
func recursivePolicyChildren(pId int, ml []Policy, treeNode *Policy) {
	// 根据父节点pId查询，获取相应的子节点信息
	for _, m := range ml {
		if m.ParentId == pId {
			child := m
			treeNode.Children = append(treeNode.Children, &child)
			// 递归
			recursivePolicyChildren(m.ID, ml, &child)
		}
	}
}
