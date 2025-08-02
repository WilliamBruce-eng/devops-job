package project

import (
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

func CreateProjectDocument(c *gin.Context) {
	var m model.ProjectDocument
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	m.BaseModel.Bind(c, "c")
	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func GetProjectDocumentById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectDocument
	if err := orm.DB.Where(&model.ProjectDocument{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

func GetProjectDocuments(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取阶段列表
	selectQuery := c.Query("select")
	if selectQuery == "stage" {
		var rows []struct {
			Name string `json:"name"`
		}
		var sql = "select distinct stage as name from job_project_documents group by stage"
		if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 20000,
			"data": map[string]interface{}{
				"items": rows,
			},
			"message": "OK",
		})
		return
	}

	var ml []model.ProjectDocument
	var cnt int
	if err := orm.DB.Model(&model.ProjectDocument{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 要返回的数据列表
	var items interface{}

	// 格式化
	format := c.Query("format")
	if format == "tree" {
		stages := make(map[string][]model.ProjectDocument)
		for _, m := range ml {
			if _, ok := stages[m.Stage]; ok {
				stages[m.Stage] = append(stages[m.Stage], m)
			} else {
				stages[m.Stage] = []model.ProjectDocument{m}
			}
		}

		type re struct {
			Name     string                  `json:"name"`
			Children []model.ProjectDocument `json:"children"`
		}
		var res []re
		for k, v := range stages {
			res = append(res, re{
				Name:     k,
				Children: v,
			})
		}
		items = res
	} else {
		items = ml
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": items,
			"total": cnt,
		},
		"message": "OK",
	})
}

func DeleteProjectDocument(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectDocument
	if err := orm.DB.Where(&model.ProjectDocument{ID: id}).First(&m).Error; err != nil {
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

func UpdateProjectDocument(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.ProjectDocument
	if err := orm.DB.Where(&model.ProjectDocument{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}
