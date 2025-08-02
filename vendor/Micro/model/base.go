package model

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type BaseModel struct {
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp without time zone;not null;default:now()"`
	CreatedBy string    `json:"created_by" gorm:"type:varchar(20);not null;default:''"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamp without time zone;not null;default:now()"`
	UpdatedBy string    `json:"updated_by" gorm:"type:varchar(20);not null;default:''"`
	DeletedBy string    `json:"-" gorm:"type:varchar(20);not null;default:''"`
	RequestId string    `json:"-" gorm:"type:varchar(36);not null;default:'f28b12c8-6e54-4f71-8c89-c2386a1d76b7'"`

	PrimaryId int    `json:"-" gorm:"-"`
	TableName string `json:"-" gorm:"-"`
}

// 绑定操作信息
func (m *BaseModel) Bind(c *gin.Context, dml string, args ...interface{}) {
	user := fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname"))
	switch strings.ToLower(dml) {
	case "insert", "create", "i", "c":
		m.CreatedBy = user
	case "update", "u":
		m.UpdatedBy = user
	case "delete", "d":
		m.DeletedBy = user
		m.PrimaryId = args[0].(int)
		m.TableName = args[1].(string)
	}
	m.RequestId = c.GetString("request-id")
}

// Callbacks
/* func (m *BaseModel) BeforeDelete(tx *gorm.DB) (err error) {
	tx.Debug().Table(m.TableName).Where("id = ?", m.PrimaryId).Update("deleted_by", m.DeletedBy)
	return
} */
