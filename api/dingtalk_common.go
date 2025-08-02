package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"

	"Micro/plugin/logger"

	openapi "github.com/alibabacloud-go/darabonba-openapi/client"
	im "github.com/alibabacloud-go/dingtalk/im_1_0"
	"github.com/alibabacloud-go/dingtalk/oauth2_1_0"
	robot "github.com/alibabacloud-go/dingtalk/robot_1_0"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/sirupsen/logrus"
)

var (
	// CMDB
	cmsServe = "http://127.0.0.1:8886"
	// 钉钉oapi
	DingtalkOAPIServe = "https://oapi.dingtalk.com/"
	// 效能助手机器人
	// appKey    = "dingapcfczrvhjx075ic"
	// appSecret = "w1Wqiysq0E1GvqaDsZJYIKKoaC3v4RA9DmpWEsnsGf-xTNUwDG6f0MRM6c2mmcfk"
	// 效能助手微应用
	appKey    = "dingo0jk8xuatvbln0cf"
	appSecret = "2VThHDCDtWO2pEyugbmsURdkoJri-zXZpMgIroSSaqsJ-IWczUyYlktiVBIW5szg"
	// 测试用钉钉机器人
	// appKey    = "dingxvp2locvtlggdzeb"
	// appSecret = "BRxE5i3RNIU6lENVwSSCHgj3hW_DfqivPiTKcr-PVBqatFZUQV1emY6tb8iugG2i"
	// 钉钉机器人 dingapcfczrvhjx075ic
	// 微应用机器人 dingo0jk8xuatvbln0cf
	DingtalkRobotCode = "dingo0jk8xuatvbln0cf"
)

// 初始化钉钉robot client
func CreateDingtalkRobotClient() (client *robot.Client, err error) {
	config := &openapi.Config{
		Protocol: tea.String("https"),
		RegionId: tea.String("central"),
	}
	client = &robot.Client{}
	client, err = robot.NewClient(config)

	return
}

// 初始化钉钉im client
func CreateDingtalkIMClient() (client *im.Client, err error) {
	config := &openapi.Config{
		Protocol: tea.String("https"),
		RegionId: tea.String("central"),
	}
	client = &im.Client{}
	client, err = im.NewClient(config)

	return
}

// 获取用户的钉钉userId
func GetUserDingtalkUserId(user string) (userId string, err error) {
	url := fmt.Sprintf("%s/v1/openapi/dingtalk/userid?user=%s", cmsServe, user)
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
		Data   map[string]string `json:"data"`
		Detail string            `json:"detail"`
	}
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	if response.Detail == "" {
		for _, v := range response.Data {
			userId = v
		}
	} else {
		err = errors.New(response.Detail)
	}

	return
}

// 获取钉钉access_token
func GetDingtalkAccessToken() (token *string, err error) {
	config := &openapi.Config{
		Protocol: tea.String("https"),
		RegionId: tea.String("central"),
	}
	client, err := oauth2_1_0.NewClient(config)
	if err != nil {
		return
	}

	response, err := client.GetAccessToken(&oauth2_1_0.GetAccessTokenRequest{
		AppKey:    tea.String(appKey),
		AppSecret: tea.String(appSecret),
	})
	if err != nil {
		return
	}

	token = response.Body.AccessToken

	return
}

type DingtalkRobotOfficialActionCardMsg1 struct {
	Title        string `json:"title"`
	Text         string `json:"text"`
	ButtonTitle1 string `json:"buttonTitle1"`
	ButtonUrl1   string `json:"buttonUrl1"`
	ButtonTitle2 string `json:"buttonTitle2"`
	ButtonUrl2   string `json:"buttonUrl2"`
}

// 发送OfficialActionCardMsg1类型消息
func (d *DingtalkRobotOfficialActionCardMsg1) SendOfficialActionCardMsg1(userIds []*string) (err error) {
	// 初始化钉钉
	client, err := CreateDingtalkRobotClient()
	if err != nil {
		err = errors.New("初始化钉钉client失败：" + err.Error())
		return
	}
	accessToken, err := GetDingtalkAccessToken()
	if err != nil {
		err = errors.New("获取钉钉access_token失败：" + err.Error())
		return
	}

	msgParamJson, err := json.Marshal(d)
	if err != nil {
		err = errors.New("钉钉信息序列化失败：" + err.Error())
		return
	}

	headers := &robot.BatchSendOTOHeaders{
		XAcsDingtalkAccessToken: accessToken,
	}
	request := &robot.BatchSendOTORequest{
		RobotCode: tea.String(DingtalkRobotCode),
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

type DingtalkRobotSampleActionCard struct {
	Title       string `json:"title"`
	Text        string `json:"text"`
	SingleTitle string `json:"singleTitle"`
	SingleURL   string `json:"singleURL"`
}

// 发送ActionCard类型消息
func (d *DingtalkRobotSampleActionCard) SendSampleActionCard(userIds []*string) (err error) {
	// 初始化钉钉
	client, err := CreateDingtalkRobotClient()
	if err != nil {
		err = errors.New("初始化钉钉client失败：" + err.Error())
		return
	}
	accessToken, err := GetDingtalkAccessToken()
	if err != nil {
		err = errors.New("获取钉钉access_token失败：" + err.Error())
		return
	}

	msgParamJson, err := json.Marshal(d)
	if err != nil {
		err = errors.New("钉钉信息序列化失败：" + err.Error())
		return
	}

	headers := &robot.BatchSendOTOHeaders{
		XAcsDingtalkAccessToken: accessToken,
	}
	request := &robot.BatchSendOTORequest{
		RobotCode: tea.String(DingtalkRobotCode),
		UserIds:   userIds,
		MsgKey:    tea.String("sampleActionCard"),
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
