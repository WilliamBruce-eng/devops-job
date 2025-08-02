package dingtalk

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"Micro/plugin/logger"
	"job/api"

	im "github.com/alibabacloud-go/dingtalk/im_1_0"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gin-gonic/gin"
)

// 交互消息内容（@机器人产生）
type robotInteractBody struct {
	Msgtype string `json:"msgtype"` // 消息类型：目前只支持text
	Text    struct {
		Content string `json:"content"` // 消息内容
	} `json:"text"` // 消息文本
	MsgId                     string      `json:"msgId"`                     // 加密的消息ID
	CreateAt                  int64       `json:"createAt"`                  // 消息的时间戳，单位ms
	ConversationType          string      `json:"conversationType"`          // 会话类型：1:单聊，2:群聊
	ConversationId            string      `json:"conversationId"`            // 会话Id
	ConversationTitle         string      `json:"conversationTitle"`         // 会话标题（群聊时才有）
	SenderId                  string      `json:"senderId"`                  // 加密的发送者ID
	SenderNick                string      `json:"senderNick"`                // 发送者姓名
	SenderCorpId              string      `json:"senderCorpId"`              // 发送者当前群的企业corpId
	SessionWebhook            string      `json:"sessionWebhook"`            // 当前会话的Webhook地址
	SessionWebhookExpiredTime int64       `json:"sessionWebhookExpiredTime"` // 当前会话的Webhook地址过期时间
	IsAdmin                   bool        `json:"isAdmin"`                   // 是否为管理员
	ChatbotCorpId             string      `json:"chatbotCorpId"`             // 加密的机器人所在的企业corpId
	IsInAtList                bool        `json:"isInAtList"`                // 是否在@列表中
	SenderStaffId             string      `json:"senderStaffId"`             // 企业内部群中@该机器人的成员userid
	ChatbotUserId             string      `json:"chatbotUserId"`             // 加密的机器人ID
	AtUsers                   interface{} `json:"atUsers"`                   // 被@人的信息
}

func RobotInteract(c *gin.Context) {
	var body robotInteractBody
	if err := c.Bind(&body); err != nil {
		logger.Error(err)
		return
	}
	fmt.Println("robotInteractBody:", body, time.Unix(body.CreateAt/1000, 0), time.Unix(body.SessionWebhookExpiredTime/1000, 0))
}

type robotCallbackBody struct {
	CorpId     string `json:"corpId"`
	OutTrackId string `json:"outTrackId"`
	UserId     string `json:"userId"`
	Content    string `json:"content"`
}

// 互动卡片回调处理
func RobotCallback(c *gin.Context) {
	var body robotCallbackBody
	if err := c.Bind(&body); err != nil {
		logger.Error(err)
		return
	}
	fmt.Println("robotCallbackBody:", body)
	var content struct {
		CardPrivateData struct {
			ActionIds []string          `json:"actionIds"`
			Params    map[string]string `json:"params"`
		} `json:"cardPrivateData"`
	}
	if err := json.Unmarshal([]byte(body.Content), &content); err != nil {
		logger.Error(err)
		return
	}
	fmt.Println("content:", content)

	// 初始化钉钉
	client, err := api.CreateDingtalkIMClient()
	if err != nil {
		err = errors.New("初始化钉钉client失败：" + err.Error())
		return
	}
	accessToken, err := api.GetDingtalkAccessToken()
	if err != nil {
		err = errors.New("获取钉钉access_token失败：" + err.Error())
		return
	}

	// 更新
	cardParamMap := make(map[string]*string)
	for k, v := range content.CardPrivateData.Params {
		cardParamMap[k] = tea.String(v)
	}
	request := &im.UpdateInteractiveCardRequest{
		OutTrackId: tea.String(body.OutTrackId),
		CardOptions: &im.UpdateInteractiveCardRequestCardOptions{
			UpdateCardDataByKey: tea.Bool(true),
		},
		CardData: &im.UpdateInteractiveCardRequestCardData{
			CardParamMap: cardParamMap,
		},
	}
	headers := &im.UpdateInteractiveCardHeaders{
		XAcsDingtalkAccessToken: accessToken,
	}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		_, err = client.UpdateInteractiveCardWithOptions(request, headers, &util.RuntimeOptions{})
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
