package jenkins

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"regexp"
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
	"github.com/bndr/gojenkins"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	cmdbServe = "http://127.0.0.1:8888"
	cicdURL   = "http://123.60.139.91:888/dingtalk/cicd"
	sonarUrl  = "http://sonar.boulderaitech.com/dashboard"
	// cicdURL = "http://127.0.0.1:9528/dingtalk/cicd"
)

type JobBuild struct {
	ID             string   `json:"id"`
	CorpId         string   `json:"corp_id"`
	AppCode        string   `json:"app_code"`
	AppType        string   `json:"app_type"`
	GitUrl         string   `json:"git_url"`
	Branch         string   `json:"branch"`
	Language       string   `json:"language"`
	Customer       string   `json:"customer"`
	Env            string   `json:"env"`
	DeploymentPath string   `json:"deployment_path"`
	Authors        []string `json:"authors"`
	Messages       []string `json:"messages"`
	BuildNumber    int64    `json:"build_number"`
	BuildUrl       string   `json:"build_url"`
	BuildMode      string   `json:"build_mode"`     // 构建方式：manual人工触发、webhook自动触发(push,merge_request)
	SkipPMVerify   string   `json:"skip_pm_verify"` // 是否需要PM验证
	Profile        string   `json:"profile"`        // 指定maven profile(可选)
}

// 人工创建Jenkins构建任务
func CreateJobBuild(c *gin.Context) {
	var m model.JenkinsBuild
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 信息入库
	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("创建构建任务信息失败："+err.Error()), c)
		return
	}

	var j = &JobBuild{
		ID:             strconv.Itoa(m.ID),
		CorpId:         m.CorpId,
		AppCode:        m.AppCode,
		GitUrl:         m.GitUrl,
		Branch:         m.Branch,
		Language:       m.Language,
		Customer:       m.Customer,
		Env:            m.Env,
		BuildMode:      m.BuildMode,
		DeploymentPath: m.DeploymentPath,
		Profile:        m.Profile,
	}

	// 前端应用获取编译参数
	/* if m.AppType == "前端" {
		url := fmt.Sprintf("%s/v1/openapi/webbuild?customer=%s&env=%s", cmdbServe, m.Customer, m.Env)
		reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
		reqData.Header.Set("Content-Type", "application/json")
		client := &http.Client{}
		resData, err := client.Do(reqData)
		if err != nil {
			logger.Errorf("发送http请求失败！", logrus.Fields{
				"err": err,
			})
			errno.Abort(v.ErrBind, errors.New("获取前端应用编译参数失败："+err.Error()), c)
			return
		}
		defer resData.Body.Close()

		var response struct {
			Data struct {
				Params string `json:"params"`
			} `json:"data"`
		}
		resBody, _ := ioutil.ReadAll(resData.Body)
		if err = json.Unmarshal([]byte(resBody), &response); err != nil {
			logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
				"err": err,
			})
			errno.Abort(v.ErrBind, errors.New("获取前端应用编译参数失败："+err.Error()), c)
			return
		}
		if response.Data.Params == "" {
			errno.Abort(v.ErrBind, errors.New("前端应用编译参数为空，请联系运维配置编译参数"), c)
			return
		}
		j.BuildParams = response.Data.Params
	} */
	fmt.Println("人工构建发布", j)

	// Online、生产发布时，判断是否需要跳过PM验证，默认需要PM验证
	if (m.Env == "prod" || m.Env == "online") && len(m.PM) == 0 {
		j.SkipPMVerify = "true"
	}

	if err := j.invokeJobBuild(); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 给发起人发送通知
	// 获取通知人钉钉UserId
	userId, err := api.GetUserDingtalkUserId(m.BuildUser)
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取发布申请人(%s)对应的钉钉userId失败：%s", m.BuildUser, err.Error())), c)
		return
	}

	// 更新构建任务信息
	m.BuildNumber = strconv.Itoa(int(j.BuildNumber))
	m.BuildUrl = j.BuildUrl
	m.BuildUserid = userId
	if err := orm.DB.Save(&m).Error; err != nil {
		logger.Error("更新构建任务失败：" + err.Error())
	}

	// 发送钉钉通知
	var title = fmt.Sprintf("【START】#%s %s人工发布", m.BuildNumber, m.AppCode)
	var text = fmt.Sprintf(`
#### <font color="#2460E0">%s</font>
---
- **应用**：<font color="#2D303B">%s</font>
- **项目**：<font color="#2D303B">%s</font>
- **环境**：<font color="#2D303B">%s</font>
- **分支**：<font color="#2D303B">%s</font>
- **内容**：<font color="#2D303B">%s</font>
- **时间**：<font color="#2D303B">%s</font>`,
		title, m.AppCode, m.Customer, m.Env, m.Branch, m.Content, m.StartTime.Format("2006-01-02 15:04:05"))
	// 当Online、生产发布时，追加验证、审批环节责任人信息
	if m.Env == "prod" || m.Env == "online" {
		var pmInfo string
		if len(m.PM) > 0 {
			pmInfo = fmt.Sprintf("UAT验证：%s  ", strings.Join(m.PM, ", "))
		}
		text += fmt.Sprintf(`
---
<font color="#6A6C73">%s
主管审批：%s  
运维审批：zhaozhouxing(赵周行)  
应用运维：%s</font>`, pmInfo, m.Leader, strings.Join(m.PE, ", "))
	}
	var params = fmt.Sprintf("corpId=%s&id=%d&build_number=%s&app_code=%s&build_user=%s", m.CorpId, m.ID, m.BuildNumber, m.AppCode, m.BuildUser)
	var btnUrl1 = fmt.Sprintf("%s?page=log&%s", cicdURL, params)
	var btnUrl2 = fmt.Sprintf("%s?page=history&%s", cicdURL, params)
	var ding = &api.DingtalkRobotOfficialActionCardMsg1{
		Title:        title,
		Text:         text,
		ButtonTitle1: "发布进度",
		ButtonUrl1:   btnUrl1,
		ButtonTitle2: "发布历史",
		ButtonUrl2:   btnUrl2,
	}
	userIds := []*string{tea.String(m.BuildUserid)}
	if err := ding.SendOfficialActionCardMsg1(userIds); err != nil {
		logger.Error(errors.New("发送钉钉通知消息失败：" + err.Error()))
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    params,
		"message": "OK",
	})
}

