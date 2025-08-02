package daily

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

// 统计结果数据
var (
	total     = 0
	complated = 0
	expired   = make(map[string]int)
	todays    = make([]string, 0)
)

// 星期映射
var weekMap = map[string]string{
	"Sunday":    "星期日",
	"Monday":    "星期一",
	"Tuesday":   "星期二",
	"Wednesday": "星期三",
	"Thursday":  "星期四",
	"Friday":    "星期五",
	"Saturday":  "星期六",
}

func (j *Job) Run() {
	logger.Info("推送项目日报")

	// 获取未归档的项目列表
	var ml []model.Project
	if err := orm.DB.Where("archived = false").Find(&ml).Error; err != nil {
		logger.Error("获取项目列表失败：" + err.Error())
		return
	}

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

	// 统计项目任务，并通过钉钉机器人推送报告
	for _, m := range ml {
		// 跳过还未创建钉钉项目群的项目
		if m.Scenegroup == "" {
			continue
		}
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

		// 今日截止任务处理
		todayStr := "> 暂无任务今天截止，请确认项目计划是否合理！"
		if len(todays) > 0 {
			todayStr = fmt.Sprintf("> 有 %d 个任务今天截止，请合理规划时间！\n", len(todays))
			todayStr += strings.Join(todays, "\n")
		}

		// 逾期任务处理
		expireds := make([]string, 0)
		for k1, v1 := range expired {
			expireds = append(expireds, fmt.Sprintf("> @%s 有 %d 个任务逾期", k1, v1))
		}
		expiredStr := "> 暂无逾期任务，请继续保持。"
		if len(expireds) > 0 {
			expiredStr = strings.Join(expireds, "\n")
		}

		title := fmt.Sprintf("%d月%d日 %s", time.Now().Month(), time.Now().Day(), weekMap[time.Now().Weekday().String()])
		text := fmt.Sprintf(`# 概况
> 任务完成进度：%d/%d

# 今日截止
%s

#逾期任务提醒
%s`, complated, total, todayStr, expiredStr)
		url := fmt.Sprintf("http://devops.eimos.com/project/kanban?openConversationId=%s", m.Scenegroup)
		// escapeUrl := url.QueryEscape(fmt.Sprintf("http://devops.eimos.com/project/kanban?openConversationId=%s&isDingtalkPopupWnd=true", m.Scenegroup))
		headers := &im.SendInteractiveCardHeaders{
			XAcsDingtalkAccessToken: accessToken,
		}
		request := &im.SendInteractiveCardRequest{
			CardTemplateId:     tea.String("3f1f4b49-b2e5-499d-9621-e36ae3698913"),
			RobotCode:          tea.String(api.DingtalkRobotCode),
			OpenConversationId: tea.String(m.Scenegroup),
			UserIdType:         tea.Int32(1), // 用户ID类型：1：userId模式【默认】；2：unionId模式；对应receiverUserIdList、privateData字段关于用户id的值填写方式
			OutTrackId:         tea.String(fmt.Sprintf("%s:%d", "", time.Now().UnixNano())),
			ConversationType:   tea.Int32(1), // 0-单聊, 1-群聊
			CardData: &im.SendInteractiveCardRequestCardData{
				CardParamMap: map[string]*string{
					"banner": tea.String("@lALPDf0i3JvcavHMyM0C0A"),
					"title":  tea.String(title),
					"text":   tea.String(text),
					"url":    tea.String(url),
				},
			},
			CardOptions: &im.SendInteractiveCardRequestCardOptions{
				SupportForward: tea.Bool(true),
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

		// 清理统计结果数据
		total = 0
		complated = 0
		expired = make(map[string]int)
		todays = make([]string, 0)
	}
}

func statMatter(index int, matters []*model.MilestoneMatter, progress model.ProjectProgress) {
	for _, matter := range matters {
		total += 1
		nickname := "未分配"
		if matter.User != "" {
			nickname = strings.Split(matter.User, ":")[2]
		}
		key := matter.Key
		if value, ok := progress[key]; ok && value.Status == "complated" {
			// 已完成
			complated += 1
		} else {
			// 任务未设置截止时间时year为1，跳过
			if matter.Dateline.Year() != 1 {
				days := math.Floor(time.Now().Sub(matter.Dateline).Hours() / 24)
				if days > 0 {
					// 已逾期
					if _, ok := expired[nickname]; ok {
						expired[nickname] += 1
					} else {
						expired[nickname] = 1
					}
				} else if days == 0 {
					// 今日待办
					todays = append(todays, fmt.Sprintf("> %s @%s", matter.Label, nickname))
				}
			}
		}

		if len(matter.Children) > 0 {
			statMatter(index, matter.Children, progress)
		}
	}
}
