package jenkins

import (
	"errors"
	"fmt"

	"job/api"

	"github.com/alibabacloud-go/tea/tea"
)

// 发送钉钉通知
func sendDingtalkMessage(title, buildUser, appCode, appName, branch, singleUrl, comments, executor string) (err error) {
	// 获取通知人钉钉UserId
	userId, err := api.GetUserDingtalkUserId(buildUser)
	if err != nil {
		err = errors.New(fmt.Sprintf("获取发布申请人(%s)对应的钉钉userId失败：%s", buildUser, err.Error()))
		return
	}

	// 钉钉消息内容
	var text string
	if title == "应用发布任务进展" {
		text = fmt.Sprintf(`
#### %s
---
- **应用名称:**  %s <br>
- **AppCode:**  %s <br>
- **项目:**  %s <br>
- **发布环境:**  %s <br>
- **发布分支:**  %s`, title, appName, appCode, branch, comments, executor)
	} else {
		text = fmt.Sprintf(`
#### <font color="#FF4D4F">%s</font>
---
- **应用名称:**  %s <br>
- **AppCode:**  %s <br>
- **发布分支:**  %s <br>
- **终止原因:**  %s <br>
- **联系人:**  %s`, title, appName, appCode, branch, comments, executor)
	}
	var ding = &api.DingtalkRobotSampleActionCard{
		Title:       title,
		Text:        text,
		SingleTitle: "查看详情",
		SingleURL:   singleUrl,
	}
	userIds := []*string{tea.String(userId)}
	err = ding.SendSampleActionCard(userIds)

	return
}