// webhook触发Jenkins构建任务
func (j *JobBuild) WebhookJobBuild() (err error) {
	// 通过giturl获取应用信息
	url := fmt.Sprintf("%s/v1/openapi/repository/appinfo?repository=%s", cmdbServe, j.GitUrl)
	reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
	reqData.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resData, err := client.Do(reqData)
	if err != nil {
		logger.Errorf("发送http请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	var response struct {
		Data struct {
			AppCode        string `json:"app_code"`
			AppName        string `json:"app_name"`
			AppType        string `json:"app_type"`
			Language       string `json:"language"`
			DeploymentPath string `json:"deployment_path"`
		} `json:"data"`
	}
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	j.Customer = "xuelei" // 默认发布项目为雪蕾
	j.Env = "dev"         // 默认发布环境为dev开发环境
	// j.BuildParams = response.Data.BuildParams
	j.DeploymentPath = response.Data.DeploymentPath

	// 前端应用获取编译参数
	/* if response.Data.AppType == "前端" {
		url := fmt.Sprintf("%s/v1/openapi/webbuild?customer=%s&env=%s", cmdbServe, j.Customer, j.Env)
		reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
		reqData.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resData, err = client.Do(reqData)
		if err != nil {
			logger.Errorf("发送http请求失败！", logrus.Fields{
				"err": err,
			})
			return
		}
		defer resData.Body.Close()

		var response struct {
			Data struct {
				Params string `json:"params"`
			} `json:"data"`
		}
		resBody, _ := ioutil.ReadAll(resData.Body)
		if err = json.Unmarshal([]byte(resBody), &response); err != nil {
			logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
				"err": err,
			})
			return
		}
		if response.Data.Params == "" {
			logger.Error("应用编译参数为空！")
			return
		}
		j.BuildParams = response.Data.Params
	} */
	fmt.Println("自动构建任务", j)

	var m = model.JenkinsBuild{
		AppCode:   response.Data.AppCode,
		AppName:   response.Data.AppName,
		AppType:   response.Data.AppType,
		Language:  response.Data.Language,
		GitUrl:    j.GitUrl,
		Branch:    j.Branch,
		Customer:  j.Customer,
		Env:       j.Env,
		Authors:   j.Authors,
		Messages:  j.Messages,
		BuildMode: j.BuildMode,
	}
	if len(j.Authors) > 0 {
		m.BuildUser = j.Authors[0]
	}

	// 获取通知人钉钉UserId
	m.BuildUserid, err = api.GetUserDingtalkUserId(m.BuildUser)
	if err != nil {
		logger.Error(fmt.Sprintf("获取发布申请人(%s)对应的钉钉userId失败：%s", m.BuildUser, err.Error()))
	}

	if err = orm.DB.Create(&m).Error; err != nil {
		logger.Errorf("自动触发构建任务信息入库失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	j.ID = strconv.Itoa(m.ID)
	j.AppCode = m.AppCode
	j.Language = m.Language
	if err = j.invokeJobBuild(); err != nil {
		logger.Errorf("创建自动构建任务失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	// 更新构建任务信息
	m.BuildNumber = strconv.Itoa(int(j.BuildNumber))
	m.BuildUrl = j.BuildUrl
	if err = orm.DB.Save(&m).Error; err != nil {
		logger.Errorf("更新自动构建任务信息失败！", logrus.Fields{
			"err": err,
		})
		err = errors.New("更新自动构建任务信息失败：" + err.Error())
		return
	}

	// merge_request不发送通知
	if m.BuildMode == "merge_request" {
		// TODO: 记录MR信息到jenkins_builds表中
		return
	}

	// 发送钉钉通知
	var title string
	var text string
	var btnTitle1 string
	var btnTitle2 string
	if m.Branch == "develop" {
		title = fmt.Sprintf("【START】#%s %s自动构建", m.BuildNumber, m.AppCode)
		text = fmt.Sprintf(`
#### <font color="#2460E0">%s</font>
---
- **应用**：<font color="#2D303B">%s</font>
- **项目**：<font color="#2D303B">%s</font>
- **环境**：<font color="#2D303B">%s</font>
- **分支**：<font color="#2D303B">%s</font>
- **内容**：<font color="#2D303B">%s</font>
- **时间**：<font color="#2D303B">%s</font>`,
			title, m.AppCode, m.Customer, m.Env, m.Branch, strings.Join(m.Messages, ";"), m.StartTime.Format("2006-01-02 15:04:05"))
		btnTitle1 = "构建进度"
		btnTitle2 = "构建历史"
	} else {
		title = fmt.Sprintf("【START】#%s %s自动化测试", m.BuildNumber, m.AppCode)
		text = fmt.Sprintf(`
#### <font color="#2460E0">%s</font>
---
- **应用**：<font color="#2D303B">%s</font>
- **分支**：<font color="#2D303B">%s</font>
- **内容**：<font color="#2D303B">%s</font>
- **时间**：<font color="#2D303B">%s</font>`,
			title, m.AppCode, m.Branch, strings.Join(m.Messages, ";"), m.StartTime.Format("2006-01-02 15:04:05"))
		btnTitle1 = "测试进度"
		btnTitle2 = "测试历史"
	}
	var params = fmt.Sprintf("corpId=%s&id=%d&build_number=%s&app_code=%s&build_user=%s", m.CorpId, m.ID, m.BuildNumber, m.AppCode, m.BuildUser)
	var btnUrl1 = fmt.Sprintf("%s?page=log&%s", cicdURL, params)
	var btnUrl2 = fmt.Sprintf("%s?page=history&%s", cicdURL, params)
	var ding = &api.DingtalkRobotOfficialActionCardMsg1{
		Title:        title,
		Text:         text,
		ButtonTitle1: btnTitle1,
		ButtonUrl1:   btnUrl1,
		ButtonTitle2: btnTitle2,
		ButtonUrl2:   btnUrl2,
	}
	userIds := []*string{tea.String(m.BuildUserid)}
	if err := ding.SendOfficialActionCardMsg1(userIds); err != nil {
		logger.Error(errors.New("发送钉钉通知消息失败：" + err.Error()))
	}

	return
}

// 发起Jenkins构建任务
func (j *JobBuild) invokeJobBuild() (err error) {
	client, err := createJenkinsClient()
	if err != nil {
		logger.Errorf("初始化Jenkins Client失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	ctx := context.Background()

	job, err := client.GetJob(ctx, jobName)
	if err != nil {
		err = errors.New(fmt.Sprintf("获取任务(%s)信息失败：%s", jobName, err.Error()))
		return
	}

	// 发起构建任务
	var params map[string]string
	jbtye, _ := json.Marshal(j)
	json.Unmarshal(jbtye, &params)
	queueId, err := job.InvokeSimple(ctx, params)
	if err != nil {
		err = errors.New("发起Jenkins构建任务失败：" + err.Error())
		return
	}

	// 通过queueId获取Jenkins构建任务
	build, err := client.GetBuildFromQueueID(ctx, job, queueId)
	if err != nil {
		err = errors.New(fmt.Sprintf("通过queueId(%d)获取Jenkins构建任务失败：%s", queueId, err.Error()))
		return
	}
	j.BuildNumber = build.GetBuildNumber()
	j.BuildUrl = build.GetUrl()

	return
}

type callback struct {
	Step        string `json:"step" binding:"required"` // 回调环节：sonar、post
	ID          string `json:"id" binding:"required"`   // 构建任务id
	SonarStatus string `json:"sonar_status"`            // sonar扫描结果：PASS、NOPASS
}

// Jenkins任务post回调
func JobCallback(c *gin.Context) {
	var cb callback
	if err := c.Bind(&cb); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 更新任务信息并通知发起人
	go func() {
		cb.updateJobInfo()
	}()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func (cb callback) updateJobInfo() {
	client, err := createJenkinsClient()
	if err != nil {
		logger.Error("初始化Jenkins client失败：" + err.Error())
		return
	}

	if cb.Step == "post" {
		// 延时获取任务信息，等待post完成
		time.Sleep(30 * time.Second)
	}

	var m model.JenkinsBuild
	if err := orm.DB.Where("id = ?", cb.ID).First(&m).Error; err != nil {
		logger.Error(errors.New("获取Jenkins build数据库记录失败：" + err.Error()))
		return
	}

	ctx := context.Background()
	job, err := client.GetJob(ctx, jobName)
	if err != nil {
		logger.Error(fmt.Sprintf("获取Jenkins job(%s)信息失败：%s", jobName, err.Error()))
		return
	}

	pr, err := job.GetPipelineRun(ctx, m.BuildNumber)
	if err != nil {
		logger.Error("获取pipeline信息失败：" + err.Error())
		return
	}
	fmt.Println("callback", cb, pr.Status, m.BuildUserid)

	// 构建任务状态
	var status string
	if m.BuildUserid != "" && m.Status != "NOPASS" {
		// 发送任务完成消息
		var color string
		if cb.SonarStatus == "NOPASS" {
			status = "NOPASS"
			color = "#F5A623"
		} else if m.Status == "CANCELED" {
			status = "CANCELED"
			color = "#A7A8AD"
		} else {
			status = pr.Status
			if pr.Status == "SUCCESS" {
				color = "#2FD163"
			} else {
				color = "#FF4D4F"
			}
		}
		title := fmt.Sprintf("【%s】#%s %s", status, m.BuildNumber, m.AppCode)
		switch m.BuildMode {
		case "manual":
			title += "人工发布"
			text := fmt.Sprintf(`
#### <font color="%s">%s</font>
---
- **应用**：<font color="#2D303B">%s</font><br>
- **项目**：<font color="#2D303B">%s</font><br>
- **环境**：<font color="#2D303B">%s</font><br>
- **分支**：<font color="#2D303B">%s</font><br>
- **时间**：<font color="#2D303B">%s</font>`,
				color, title, m.AppCode, m.Customer, m.Env, m.Branch, m.EndTime.Format("2006-01-02 15:04:05"))
			if err := cb.sendMessage(m, title, text, "，发布终止", "发布历史"); err != nil {
				logger.Error(err)
			}

		case "push":
			var text string
			var result string
			var btnTitle2 string
			if m.Branch == "develop" {
				title += "自动构建"
				text = fmt.Sprintf(`
#### <font color="%s">%s</font>
---
- **应用**：<font color="#2D303B">%s</font><br>
- **项目**：<font color="#2D303B">%s</font><br>
- **环境**：<font color="#2D303B">%s</font><br>
- **分支**：<font color="#2D303B">%s</font><br>
- **时间**：<font color="#2D303B">%s</font>`,
					color, title, m.AppCode, m.Customer, m.Env, m.Branch, m.EndTime.Format("2006-01-02 15:04:05"))
				result = "，构建终止"
				btnTitle2 = "构建历史"
			} else {
				title += "自动化测试"
				text = fmt.Sprintf(`
#### <font color="%s">%s</font>
---
- **应用**：<font color="#2D303B">%s</font><br>
- **分支**：<font color="#2D303B">%s</font><br>
- **时间**：<font color="#2D303B">%s</font>`,
					color, title, m.AppCode, m.Branch, m.EndTime.Format("2006-01-02 15:04:05"))
				btnTitle2 = "测试历史"
			}
			if err := cb.sendMessage(m, title, text, result, btnTitle2); err != nil {
				logger.Error(err)
			}

		case "merge_request":
			if cb.SonarStatus == "NOPASS" || pr.Status != "SUCCESS" {
				title += "分支合并"
				text := fmt.Sprintf(`
#### <font color="%s">%s</font>
---
- **应用**：<font color="#2D303B">%s</font><br>
- **分支**：<font color="#2D303B">%s</font><br>
- **时间**：<font color="#2D303B">%s</font>`,
					color, title, m.AppCode, m.Branch, m.EndTime.Format("2006-01-02 15:04:05"))
				if err := cb.sendMessage(m, title, text, "，合并请求终止", "合并历史"); err != nil {
					logger.Error(err)
				}
			} else {
				// TODO: 发送代码REVIEW通知
			}
		}

		// 当status为NOPASS时，终止构建任务
		if status == "NOPASS" {
			buildNumber, _ := strconv.Atoi(m.BuildNumber)
			build, err := client.GetBuild(ctx, jobName, int64(buildNumber))
			if err != nil {
				logger.Error("获取构建任务失败：" + err.Error())
			} else {
				logger.Debug(fmt.Sprintf("停止构建任务：%s/%d", jobName, buildNumber))
				if _, err := build.Stop(ctx); err != nil {
					logger.Error("停止构建任务失败：" + err.Error())
				}
			}
		}
	}

	// 更新build信息
	m.Duration = pr.Duration / 1000
	m.EndTime = time.Unix(0, pr.EndTime*int64(time.Millisecond))
	if m.Status != "NOPASS" && m.Status != "CANCELED" {
		m.Status = status
	}
	if err := orm.DB.Save(&m).Error; err != nil {
		logger.Error("更新构建任务状态信息失败：" + err.Error())
	}

	// 更新stage信息
	var ml []model.JenkinsStage
	for _, stage := range pr.Stages {
		var js = model.JenkinsStage{
			BuildId:   m.ID,
			StageId:   stage.ID,
			Name:      stage.Name,
			StartTime: time.Unix(0, stage.StartTime*int64(time.Millisecond)),
			Duration:  stage.Duration / 1000,
			Status:    stage.Status,
		}
		ml = append(ml, js)
		if err := orm.DB.Where(&model.JenkinsStage{BuildId: m.ID, StageId: stage.ID}).
			Assign(&model.JenkinsStage{StartTime: js.StartTime, Duration: js.Duration, Status: js.Status}).
			FirstOrCreate(&js).Error; err != nil {
			logger.Error("更新构建任务信息失败：" + err.Error())
		}
	}
}

// 发送钉钉通知
func (cb callback) sendMessage(m model.JenkinsBuild, title, text, status, btnTitle2 string) (err error) {
	if cb.SonarStatus == "NOPASS" { // sonar代码质量扫描未通过
		url := fmt.Sprintf("%s?id=%s&branch=%s", sonarUrl, m.AppCode, m.Branch)
		text += fmt.Sprintf(`
- **状态**：<font color="#2D303B">代码质量扫描未通过%s！<br>点击查看扫描结果 %s</font>`, status, url)
		result := map[string]string{
			"status": cb.SonarStatus,
			"url":    url,
		}
		m.SonarResult, _ = json.Marshal(result)
	}
	params := fmt.Sprintf("corpId=%s&id=%d&build_number=%s&app_code=%s&build_user=%s", m.CorpId, m.ID, m.BuildNumber, m.AppCode, m.BuildUser)
	ding := &api.DingtalkRobotOfficialActionCardMsg1{
		Title:        title,
		Text:         text,
		ButtonTitle1: "查看日志",
		ButtonUrl1:   fmt.Sprintf("%s?page=log&%s", cicdURL, params),
		ButtonTitle2: btnTitle2,
		ButtonUrl2:   fmt.Sprintf("%s?page=history&%s", cicdURL, params),
	}
	userIds := []*string{tea.String(m.BuildUserid)}
	if err = ding.SendOfficialActionCardMsg1(userIds); err != nil {
		err = errors.New("发送发布构建任务消息通知失败：" + err.Error())
		return
	}

	return
}

// 获取Jenkins指定任务详情
func GetJobInfo(c *gin.Context) {
	data := c.Query("data")
	if data == "" {
		errno.Abort(v.ErrBind, errors.New("参数data不能为空"), c)
		return
	}
	// data解码
	decodeBytes, err := base64.URLEncoding.DecodeString(data)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("参数data base64解码失败："+err.Error()), c)
		return
	}
	var queryData struct {
		ID        string `json:"id"`
		StageName string `json:"stage_name"`
		Token     string `json:"token"`
	}
	if err := json.Unmarshal(decodeBytes, &queryData); err != nil {
		errno.Abort(v.ErrBind, errors.New("参数data json序列化失败："+err.Error()), c)
		return
	}

	// 获取构建任务信息
	var jb model.JenkinsBuild
	if err := orm.DB.Where("id = ?", queryData.ID).First(&jb).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取构建任务信息失败："+err.Error()), c)
		return
	}

	client, err := createJenkinsClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	ctx := context.Background()

	number, err := strconv.Atoi(jb.BuildNumber)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("参数build_number不能为空或非数字"), c)
		return
	}
	build, err := client.GetBuild(ctx, jobName, int64(number))
	if err != nil {
		logger.Error(fmt.Sprintf("获取Jenkins(job_name:%s,build_number:%s)build信息失败：%s", jobName, jb.BuildNumber, err.Error()))
		errno.Abort(v.ErrBind, errors.New("获取Jenkins build信息失败："+err.Error()), c)
		return
	}

	output := build.GetConsoleOutput(ctx)
	// 从输出日志中获取commit message
	re := regexp.MustCompile(`Commit message:\s"(.*)"`)
	matchs := re.FindAllStringSubmatch(output, -1)
	exists := make(map[string]bool)
	length := len(matchs)
	messages := make([]string, 0)
	for i := 0; i < length; i++ {
		message := matchs[i][1]
		if _, ok := exists[message]; !ok {
			messages = append(messages, message)
			exists[message] = true
		}
	}

	// 从输出日志中获取docker镜像地址
	re = regexp.MustCompile(fmt.Sprintf("docker push (.*myhuaweicloud.com.*%s:%s", jb.AppCode, jb.Branch) + `\.\d+)`)
	images := re.FindStringSubmatch(output)
	var image string
	if len(images) > 0 {
		image = images[1]
	}

	// 更新build任务信息
	if err := orm.DB.Model(&model.JenkinsBuild{}).Where(&model.JenkinsBuild{ID: jb.ID}).
		UpdateColumns(&model.JenkinsBuild{BuildUrl: build.GetUrl(), Messages: messages,
			Image: image, Duration: int64(build.GetDuration())}).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 获取stage信息
	var js model.JenkinsStage
	if err := orm.DB.Where(&model.JenkinsStage{BuildId: jb.ID, Name: queryData.StageName}).First(&js).Error; err != nil {
		if err.Error() != "record not found" {
			logger.Info(fmt.Sprintf("获取stage(build_id:%d,name:%s)信息失败：%s", jb.ID, queryData.StageName, err.Error()))
		}
	}

	// 返回数据处理
	jb.BuildUrl = build.GetUrl()
	jb.StageName = queryData.StageName
	jb.Token = queryData.Token
	jb.Result = js.Result
	jb.Comments = js.Comments
	fmt.Println("jobInfo", jb)

	c.JSON(http.StatusOK, jb)
}

// 获取Jenkins构建步骤列表
func GetJobStages(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		errno.Abort(v.ErrBind, errors.New("参数id不能为空"), c)
		return
	}
	buildNumber := c.Query("build_number")
	if buildNumber == "" {
		errno.Abort(v.ErrBind, errors.New("参数buildNumber不能为空"), c)
		return
	}

	client, err := createJenkinsClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	ctx := context.Background()

	var jb model.JenkinsBuild
	if err := orm.DB.Where("id = ?", id).First(&jb).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取Jenkins build数据库记录失败："+err.Error()), c)
		return
	}

	job, err := client.GetJob(ctx, jobName)
	if err != nil {
		logger.Error(fmt.Sprintf("获取Jenkins job(%s)信息失败：%s", jobName, err.Error()))
		errno.Abort(v.ErrBind, errors.New("获取Jenkins job信息失败："+err.Error()), c)
		return
	}

	retryCount := 0
	pr, err := getJobPipelineRun(ctx, job, buildNumber, retryCount)
	if err != nil {
		logger.Error(err)
		errno.Abort(v.ErrBind, err, c)
		return
	}

	jb.Duration = pr.Duration / 1000
	jb.EndTime = time.Unix(0, pr.EndTime*int64(time.Millisecond))
	if jb.Status != "NOPASS" && jb.Status != "CANCELED" {
		jb.Status = pr.Status
	}
	if err := orm.DB.Save(&jb).Error; err != nil {
		logger.Error("更新构建任务状态信息失败：" + err.Error())
	}

	var jsl []model.JenkinsStage
	for _, stage := range pr.Stages {
		var js = model.JenkinsStage{
			BuildId:   jb.ID,
			StageId:   stage.ID,
			Name:      stage.Name,
			StartTime: time.Unix(0, stage.StartTime*int64(time.Millisecond)),
			Duration:  stage.Duration / 1000,
			Status:    stage.Status,
		}
		jsl = append(jsl, js)
		if err := orm.DB.Where(&model.JenkinsStage{BuildId: jb.ID, StageId: stage.ID}).
			Assign(&model.JenkinsStage{StartTime: js.StartTime, Duration: js.Duration, Status: js.Status}).
			FirstOrCreate(&js).Error; err != nil {
			logger.Error(err)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"stages": jsl,
			"status": pr.Status,
		},
		"message": "OK",
	})
}

