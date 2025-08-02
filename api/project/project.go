package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"job/api"
	"job/model"
	"job/orm"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func CreateProject(c *gin.Context) {
	var m model.Project
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	if err := getProjectType(&m); err != nil {
		errno.Abort(v.ErrDatabase, err, c)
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

	// 记录里程碑信息（默认不发布)
	if err := tx.Create(&model.ProjectMilestone{ProjectId: m.ID, TemplateId: m.Milestone.TemplateId, Milestones: m.Milestone.Milestones,
		Roles: m.Milestone.Roles, Invalids: m.Milestone.Invalids, Version: 1, Release: false}).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 获取项目当前状态对应的状态ID
func GetStatusId(count int) (id int, err error) {
	var m model.ProjectStatus
	if err = orm.DB.Where("(parameter->>'matter')::int <= ?", count).
		Order("parameter->>'matter' DESC").First(&m).Error; err != nil {
		if err.Error() == "record not found" {
			if err = orm.DB.Order("parameter->>'matter'").First(&m).Error; err != nil {
				return
			}
		} else {
			return
		}
	}

	return m.ID, nil
}

func GetProjectById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Project
	if err := orm.DB.Where(&model.Project{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取里程碑信息
	var pm model.ProjectMilestone
	// 当指定版本时，获取对应版本配置；未指定时，获取发布版本配置
	version := c.Query("version")
	if version != "" {
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID}).Where("version = ?", version).First(&pm).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	} else {
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID, Release: true}).First(&pm).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}
	m.Milestone = pm
	// 获取最大版本号
	var pm1 model.ProjectMilestone
	if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID}).Order("id desc").First(&pm1).Error; err == nil {
		m.MaxVersion = pm1.Version
	}

	// 获取项目当前状态
	var s model.ProjectStatusHistory
	if err := orm.DB.Where(&model.ProjectStatusHistory{ProjectId: m.ID}).Order("id DESC").First(&s).Error; err == nil {
		// errno.Abort(v.ErrDatabase, err, c)
		// return
		m.Status, _ = json.Marshal(s)
	}

	// 获取附加信息
	addition := c.Query("addition")
	if addition == "expired_matters" {
		m.GetExpiredMattersInfo()
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

func GetProjects(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []*model.Project
	var cnt int

	// 我负责的
	owner := c.Query("owner") // 用户ID
	// 我参与的（含我负责的）
	involved := c.Query("involved") // 用户ID
	// 根据需要获取各项目当前状态，逾期里程碑任务信息
	addition := c.Query("addition")

	var wheres []string
	if owner != "" {
		wheres = append(wheres, fmt.Sprintf("owner like '%s:%%'", owner))
	}
	if involved != "" {
		wheres = append(wheres, fmt.Sprintf("('%s' = ANY(members) OR owner like '%s:%%')", involved, involved))
	}
	if len(wheres) > 0 {
		where := strings.Join(wheres, " AND ")
		if p.Where != "" {
			p.Where += fmt.Sprintf(" AND %s", where)
		} else {
			p.Where = fmt.Sprintf(" AND %s", where)
		}
	}

	if err := orm.DB.Model(&model.Project{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	for _, m := range ml {
		// 最大版本号
		var p1 model.ProjectMilestone
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID}).Order("id desc").First(&p1).Error; err == nil {
			m.Milestone = p1
			m.MaxVersion = p1.Version
		}
		// 发布的版本号
		var p2 model.ProjectMilestone
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID, Release: true}).First(&p2).Error; err == nil {
			m.Milestone = p2 // 使用发布版本覆盖最大版本配置
			m.Release = p2.Version
		}
		// 项目状态
		var s model.ProjectStatusHistory
		if err := orm.DB.Where("project_id = ?", m.ID).Order("id DESC").First(&s).Error; err != nil {
			logger.Error("获取项目当前状态失败：" + err.Error())
			continue
		}
		m.Status, _ = json.Marshal(s)
		// 获取逾期里程碑任务信息
		if addition == "expired_matters" {
			m.GetExpiredMattersInfo()
		}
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

func DeleteProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Project
	if err := orm.DB.Where(&model.Project{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := tx.Delete(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var pml []model.ProjectMilestone
	if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID}).Find(&pml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	for _, pm := range pml {
		pm.BaseModel.Bind(c, "d", pm.ID, orm.DB.NewScope(pm).TableName())
		if err := tx.Delete(&pm).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func UpdateProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Project
	if err := orm.DB.Where(&model.Project{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	// 判断更新的是否为发布版本
	/* if m.Released {
		// 获取发布版本更新时间
		var pm model.ProjectMilestone
		if err := orm.DB.Select("updated_at").Where(&model.ProjectMilestone{ProjectId: m.ID, Release: true}).First(&pm).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

		if m.Milestone.UpdatedAt != pm.UpdatedAt {
			errno.Abort(v.ErrDatabase, errors.New("当前配置非最新发布版本，请刷新后基于已发布版本重试"), c)
			return
		}
	} */

	// 开启事务
	tx := orm.DB.Begin()

	// 更新项目基础信息
	m.BaseModel.Bind(c, "u")
	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 判断是否更新了里程碑信息
	var pm1 model.ProjectMilestone
	if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID, TemplateId: m.Milestone.TemplateId,
		Milestones: m.Milestone.Milestones, Roles: m.Milestone.Roles, Version: m.Milestone.Version}).First(&pm1).Error; err != nil {
		if err.Error() == "record not found" {
			// 有更新
			// 获取最大version
			var pm2 model.ProjectMilestone
			if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID}).Order("version desc").First(&pm2).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			npm := m.Milestone
			npm.Release = false
			if pm2.Release {
				// 创建新版本
				npm.ID = 0
				npm.Version = pm2.Version + 1
				npm.BaseModel.Bind(c, "c")
				if err := tx.Create(&npm).Error; err != nil {
					tx.Rollback()
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
			} else {
				// 更新最大版本配置，不新增版本
				npm.ID = pm2.ID
				npm.Version = pm2.Version
				npm.BaseModel.Bind(c, "u")
				if err := tx.Save(&npm).Error; err != nil {
					tx.Rollback()
					errno.Abort(v.ErrDatabase, err, c)
					return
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

type scenegroupResponseBody struct {
	Result struct {
		OpenConversationId string `json:"open_conversation_id"` // 群ID
		ChatId             string `json:"chat_id"`              // 会话ID
	} `json:"result"` // 返回结果
	Success   bool   `json:"success"`    // 调用是否成功
	Errmsg    string `json:"errmsg"`     // 返回码描述
	Errcode   int    `json:"errcode"`    // 返回码
	RequestId string `json:"request_id"` // 请求ID
}

// 创建项目群
func createDingtalkSceneGroup(title, owner string, userIds []string) (openConversationId string, err error) {
	accessToken, err := api.GetDingtalkAccessToken()
	if err != nil {
		err = errors.New("获取钉钉access_token失败：" + err.Error())
		return
	}

	type createRequestBody struct {
		Title       string `json:"title"`         // 群名称
		TemplateId  string `json:"template_id"`   // 群模板ID
		OwnerUserId string `json:"owner_user_id"` // 群主userid
		UserIds     string `json:"user_ids"`      // 群成员userid列表: user01,user02
	}

	// 群成员userId
	/* userIds, err := getProjectMembers(m.Milestone.Roles)
	if err != nil {
		err = errors.New("获取群成员userId失败：" + err.Error())
		return
	} */
	request := createRequestBody{
		Title:       title,
		TemplateId:  "1a322d9e-900a-45da-947f-62514a0c56ee",
		OwnerUserId: strings.Split(owner, ":")[1],
		UserIds:     strings.Join(userIds, ","),
	}
	reqBody, _ := json.Marshal(request)
	url := fmt.Sprintf("%s/topapi/im/chat/scenegroup/create?access_token=%s", api.DingtalkOAPIServe, tea.StringValue(accessToken))
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer([]byte(reqBody)))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resData, err := client.Do(req)
	if err != nil {
		logger.Errorf("发送http请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	var response scenegroupResponseBody
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	if response.Success {
		openConversationId = response.Result.OpenConversationId
	} else {
		err = errors.New(response.Errmsg)
	}

	return
}

// 更新项目群信息：群名称、群主
func updateDingtalkSceneGroup(m model.Project) (err error) {
	accessToken, err := api.GetDingtalkAccessToken()
	if err != nil {
		err = errors.New("获取钉钉access_token失败：" + err.Error())
		return
	}

	type updateRequestBody struct {
		OpenConversationId string `json:"open_conversation_id"` // 群ID
		Title              string `json:"title"`                // 群名称
		OwnerUserId        string `json:"owner_user_id"`        // 群主userid
	}

	request := updateRequestBody{
		OpenConversationId: m.Scenegroup,
		Title:              m.Name,
		OwnerUserId:        strings.Split(m.Owner, "(")[0],
	}
	reqBody, _ := json.Marshal(request)
	url := fmt.Sprintf("%s/topapi/im/chat/scenegroup/update?access_token=%s", api.DingtalkOAPIServe, tea.StringValue(accessToken))
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer([]byte(reqBody)))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resData, err := client.Do(req)
	if err != nil {
		logger.Errorf("发送http请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	var response scenegroupResponseBody
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	return
}

// 新增项目群成员
func addDingtalkSceneGroupMember(openConversationId, userIds string) (err error) {
	accessToken, err := api.GetDingtalkAccessToken()
	if err != nil {
		err = errors.New("获取钉钉access_token失败：" + err.Error())
		return
	}

	type updateRequestBody struct {
		OpenConversationId string `json:"open_conversation_id"` // 群ID
		UserIds            string `json:"user_ids"`             // 群成员userid列表: user01,user02
	}

	request := updateRequestBody{
		OpenConversationId: openConversationId,
		UserIds:            userIds,
	}
	reqBody, _ := json.Marshal(request)
	url := fmt.Sprintf("%s/topapi/im/chat/scenegroup/member/add?access_token=%s", api.DingtalkOAPIServe, tea.StringValue(accessToken))
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer([]byte(reqBody)))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resData, err := client.Do(req)
	if err != nil {
		logger.Errorf("发送http请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	var response scenegroupResponseBody
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	return
}

func getProjectMembers(roles json.RawMessage) (ids, userids []string, err error) {
	var rows []struct {
		RoleId  int      `json:"role_id"`
		Members []string `json:"members"`
	}
	if err = json.Unmarshal(roles, &rows); err != nil {
		return
	}

	exists := make(map[string]bool)
	for _, row := range rows {
		for _, member := range row.Members {
			arr := strings.Split(member, ":")
			if len(arr) > 0 {
				id := arr[0]
				userid := arr[1]
				if _, ok := exists[id]; !ok {
					ids = append(ids, id)
					userids = append(userids, userid)
					exists[id] = true
				}
			}
		}
	}

	return
}

// 获取项目历史状态列表
func GetProjectStatusHistories(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&model.ProjectStatusHistory{}).Where(&model.ProjectStatusHistory{ProjectId: id}).
		Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []*model.ProjectStatusHistory
	if err := orm.DB.Where(&model.ProjectStatusHistory{ProjectId: id}).Where(p.Where).
		Order(p.Order).Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": ml,
			"total": len(ml),
		},
		"message": "OK",
	})
}

// 更新里程碑任务进度
func UpdateProjectProgress(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Key      string `json:"key"` // 里程碑index:任务ID
		Standard struct {
			Type         string `json:"type"`
			DocumentId   int    `json:"document_id"`
			DocumentName string `json:"document_name"`
			DocumentURL  string `json:"document_url"`
			Checklist    []struct {
				Name    string `json:"name"`
				Checked bool   `json:"checked"`
			} `json:"checklist"`
		}
		Status   string `json:"status"`   // 完成状态
		Duration int    `json:"duration"` // 任务耗时（小时）
		Remark   string `json:"remark"`   // 备注
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Project
	if err := orm.DB.Where(&model.Project{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var progress model.ProjectProgress
	if err := json.Unmarshal(m.Progress, &progress); err != nil {
		errno.Abort(v.ErrDataParse, err, c)
		return
	}

	progress[body.Key] = model.ProjectProgressInfo{
		Standard:  body.Standard,
		Status:    body.Status,
		Duration:  body.Duration,
		Remark:    body.Remark,
		UpdatedBy: fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname")),
		UpdatedAt: time.Now(),
	}

	m.Progress, err = json.Marshal(progress)
	if err != nil {
		errno.Abort(v.ErrDataParse, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 获取项目所有里程碑版本
func GetProjectMilestonesById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	s := c.DefaultQuery("select", "*")

	var m model.Project
	if err := orm.DB.Where(&model.Project{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var vl []model.ProjectMilestone
	if err := orm.DB.Select(s).Where(&model.ProjectMilestone{ProjectId: id}).Order(p.Order).Find(&vl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	m.Milestones = vl

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

// 发布版本
func ReleaseProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Version int `json:"version"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Project
	if err := orm.DB.Where(&model.Project{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	var pm1 model.ProjectMilestone
	if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: id, Release: true}).First(&pm1).Error; err != nil {
		if err.Error() == "record not found" {
			// 项目还未发布，获取当前版本直接发布
			if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: id, Version: body.Version}).First(&pm1).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			pm1.Release = true
			pm1.BaseModel.Bind(c, "u")
			if err := tx.Save(&pm1).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			m.Released = true
			m.BaseModel.Bind(c, "u")
			if err := tx.Save(&m).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			tx.Commit()

			c.JSON(http.StatusOK, gin.H{
				"code":    20000,
				"message": "OK",
			})
			return
		}

		// 其他错误，直接报错返回
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 获取里程碑信息中项目角色信息
	_, oldUseridList, _ := getProjectMembers(pm1.Roles)
	oldUseridStr := strings.Join(oldUseridList, ",")

	// 先将已有release置为false
	var sql = "UPDATE job_project_milestones SET release = false WHERE project_id = ? AND release = true AND version <> ?"
	if err := tx.Exec(sql, id, body.Version).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 将指定version release置为true
	var pm2 model.ProjectMilestone
	if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: id, Version: body.Version}).First(&pm2).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	pm2.Release = true
	pm2.BaseModel.Bind(c, "u")
	if err := tx.Save(&pm2).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 更新项目类型
	if pm1.TemplateId != pm2.TemplateId {
		m.Milestone = pm2
		if err := getProjectType(&m); err != nil {
			logger.Error("获取项目类型出错：" + err.Error())
		}
	}

	// 创建或更新项目群
	newIds, newUseridList, _ := getProjectMembers(pm2.Roles)
	newUseridStr := strings.Join(newUseridList, ",")
	if m.Scenegroup != "" {
		// 更新群成员
		if newUseridStr != oldUseridStr {
			if err := addDingtalkSceneGroupMember(m.Scenegroup, newUseridStr); err != nil {
				errno.Abort(v.ErrThirdParty, err, c)
				return
			}
		}
	}

	m.Members = newIds
	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
		tx.Rollback()
		logger.Error("更新项目类型失败：" + err.Error())
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 获取项目类型（从项目模板中）
func getProjectType(p *model.Project) (err error) {
	var pt model.ProjectTemplate
	if err = orm.DB.Select("type").Where(&model.ProjectTemplate{ID: p.Milestone.TemplateId}).First(&pt).Error; err != nil {
		return
	}
	p.Type = pt.Type

	return
}

// 创建项目群（钉钉）
func CreateProjectScenegroup(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Operate    string   `json:"operate" binding:"required"`    // 操作类型：create, recreate
		Title      string   `json:"title" binding:"required"`      // 群名称
		Owner      string   `json:"owner" binding:"required"`      // 项目负责人（群主）
		Members    []string `json:"members" binding:"required"`    // 群成员（项目各角色成员）
		Additional []string `json:"additional" binding:"required"` // 增补人员
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if body.Operate == "create" {
		// 判断是否已经建群
		var m model.Project
		if err := orm.DB.Where(&model.Project{ID: id}).First(&m).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		if m.Scenegroup != "" {
			errno.Abort(v.ErrBind, errors.New("当前项目已建项目群"), c)
			return
		}
	}

	// 钉钉群成员，默认将PMO赵周行添加到所有项目群中
	userIds := []string{"16204562780577662"}
	// 处理群成员，提取钉钉userid
	for _, member := range body.Members {
		userIds = append(userIds, strings.Split(member, ":")[1])
	}
	for _, ad := range body.Additional {
		userIds = append(userIds, strings.Split(ad, ":")[1])
	}

	// 创建钉钉项目群
	openConversationId, err := createDingtalkSceneGroup(body.Title, body.Owner, userIds)
	if err != nil {
		errno.Abort(v.ErrThirdParty, err, c)
		return
	}

	if err := orm.DB.Model(&model.Project{}).Where(&model.Project{ID: id}).
		UpdateColumn(&model.Project{Scenegroup: openConversationId}).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 获取所有可用里程碑任务，包含：里程碑任务、项目间依赖任务、JIRA任务
func GetAllMatters(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取所有里程碑任务列表
	var pml []model.ProjectMilestoneMatter
	if err := orm.DB.Where("type = 'public' OR ? =  ANY(project_ids)", id).Find(&pml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取所有已发布的项目列表
	var pl model.Project
	if err := orm.DB.Find(&pl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 处理里程碑任务列表：按公共和私有分类

}

// 更新里程碑任务节点
func PatchProjectMilestoneMatter(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Object  string   `json:"object"`  // 修改对象: ids/user/dateline
		Key     string   `json:"key"`     // 节点Key
		Index   int      `json:"index"`   // 里程碑序号
		Level   int      `json:"level"`   // 节点level
		Parents []string `json:"parents"` // 父节点key
		Data    struct {
			ID       interface{}     `json:"id"`       // 节点ID
			Label    string          `json:"label"`    // 节点名称
			IDs      []interface{}   `json:"ids"`      // 修改对象值
			User     string          `json:"user"`     // 修改对象值
			Dateline time.Time       `json:"dateline"` // 修改对象值
			Detail   json.RawMessage `json:"detail"`   // 辅助详情信息
		} `json:"data"` // 数据
		RoleChanged bool            `json:"role_changed"` // 角色内容是否有修改
		Roles       json.RawMessage `json:"roles"`        // 修改后的项目角色值
		Operate     string          `json:"operate"`      // 操作类型: create/update/delete
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 获取已发布里程碑配置
	var pm model.ProjectMilestone
	if err := tx.Where(&model.ProjectMilestone{ProjectId: id, Release: true}).First(&pm).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var milestones []struct {
		Title    string                   `json:"title"`
		Type     string                   `json:"type"`
		Icon     string                   `json:"icon"`
		Size     string                   `json:"size"`
		Matters  []*model.MilestoneMatter `json:"matters"`
		Dateline time.Time                `json:"dateline"`
	}
	json.Unmarshal(pm.Milestones, &milestones)

	for index, ms := range milestones {
		for _, m := range ms.Matters {
			if index == body.Index {
				switch body.Level {
				case 1:
					if body.Operate == "create" {
						ms.Matters = append(ms.Matters, &model.MilestoneMatter{
							Key:      body.Key,
							ID:       body.Data.ID,
							Label:    body.Data.Label,
							IDs:      body.Data.IDs,
							User:     body.Data.User,
							Detail:   body.Data.Detail,
							Dateline: body.Data.Dateline,
						})
					} else {
						if m.Key == body.Key {
							if body.Operate == "update" {
								switch body.Object {
								case "ids":
									m.ID = body.Data.ID
									m.Label = body.Data.Label
									m.IDs = body.Data.IDs
									m.User = body.Data.User
									m.Detail = body.Data.Detail
									m.Dateline = body.Data.Dateline
									break
								case "user":
									m.User = body.Data.User
									break
								case "dateline":
									m.Dateline = body.Data.Dateline
								}
							} else {
								// 删除
							}
						}
					}
					break

				case 2:
					if m.Key == body.Parents[0] {
						if body.Operate == "create" {
							m.Children = append(m.Children, &model.MilestoneMatter{
								Key:      body.Key,
								ID:       body.Data.ID,
								Label:    body.Data.Label,
								IDs:      body.Data.IDs,
								User:     body.Data.User,
								Detail:   body.Data.Detail,
								Dateline: body.Data.Dateline,
							})
						} else {
							for i, child := range m.Children {
								if child.Key == body.Key {
									if body.Operate == "update" {
										switch body.Object {
										case "ids":
											child.ID = body.Data.ID
											child.Label = body.Data.Label
											child.IDs = body.Data.IDs
											child.User = body.Data.User
											child.Detail = body.Data.Detail
											child.Dateline = body.Data.Dateline
											break
										case "user":
											child.User = body.Data.User
											break
										case "dateline":
											child.Dateline = body.Data.Dateline
										}
									} else if body.Operate == "delete" {
										m.Children = append(m.Children[:i], m.Children[i+1:]...)
									}
								}
							}
						}
					}
					break

				case 3:
					if m.Key == body.Parents[0] {
						for _, child1 := range m.Children {
							if child1.Key == body.Parents[1] {
								if body.Operate == "create" {
									child1.Children = append(child1.Children, &model.MilestoneMatter{
										Key:      body.Key,
										ID:       body.Data.ID,
										Label:    body.Data.Label,
										IDs:      body.Data.IDs,
										User:     body.Data.User,
										Detail:   body.Data.Detail,
										Dateline: body.Data.Dateline,
									})
								} else {
									for i, child2 := range child1.Children {
										if child2.Key == body.Key {
											if body.Operate == "update" {
												switch body.Object {
												case "ids":
													child2.ID = body.Data.ID
													child2.Label = body.Data.Label
													child2.IDs = body.Data.IDs
													child2.User = body.Data.User
													child2.Detail = body.Data.Detail
													child2.Dateline = body.Data.Dateline
													break
												case "user":
													child2.User = body.Data.User
													break
												case "dateline":
													child2.Dateline = body.Data.Dateline
												}
											} else if body.Operate == "delete" {
												child1.Children = append(child1.Children[:i], child1.Children[i+1:]...)
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	pm.Milestones, _ = json.Marshal(milestones)

	if body.RoleChanged {
		pm.Roles = body.Roles
	}

	pm.BaseModel.Bind(c, "u")
	if err := tx.Save(&pm).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDataParse, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}
