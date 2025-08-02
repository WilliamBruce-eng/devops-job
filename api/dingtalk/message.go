package dingtalk

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"job/api"
	"job/api/jenkins"
	"job/model"
	"job/orm"

	dingtalkrobot_1_0 "github.com/alibabacloud-go/dingtalk/robot_1_0"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	cmdbServer = "http://127.0.0.1:8888"
	cicdURL    = "http://123.60.139.91:888/dingtalk/cicd"
	// cicdURL   = "http://127.0.0.1:9528/dingtalk/cicd"
	ENV = map[string]string{
		"dev":    "开发环境",
		"sit":    "SIT环境",
		"uat":    "UAT环境",
		"online": "WWW环境",
		"prod":   "生产环境",
	}
)

type DingtalkMessage struct {
	StageName   string      `json:"stage_name" binding:"required"`   // 流程步骤名称：UAT验证、主管审批、运维审批、应用发布、功能验收
	ID          string      `json:"id" binding:"required"`           // job_jenkins_builds.id（信息入库后ID）
	CorpId      string      `json:"corp_id"`                         // 钉钉corpId
	BuildNumber string      `json:"build_number" binding:"required"` // 构建编号
	Token       string      `json:"token" binding:"required"`        // 校验码
	BuildUrl    string      `json:"build_url"`                       // 构建URL
	AppCode     string      `json:"app_code"`                        // 应用app_code
	AppName     string      `json:"app_name"`                        // 应用名称
	Env         string      `json:"env"`                             // 发布环境
	Branch      string      `json:"branch"`                          // 应用分支
	Content     interface{} `json:"content"`                         // 发布内容：原始为string，处理后为[]string
	BuildUser   string      `json:"build_user"`                      // 任务发起人
	// 自动反馈
	AutoActionResult string `json:"auto_action_message"` // 自动反馈信息
}

// 发送钉钉消息
func SendMessage(c *gin.Context) {
	var m DingtalkMessage
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 根据id获取构建任务信息
	var jb model.JenkinsBuild
	if err := orm.DB.Where("id = ?", m.ID).First(&jb).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("根据id获取构建任务信息失败："+err.Error()), c)
		return
	}
	// 更新build_number
	if jb.BuildNumber == "" {
		jb.BuildNumber = m.BuildNumber
		if err := orm.DB.Save(&jb).Error; err != nil {
			errno.Abort(v.ErrDatabase, errors.New("更新构建任务build_number失败："+err.Error()), c)
			return
		}
	}
	// 初始化数据
	m.CorpId = jb.CorpId
	m.AppCode = jb.AppCode
	m.AppName = jb.AppName
	m.Branch = jb.Branch
	m.Content = jb.Content
	m.BuildUser = jb.BuildUser
	// 发布环境
	if value, ok := ENV[jb.Env]; ok {
		m.Env = value
	}

	// 要通知的钉钉UserId列表
	var userIds []*string
	var err error
	switch m.StageName {
	case "UAT验证", "主管审批", "应用发布", "功能验收":
		// 通过应用名称和StageName获取对应的钉钉UserId
		userIds, err = m.getUserIds()
		if err != nil {
			errno.Abort(v.ErrBind, err, c)
			return
		}
	case "运维审批":
		// 审批人@赵周行
		userIds = []*string{tea.String("16204562780577662"), tea.String("16460999109337962")}
	}

	for _, u := range userIds {
		fmt.Println("userId", tea.StringValue(u))
	}
	// userIds = []*string{tea.String("16460999109337962")}

	// 【应用发布】自动反馈
	if m.StageName == "应用发布" {
		go func() {
			if err := m.autoInputAction(); err != nil {
				// 自动反馈失败
				m.AutoActionResult = "自动反馈失败【" + err.Error() + "】"
				logger.Error(m.AutoActionResult)
			} else {
				// 自动反馈成功
				m.AutoActionResult = "应用发布成功（via自动反馈）"
			}

			// 发送钉钉通知
			if err := m.send(userIds); err != nil {
				errno.Abort(v.ErrBind, err, c)
				return
			}
		}()
	} else if len(userIds) > 0 {
		// 发送钉钉通知
		if err := m.send(userIds); err != nil {
			errno.Abort(v.ErrBind, err, c)
			return
		}
	}

	c.JSON(http.StatusOK, nil)
}

// 自动反馈应用发布结果
func (m DingtalkMessage) autoInputAction() (err error) {
	id, _ := strconv.Atoi(m.ID)
	var ic = jenkins.InputAction{
		ID:          id,
		CorpId:      m.CorpId,
		AppCode:     m.AppCode,
		AppName:     m.AppName,
		Branch:      m.Branch,
		BuildUrl:    m.BuildUrl,
		BuildNumber: m.BuildNumber,
		BuildUser:   m.BuildUser,
		StageName:   m.StageName,
		Token:       m.Token,
		// 操作信息：由平台自动处理，发布成功
		Executor: "devops(效能平台)",
		Result:   "succeed",
		Comments: "",
	}

	err = ic.DoAction()

	return
}