func getJobPipelineRun(ctx context.Context, job *gojenkins.Job, id string, retryCount int) (pr *gojenkins.PipelineRun, err error) {
	if pr, err = job.GetPipelineRun(ctx, id); err == nil {
		return
	} else if retryCount <= retryMax {
		time.Sleep(1 * time.Second)
		retryCount += 1
		fmt.Println("getJobPipelineRun", retryCount)
		if pr, err = getJobPipelineRun(ctx, job, id, retryCount); err == nil {
			return
		}
	} else {
		err = errors.New("获取pipeline信息失败：" + err.Error())
	}

	return
}

// 获取Jenkins构建任务日志
func GetJobLog(c *gin.Context) {
	buildNumber := c.Query("build_number")
	if buildNumber == "" {
		errno.Abort(v.ErrBind, errors.New("参数buildNumber不能为空"), c)
		return
	}

	client, err := createJenkinsClient()
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("创建jenkins客户端连接失败："+err.Error()), c)
		return
	}
	ctx := context.Background()

	retryCount := 0
	number, _ := strconv.Atoi(buildNumber)
	build, err := getJobBuild(ctx, client, int64(number), retryCount)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("获取Jenkins build信息失败："+err.Error()), c)
		return
	}

	output := build.GetConsoleOutput(ctx)

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    output,
		"message": "OK",
	})
}

