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

func CreatePolicy(c *gin.Context) {
	var m model.Policy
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
		Code    int          `json:"code"`
		Data    model.Policy `json:"data"`
		Message string       `json:"message"`
	}

	var res = result{Code: 20000, Data: m, Message: "OK"}

	c.JSON(http.StatusOK, res)
}

func GetPolicyById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Policy
	if err := orm.DB.Where(&model.Policy{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type result struct {
		Code    int          `json:"code"`
		Data    model.Policy `json:"data"`
		Message string       `json:"message"`
	}

	var res = result{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetPolicies(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []model.Policy
	if err := orm.DB.Where(p.Where).Order("sort").Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	tree := model.GeneratePolicyTree(ml)

	type data struct {
		Items []*model.Policy `json:"items"`
	}
	type result struct {
		Code    int    `json:"code"`
		Data    data   `json:"data"`
		Message string `json:"message"`
	}

	var res = result{
		Code: 20000,
		Data: data{
			Items: tree,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeletePolicy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Policy
	if err := orm.DB.Where(&model.Policy{ID: id}).First(&m).Error; err != nil {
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

func UpdatePolicy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Policy
	if err := orm.DB.Where(&model.Policy{ID: id}).First(&m).Error; err != nil {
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

func UpdatePolicySort(c *gin.Context) {
	type sort struct {
		ID       int `json:"id" binding:"required"`
		ParentId int `json:"parent_id" binding:"required"`
		Sort     int `json:"sort" binding:"required"`
	}

	var ss []sort
	if err := c.Bind(&ss); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	for _, s := range ss {
		if err := tx.Model(&model.Policy{}).Where(&model.Policy{ID: s.ID}).
			UpdateColumns(&model.Policy{ParentId: s.ParentId, Sort: s.Sort}).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	tx.Commit()

	type result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	var res = result{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}
