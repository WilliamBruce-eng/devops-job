package taskNotcie

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"Micro/plugin/logger"
	"job/api"
	"job/model"
	"job/orm"

	im "github.com/alibabacloud-go/dingtalk/im_1_0"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
)

type Job struct {
	EntryId int
}

type userMatterResult struct {
	Expired    int `json:"expired"`
	Today      int `json:"today"`
	Processing int `json:"processing"`
	Last7      int `json:"last7"`
	Complated  int `json:"complated"`
}

var result = make(map[string]map[string]int)

func (j *Job) Run() {
	logger.Info("推送项目任务提醒")

	// 获取未归档的项目列表
	var ml []model.Project
	if err := orm.DB.Where("archived = false").Find(&ml).Error; err != nil {
		logger.Error("获取项目列表失败：" + err.Error())
		return
	}

	// 统计各用户的任务数量，并通过钉钉机器人推送报告
	for _, m := range ml {
		// 获取里程碑数据
		var pm model.ProjectMilestone
		if err := orm.DB.Where(&model.ProjectMilestone{ProjectId: m.ID, Release: true}).First(&pm).Error; err == nil {
			m.Milestone = pm
		}

		var milestones []struct {
			Title    string                   `json:"title"`
			Matters  []*model.MilestoneMatter `json:"matters"`
			Dateline time.Time                `json:"dateline"`
		}
		var progress model.ProjectProgress
		json.Unmarshal(m.Milestone.Milestones, &milestones)
		json.Unmarshal(m.Progress, &progress)

		for index, milestone := range milestones {
			statMatter(index, milestone.Matters, progress)
		}
	}
	// fmt.Println("result", result)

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

	for k, v := range result {
		// if strings.Contains(k, "向靖") {
		users := strings.Split(k, ":")
		if len(users) != 3 {
			continue
		}
		user := users[1]
		headers := &im.SendInteractiveCardHeaders{
			XAcsDingtalkAccessToken: accessToken,
		}
		text := fmt.Sprintf("你的项目待办任务如下，请及时跟进 \n> 已逾期：**%d** \n> 今日待办：**%d** \n> 进行中：**%d** \n> 最近7天待办：**%d**", v["expired"], v["today"], v["processing"], v["last7"])
		request := &im.SendInteractiveCardRequest{
			CardTemplateId:     tea.String("d048607b-8bc6-44af-8e3d-149950552f2b"),
			UserIdType:         tea.Int32(1), // 用户ID类型：1：userId模式【默认】；2：unionId模式；对应receiverUserIdList、privateData字段关于用户id的值填写方式
			ReceiverUserIdList: []*string{tea.String(user)},
			OutTrackId:         tea.String(fmt.Sprintf("%s:%d", user, time.Now().UnixNano())),
			ConversationType:   tea.Int32(0), // 0-单聊, 1-群聊
			CardData: &im.SendInteractiveCardRequestCardData{
				CardParamMap: map[string]*string{
					"text":        tea.String(text),
					"buttonTitle": tea.String("查看详情"),
					"buttonUrl":   tea.String("dingtalk://dingtalkclient/page/link?url=http%3A%2F%2F123.60.139.91%3A888%2Fdingtalk%2Fproject%2Ftask%2Fmine%3FcorpId%3Dding17332a2310d46d3bffe93478753d9884&pc_slide=true"),
				},
			},
		}
		tryErr := func() (_e error) {
			defer func() {
				if r := tea.Recover(recover()); r != nil {
					_e = r
				}
			}()
			_, err = client.SendInteractiveCardWithOptions(request, headers, &util.RuntimeOptions{})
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
		// }
	}

	// 清空结果
	result = make(map[string]map[string]int)
}

func statMatter(index int, matters []*model.MilestoneMatter, progress model.ProjectProgress) {
	for _, matter := range matters {
		if _, ok := result[matter.User]; !ok {
			result[matter.User] = map[string]int{
				"complated":  0,
				"expired":    0,
				"today":      0,
				"processing": 0,
				"last7":      0,
			}
		}

		key := matter.Key
		if value, ok := progress[key]; ok {
			switch value.Status {
			case "complated":
				// 已完成
				result[matter.User]["complated"] += 1
			case "processing":
				// 进行中
				result[matter.User]["processing"] += 1
			default:
				// 任务未设置截止时间时year为1，跳过
				if matter.Dateline.Year() != 1 {
					days := math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
					if days > 0 {
						// 已逾期
						result[matter.User]["expired"] += 1
					} else if days == 0 {
						// 今日待办
						result[matter.User]["today"] += 1
					} else if days > -7 {
						// 最近7天待办
						result[matter.User]["last7"] += 1
					}
				}
			}
		} else {
			/* 以下逻辑待删除 */
			// 任务未设置截止时间时year为1，跳过
			if matter.Dateline.Year() != 1 {
				days := math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
				if days > 0 {
					// 已逾期
					result[matter.User]["expired"] += 1
				} else if days == 0 {
					// 今日待办
					result[matter.User]["today"] += 1
				} else if days > -7 {
					// 最近7天待办
					result[matter.User]["last7"] += 1
				}
			}
		}

		if len(matter.Children) > 0 {
			statMatter(index, matter.Children, progress)
		}
	}
}
