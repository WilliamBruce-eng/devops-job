package model

import (
	"encoding/json"
	"time"

	"github.com/go-playground/validator"
	"github.com/lib/pq"
)

// Jenkins构建任务表
type JenkinsBuild struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	BuildMode   string          `json:"build_mode" gorm:"type:varchar(20);not null;default:'manual'"`             // 构建方式：manual人工触发、webhook自动触发(push,merge_request)
	BuildNumber string          `json:"build_number" gorm:"type:varchar(100);not null;default:''"`                // 构建任务ID
	BuildUrl    string          `json:"build_url" gorm:"type:varchar(500);not null;default:''"`                   // 构建URL（含Jenkins地址)
	CorpId      string          `json:"corp_id" gorm:"type:varchar(100);not null;default:''"`                     // 钉钉corpId
	AppCode     string          `json:"app_code" gorm:"type:varchar(100);not null;default:''" binding:"required"` // 应用app_code
	AppName     string          `json:"app_name" gorm:"type:varchar(100);not null;default:''" binding:"required"` // 应用名称
	AppType     string          `json:"app_type" gorm:"type:varchar(10);not null;default:''" binding:"required"`  // 应用类型：前端、后端，用于判断是否需要获取编译参数
	GitUrl      string          `json:"git_url" gorm:"type:varchar(100);not null;default:''" binding:"required"`  // 应用gitlab url
	Branch      string          `json:"branch" gorm:"type:varchar(100);not null;default:''" binding:"required"`   // 发布分支
	Authors     pq.StringArray  `json:"authors" gorm:"type:varchar[];not null;default:array[]::varchar[]"`        // 提交人
	Messages    pq.StringArray  `json:"messages" gorm:"type:varchar[];not null;default:array[]::varchar[]"`       // Commit message
	Language    string          `json:"language" gorm:"type:varchar(20);not null;default:''" binding:"required"`  // 开发语言
	Customer    string          `json:"customer" gorm:"type:varchar(100);not null;default:''" binding:"required"` // 项目（公司客户）
	Env         string          `json:"env" gorm:"type:varchar(20);not null;default:''" binding:"required"`       // 发布环境
	Ctype       string          `json:"ctype" gorm:"type:varchar(10);not null;default:'content'"`                 // 发布内容类型: issue(Jira issue), content(人工填写)
	Issues      pq.StringArray  `json:"issues" gorm:"type:varchar[];not null;default:array[]::varchar[]"`         // 发布内容（Jira issue id列表）
	Content     string          `json:"content" gorm:"type:varchar(10000);not null;default:''"`                   // 发布内容（人工填写）
	SonarResult json.RawMessage `json:"sonar_result" gorm:"type:jsonb;not null;default:'{}'"`                     // sonar扫描结果：{ status: 'PASS', url: 'xxx' }
	Tested      string          `json:"tested" gorm:"type:varchar(10);not null;default:'false'"`                  // 是否已完成功能自测和集成测试
	Image       string          `json:"image" gorm:"type:varchar(500);not null;default:''"`                       // Docker镜像地址
	BuildUser   string          `json:"build_user" gorm:"type:varchar(50);not null;default:''"`                   // 申请人
	BuildUserid string          `json:"build_userid" gorm:"type:varchar(50);not null;default:''"`                 // 申请人钉钉userId
	Duration    int64           `json:"duration" gorm:"type:integer;not null;default:0"`                          // 执行时长（单位：秒）
	StartTime   time.Time       `json:"start_time" gorm:"type:timestamp;not null;default:now()"`                  // 开始时间
	EndTime     time.Time       `json:"end_time" gorm:"type:timestamp;not null;default:now()"`                    // 结束时间
	Status      string          `json:"status" gorm:"type:varchar(20);not null;default:''"`                       // 状态: NOT_EXECUTED(未执行),SUCCESS(执行成功),FAILED(执行失败)

	// 附加信息
	DeploymentPath string   `json:"deployment_path" gorm:"-"` // 部署路径
	Leader         string   `json:"leader" gorm:"-"`          // 应用对应的业务域负责人
	PM             []string `json:"pm" gorm:"-"`              // 应用产品经理PM
	PE             []string `json:"pe" gorm:"-"`              // 应用运维PE
	Profile        string   `json:"profile"`                  // 指定maven profile(可选)

	// 流水线步骤信息
	StageName string `json:"stage_name" gorm:"-"` // 流程步骤名称
	Token     string `json:"token" gorm:"-"`      // 随机验证码
	Result    string `json:"result" gorm:"-"`     // 审批、验证结果
	Comments  string `json:"comments" gorm:"-"`   // 审批、验证意见
}

type JenkinsStage struct {
	ID            int       `json:"id" gorm:"primary_key;not null"`
	BuildId       int       `json:"build_id" gorm:"type:integer;not null;default:0;unique_index:uni_job_jenkins_stages" binding:"required"`      // JenkinsBuild表ID
	StageId       string    `json:"stage_id" gorm:"type:varchar(10);not null;default:'';unique_index:uni_job_jenkins_stages" binding:"required"` // StageID
	Name          string    `json:"name" gorm:"type:varchar(100);not null;default:''" binding:"required"`                                        // Stage名称
	Executor      string    `json:"executor" gorm:"type:varchar(50);not null;default:''"`                                                        // 执行人
	Result        string    `json:"result" gorm:"type:varchar(50);not null;default:''"`                                                          // 操作结果
	Comments      string    `json:"comments" gorm:"type:varchar(1000);not null;default:''"`                                                      // 说明
	PauseDuration int64     `json:"pause_duration" gorm:"type:integer;not null;default:0"`                                                       // 等待时长（单位：秒）
	Duration      int64     `json:"duration" gorm:"type:integer;not null;default:0"`                                                             // 执行时长（单位：秒）
	StartTime     time.Time `json:"start_time" gorm:"type:timestamp;not null;default:now()"`                                                     // 开始时间
	ExecuteTime   time.Time `json:"execute_time" gorm:"type:timestamp;not null;default:now()"`                                                   // 执行时间
	Status        string    `json:"status" gorm:"type:varchar(20);not null;default:''"`                                                          // 状态: NOT_EXECUTED(未执行),SUCCESS(执行成功),FAILED(执行失败)
}

// Validate the fields.
func (m *JenkinsBuild) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *JenkinsStage) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
