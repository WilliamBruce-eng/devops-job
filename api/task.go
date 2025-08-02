package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"job/api/exector"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

func CreateTask(c *gin.Context) {
	var m model.Task
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	// 获取tool信息
	var t model.Tool
	if err := orm.DB.Where(&model.Tool{ID: m.ToolId}).First(&t).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// TODO：任务参数（入参）校验

	// 创建任务
	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 异步执行任务
	if m.Status == "running" {
		go execute(c, m, t)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 执行任务
func execute(c *gin.Context, task model.Task, tool model.Tool) {
	var config struct {
		Api     map[string]interface{}
		Script  map[string]interface{}
		Ansible map[string]interface{}
	}
	var input struct {
		FormDesc map[string]struct {
			Field string
		}
		Order []string
	}
	var output struct {
		FormDesc map[string]struct {
			Field string
		}
	}
	json.Unmarshal(tool.Config, &config)
	json.Unmarshal(tool.Input, &input)
	json.Unmarshal(tool.Output, &output)

	var inMap map[string]interface{}
	json.Unmarshal(task.Input, &inMap)
	var inKVs []map[string]interface{}
	// key与field转换
	for _, key := range input.Order {
		inKVs = append(inKVs, map[string]interface{}{
			"key":   input.FormDesc[key].Field,
			"value": inMap[key],
		})
	}

	switch strings.ToLower(tool.Type) {
	case "api":
		if _, ok := config.Api["token"]; !ok {
			// 从cookie中获取token
			cookie, _ := c.Request.Cookie("User-Token")
			config.Api["token"] = cookie.Value
		}
		res, err := exector.NewRequest(config.Api, inKVs, output.FormDesc)
		if err != nil {
		}
		fmt.Println("response:", res)

	case "script":
		err := exector.NewScript(task.ID, task.Name, config.Script, inKVs, output.FormDesc)
		fmt.Println(task.ID, tool.Type, err)

	default:
		fmt.Println(task.ID, tool.Type)
	}
}

func GetTaskById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Task
	if err := orm.DB.Where(&model.Task{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int        `json:"code"`
		Data    model.Task `json:"data"`
		Message string     `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetTasks(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []model.Task
	var cnt int
	if err := orm.DB.Model(&model.Task{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items []model.Task `json:"items"`
			Total int          `json:"total"`
		}{
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Task
	if err := orm.DB.Where(&model.Task{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func UpdateTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Task
	if err := orm.DB.Where(&model.Task{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var status1 = m.Status
	c.BindJSON(&m)
	var status2 = m.Status

	// 开启事务
	tx := orm.DB.Begin()

	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 异步执行任务
	if status1 == "pending" && status2 == "running" {
		var t model.Tool
		if err := tx.Where(&model.Tool{ID: m.ToolId}).First(&t).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		go execute(c, m, t)
	}

	tx.Commit()

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func ExecuteTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Task
	if err := orm.DB.Where(&model.Task{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if m.Status == "pending" {
		var t model.Tool
		if err := orm.DB.Where(&model.Tool{ID: m.ToolId}).First(&t).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 更新状态
		m.Status = "running"
		if err := orm.DB.Save(&m).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 异步执行任务
		go execute(c, m, t)
	} else {
		errno.Abort(v.ErrBind, errors.New("当前任务不是pending状态，不能执行！"), c)
		return
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