func (m DingtalkMessage) getUserIds() (userIds []*string, err error) {
	url := fmt.Sprintf("%s/v1/openapi/dingtalk/userids?app_code=%s&stage_name=%s&proposer=%s", cmdbServer, m.AppCode, m.StageName, m.BuildUser)
	reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
	reqData.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resData, err := client.Do(reqData)
	if err != nil {
		logger.Errorf("发送获取用户的钉钉UserId请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	var response struct {
		Data   []string `json:"data"`
		Detail string   `json:"detail"`
	}
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	if response.Detail == "" {
		for _, userid := range response.Data {
			fmt.Println("userid", userid)
			userIds = append(userIds, tea.String(userid))
		}
	} else {
		err = errors.New(response.Detail)
	}

	return
}

func (m DingtalkMessage) send(userIds []*string) (err error) {
	// 初始化钉钉
	client, err := api.CreateDingtalkRobotClient()
	if err != nil {
		err = errors.New("初始化钉钉client失败：" + err.Error())
		return
	}
	accessToken, err := api.GetDingtalkAccessToken()
	if err != nil {
		err = errors.New("获取钉钉access_token失败：" + err.Error())
		return
	}

	// 获取钉钉消息标题、按钮文案
	title := fmt.Sprintf("【%s】#%s %s申请发布%s", m.StageName, m.BuildNumber, m.BuildUser, m.AppName)
	buttonTitle := m.getTitle()
	// 发布内容每行一个功能，使用换行符分割
	// content := strings.Split(m.Content.(string), "\n")
	// 钉钉消息内容
	text := fmt.Sprintf(`
#### %s
---
- **应用名称**：<font color="#2D303B">%s</font>
- **AppCode**：<font color="#2D303B">%s</font>
- **发布环境**：<font color="#2D303B">%s</font>
- **发布分支**：<font color="#2D303B">%s</font>
- **发布内容**：<font color="#2D303B">%s</font>`,
		title, m.AppName, m.AppCode, m.Env, m.Branch, m.Content)
	if m.StageName == "应用发布" {
		text += fmt.Sprintf(`
- **发布反馈**：<font color="#2D303B">%s</font>`,
			m.AutoActionResult)
	}
	var btnUrl1 string
	var btnUrl2 string
	// 封装钉钉消息，传递给下一个环节
	data := map[string]interface{}{
		"id":         m.ID,
		"stage_name": m.StageName,
		"token":      m.Token,
	}
	// 将消息内容通过审批按钮回传给后端服务，消息内容使用base64编码，避免出现特殊字符或长度过长
	dataJson, _ := json.Marshal(data)
	url := fmt.Sprintf("%s?page=handle&corpId=%s&data=%s&action=", cicdURL, m.CorpId, base64.URLEncoding.EncodeToString(dataJson))
	// 应用发布环节btn2为发布日志，便于运维查看发布过程详情
	if m.StageName == "应用发布" {
		btnUrl2 = fmt.Sprintf("%s?page=log&corpId=%s&id=%s&build_number=%s&app_code=%s", cicdURL, m.CorpId, m.ID, m.BuildNumber, m.AppCode)
	} else {
		btnUrl2 = url + "view"
	}
	btnUrl1 = url + "execute"
	fmt.Println("URL", btnUrl1)

	msgParam := map[string]interface{}{
		"title":        title,
		"text":         text,
		"buttonTitle1": buttonTitle["button1"],
		"buttonUrl1":   btnUrl1,
		"buttonTitle2": buttonTitle["button2"],
		"buttonUrl2":   btnUrl2,
	}
	msgParamJson, err := json.Marshal(msgParam)
	if err != nil {
		err = errors.New("钉钉信息序列化失败：" + err.Error())
		return
	}

	headers := &dingtalkrobot_1_0.BatchSendOTOHeaders{
		XAcsDingtalkAccessToken: accessToken,
	}
	request := &dingtalkrobot_1_0.BatchSendOTORequest{
		RobotCode: tea.String(api.DingtalkRobotCode),
		UserIds:   userIds,
		MsgKey:    tea.String("officialActionCardMsg1"),
		MsgParam:  tea.String(string(msgParamJson)),
	}
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		_, err = client.BatchSendOTOWithOptions(request, headers, &util.RuntimeOptions{})
		if err != nil {
			err = errors.New("发送钉钉信息失败：" + err.Error())
			return
		}

		err = errors.New("发送钉钉信息失败：" + err.Error())
		return
	}()

	if tryErr != nil {
		var err = &tea.SDKError{}
		if _t, ok := tryErr.(*tea.SDKError); ok {
			err = _t
		} else {
			err.Message = tea.String(tryErr.Error())
		}
		if !tea.BoolValue(util.Empty(err.Code)) && !tea.BoolValue(util.Empty(err.Message)) {
			fmt.Println(err.Code, err.Message)
			// err 中含有 code 和 message 属性，可帮助开发定位问题
		}
	}

	return
}

// 获取按钮文案
func (m DingtalkMessage) getTitle() (title map[string]string) {
	title = make(map[string]string)
	switch m.StageName {
	case "UAT验证":
		title["button1"] = "验证反馈"
	case "主管审批":
		title["button1"] = "审批"
	case "运维审批":
		title["button1"] = "审批"
	case "应用发布":
		title["button1"] = "发布反馈"
	case "功能验收":
		title["button1"] = "验收反馈"
	}
	title["button2"] = "详情"

	return
}