func getJobBuild(ctx context.Context, client *gojenkins.Jenkins, buildNumber int64, retryCount int) (build *gojenkins.Build, err error) {
	if build, err = client.GetBuild(ctx, jobName, buildNumber); err == nil {
		return
	} else if retryCount <= retryMax {
		time.Sleep(1 * time.Second)
		retryCount += 1
		if build, err = getJobBuild(ctx, client, buildNumber, retryCount); err == nil {
			return
		}
	} else {
		err = errors.New(fmt.Sprintf("获取Jenkins(job_name:%s,build_number:%d)build信息失败：%s", jobName, buildNumber, err.Error()))
	}

	return
}

// 构建历史
func GetJobHistories(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var wheres []string
	buildMode := c.Query("build_mode")
	if buildMode == "manual" {
		wheres = append(wheres, "build_mode = 'manual'")
	} else if buildMode == "webhook" {
		wheres = append(wheres, "build_mode != 'manual'")
	}
	status := c.Query("status")
	if status != "" {
		var subWheres []string
		statuses := strings.Replace(status, "|", "','", -1)
		subWheres = append(subWheres, fmt.Sprintf("status IN ('%s')", statuses))
		if strings.Contains(status, "OTHER") {
			subWheres = append(subWheres, "status NOT IN ('IN_PROGRESS', 'PAUSED_PENDING_INPUT', 'NOPASS', 'CANCELED', 'SUCCESS', 'FAILED', 'FAILURE')")
		}
		wheres = append(wheres, strings.Join(subWheres, " OR "))
	}
	appCode := c.Query("app_code")
	if appCode != "" {
		wheres = append(wheres, fmt.Sprintf("app_code = '%s'", appCode))
	}
	appCodes := c.Query("app_codes")
	if appCodes != "" {
		arr := strings.Split(appCodes, ",")
		wheres = append(wheres, fmt.Sprintf("app_code IN ('%s')", strings.Join(arr, "','")))
	}
	date := c.Query("date")
	if date != "" {
		wheres = append(wheres, fmt.Sprintf("start_time BETWEEN '%s 00:00:00' AND '%s 23:59:59'", date, date))
	}

	if len(wheres) > 0 {
		if p.Where == "" {
			p.Where = strings.Join(wheres, " AND ")
		} else {
			p.Where += " AND " + strings.Join(wheres, " AND ")
		}
	}

	var cnt int
	if err := orm.DB.Model(&model.JenkinsBuild{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []model.JenkinsBuild
	if err := orm.DB.Where(p.Where).Order("id desc").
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

// 停止构建任务
func StopJobBuild(c *gin.Context) {
	buildNumber, err := strconv.Atoi(c.Param("build_number"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	client, err := createJenkinsClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	ctx := context.Background()

	retryCount := 0
	build, err := getJobBuild(ctx, client, int64(buildNumber), retryCount)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("获取Jenkins build信息失败："+err.Error()), c)
		return
	}

	if _, err := build.Stop(ctx); err != nil {
		errno.Abort(v.ErrBind, errors.New("停止构建任务失败："+err.Error()), c)
		return
	}

	// 更新任务状态
	if err := orm.DB.Model(&model.JenkinsBuild{}).Where(&model.JenkinsBuild{BuildNumber: c.Param("build_number")}).
		Update("status", "CANCELED").Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("更新构建任务状态失败："+err.Error()), c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}
