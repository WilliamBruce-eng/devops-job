package project

import (
	"encoding/json"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

func CreateProjectRole(c *gin.Context) {
	var m model.ProjectRole
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	m.BaseModel.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 更新输出件的责任人（角色）
	var duty []struct {
		HasDocument bool  `json:"hasDocument"`
		DocumentIds []int `json:"documentIds"`
	}
	if err := json.Unmarshal(m.Duty, &duty); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDataParse, err, c)
		return
	} else {
		for _, d := range duty {
			if d.HasDocument {
				for _, id := range d.DocumentIds {
					if err := tx.Model(&model.ProjectDocument{}).Where(&model.ProjectDocument{ID: id}).
						Update(&model.ProjectDocument{RoleId: m.ID}).Error; err != nil {
						tx.Rollback()
						errno.Abort(v.ErrDatabase, err, c)
						return
					}
				}
			}
		}
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func GetProjectRoleById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectRole
	if err := orm.DB.Where(&model.ProjectRole{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

func GetProjectRoles(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []model.ProjectRole
	var cnt int
	if err := orm.DB.Model(&model.ProjectRole{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": ml,
			"total": cnt,
		},
		"message": "OK",
	})
}

func DeleteProjectRole(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectRole
	if err := orm.DB.Where(&model.ProjectRole{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func UpdateProjectRole(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectRole
	if err := orm.DB.Where(&model.ProjectRole{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	// 开启事务
	tx := orm.DB.Begin()

	m.BaseModel.Bind(c, "u")
	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 更新输出件的责任人（角色）
	var duty []struct {
		HasDocument bool  `json:"hasDocument"`
		DocumentIds []int `json:"documentIds"`
	}
	if err := json.Unmarshal(m.Duty, &duty); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDataParse, err, c)
		return
	} else {
		for _, d := range duty {
			if d.HasDocument {
				for _, id := range d.DocumentIds {
					var pd model.ProjectDocument
					if err := orm.DB.Where(&model.ProjectDocument{ID: id}).First(&pd).Error; err != nil {
						continue
					}
					pd.RoleId = m.ID
					pd.BaseModel.Bind(c, "u")
					if err := tx.Save(&pd).Error; err != nil {
						tx.Rollback()
						errno.Abort(v.ErrDatabase, err, c)
						return
					}
				}
			}
		}
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}
