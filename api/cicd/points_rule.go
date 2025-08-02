package cicd

import (
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

func CreatePointsRule(c *gin.Context) {
	var m model.CicdPointsRule
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	m.Bind(c, "c")
	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func GetPointsRule(c *gin.Context) {
	var m model.CicdPointsRule
	if err := orm.DB.First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

func UpdatePointsRule(c *gin.Context) {
	var m model.CicdPointsRule
	if err := orm.DB.First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	m.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}
