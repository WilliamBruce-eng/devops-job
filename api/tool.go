package api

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

func CreateTool(c *gin.Context) {
	var m model.Tool
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	var res = result{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}

func GetToolById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Tool
	if err := orm.DB.Where(&model.Tool{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type result struct {
		Code    int        `json:"code"`
		Data    model.Tool `json:"data"`
		Message string     `json:"message"`
	}

	var res = result{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetTools(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []model.Tool
	var cnt int
	if err := orm.DB.Model(&model.Tool{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type data struct {
		Items []model.Tool `json:"items"`
		Total int          `json:"total"`
	}

	type result struct {
		Code    int    `json:"code"`
		Data    data   `json:"data"`
		Message string `json:"message"`
	}

	var res = result{
		Code: 20000,
		Data: data{
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteTool(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Tool
	if err := orm.DB.Where(&model.Tool{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	var res = result{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}

func UpdateTool(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Tool
	if err := orm.DB.Where(&model.Tool{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	var res = result{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}

func VerifyTool(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Tool
	if err := orm.DB.Where(&model.Tool{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	if err := orm.DB.Model(&model.Tool{}).Where("id = ?", id).Update("status", m.Status).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	var res = result{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}
