package jenkins

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"job/model"
	"job/orm"

	"github.com/bndr/gojenkins"
	"github.com/gin-gonic/gin"
)

var (
	// Jenkins任务名称
	jobName = "应用发布"
	// 最大重试次数（600 * 3 / 60 = 30min）
	retryMax = 600
)

type InputAction struct {
	// 基本信息
	ID          int    `json:"id"`                              // job_jenkins_builds.id
	CorpId      string `json:"corp_id" binding:"required"`      // 钉钉corpId
	AppCode     string `json:"app_code" binding:"required"`     // app_code
	AppName     string `json:"app_name" binding:"required"`     // 应用名称
	Branch      string `json:"branch" binding:"required"`       // 发布分支
	BuildUrl    string `json:"build_url" binding:"required"`    // 构建url地址
	BuildNumber string `json:"build_number" binding:"required"` // 构建序号
	BuildUser   string `json:"build_user" binding:"required"`   // 发布申请人：username(nickname)
	StageName   string `json:"stage_name" binding:"required"`   // stage名称
	Token       string `json:"token" binding:"required"`        // 随机校验码
	// 操作信息
	Executor string `json:"executor" binding:"required"` // 执行人：username(nickname)
	Result   string `json:"result" binding:"required"`   // 结果
	Comments string `json:"comments"`                    // 原因和说明
}

// Jenkins InputAction操作
func HandleInputAction(c *gin.Context) {
	var ic InputAction
	if err := c.Bind(&ic); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if err := ic.DoAction(); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func (ic InputAction) DoAction() (err error) {
	client, err := createJenkinsClient()
	if err != nil {
		return
	}
	ctx := context.Background()

	job, err := client.GetJob(ctx, jobName)
	if err != nil {
		err = errors.New("获取Jenkins job信息失败：" + err.Error())
		return
	}

	hasRun := false
	retryCount := 0
	if err = ic.getAndAction(ctx, job, hasRun, retryCount); err != nil {
		return
	}

	return
}

func (ic InputAction) getAndAction(ctx context.Context, job *gojenkins.Job, hasRun bool, retryCount int) error {
	pr, err := job.GetPipelineRun(ctx, ic.BuildNumber)
	if err != nil {
		err = errors.New("未获取到正在运行的pipeline：" + err.Error())
		return err
	}
	fmt.Println("inputAction", ic)

	for _, stage := range pr.Stages {
		// 当前stage信息入库
		if stage.Name == ic.StageName {
			startTime := time.Unix(0, stage.StartTime*int64(time.Millisecond))
			executeTime := time.Now()
			pauseDuration := int64(executeTime.Sub(startTime).Seconds())
			var js = model.JenkinsStage{
				BuildId:       ic.ID,
				StageId:       stage.ID,
				Name:          stage.Name,
				Executor:      ic.Executor,
				Result:        ic.Result,
				Comments:      ic.Comments,
				StartTime:     startTime,
				ExecuteTime:   executeTime,
				PauseDuration: pauseDuration,
			}
			if err := orm.DB.Where(&model.JenkinsStage{BuildId: ic.ID, StageId: stage.ID}).
				Assign(&model.JenkinsStage{Executor: ic.Executor, Result: ic.Result, Comments: ic.Comments,
					StartTime: js.StartTime, Duration: js.Duration, Status: js.Status, ExecuteTime: executeTime, PauseDuration: pauseDuration}).
				FirstOrCreate(&js).Error; err != nil {
				logger.Error(fmt.Sprintf("创建或更新Jenkins stage(%v)记录失败：%s", js, err.Error()))
			}
		} else {
			// 更新其他stage信息
			duration := int64(stage.Duration / 1000)
			if err := orm.DB.Model(&model.JenkinsStage{}).Where(&model.JenkinsStage{BuildId: ic.ID, StageId: stage.ID}).
				UpdateColumns(&model.JenkinsStage{Duration: duration, Status: stage.Status}).Error; err != nil {
				var js = model.JenkinsStage{
					BuildId:  ic.ID,
					StageId:  stage.ID,
					Duration: duration,
					Status:   stage.Status,
				}
				logger.Error(fmt.Sprintf("更新Jenkins stage(%v)记录失败：%s", js, err.Error()))
			}
		}
	}

	if pr.Status == "PAUSED_PENDING_INPUT" {
		pias, err := pr.GetPendingInputActions(ctx)
		if err != nil {
			err = errors.New("未获取到正在等待的inputAction：" + err.Error())
			return err
		}

		for _, pia := range pias {
			if pia.ID == ic.StageName {
				hasRun = true
				if err = ic.doInputAction(ctx, pr); err != nil {
					return err
				}
			}
		}
	}

	if hasRun == false && retryCount <= retryMax {
		time.Sleep(3 * time.Second)
		retryCount += 1
		if err := ic.getAndAction(ctx, job, hasRun, retryCount); err != nil {
			return err
		}
	}

	return nil
}

func (ic InputAction) doInputAction(ctx context.Context, pr *gojenkins.PipelineRun) (err error) {
	var params []map[string]string
	params = append(params, map[string]string{
		"name":  "token",
		"value": ic.Token,
	})

	switch ic.Result {
	case "succeed", "proceed":
		_, err = pr.SubmitInput(ctx, params)
		if err != nil {
			err = errors.New("执行inputSubmit出错：" + err.Error())
			return
		}
	case "failed", "abort", "rollback", "hotfix":
		_, err = pr.AbortInput(ctx)
		if err != nil {
			err = errors.New("执行inputSubmit出错：" + err.Error())
			return
		}

		// 给申请人发送任务终止通知
		var comments string
		switch ic.StageName {
		case "UAT验证":
			comments = "UAT环境验证失败"
		case "主管审批":
			comments = "申请被主管驳回"
		case "运维审批":
			comments = "申请被运维驳回"
		case "应用发布":
			if ic.Result == "rollback" {
				comments = "应用发布失败，已回滚"
			} else if ic.Result == "hotfix" {
				comments = "应用发布失败，未回滚等待hotfix"
			}
		case "功能验收":
			comments = "生产环境功能验收未通过"
		}
		comments += "\n\n" + strings.Replace(ic.Comments, "\n", "\n\n", -1)
		url := fmt.Sprintf("%s?page=log&corpId=%s&id=%d&build_number=%s&app_code=%s&build_user=%s", cicdURL, ic.CorpId, ic.ID, ic.BuildNumber, ic.AppCode, ic.BuildUser)
		title := fmt.Sprintf("#%s %s发布任务终止通知", ic.BuildNumber, ic.AppCode)
		if err := sendDingtalkMessage(title, ic.BuildUser, ic.AppCode, ic.AppName, ic.Branch, url, comments, ic.Executor); err != nil {
			logger.Error("给发布申请人发送任务终止通知失败：" + err.Error())
		}
	default:
		// 记录信息，不做处理
	}

	return
}
