package jobrunner

import (
	"bytes"
	"log"
	"runtime/debug"
	"sync/atomic"
	"time"

	"Micro/plugin/logger"
	"job/api/cicd/jobrunner/jira"
	"job/api/cicd/jobrunner/plan"

	"github.com/robfig/cron"
)

var (
	// Singleton instance of the underlying job scheduler.
	Cron *cron.Cron
	// 每天0点1秒更新里程碑和发布计划状态
	updatePlanStatusCron = "1 0 0 * * *"
	// 每30分钟同步一次Reviewer生成的Jira Issue信息
	syncJiraIssueCron = "0 0/30 * * * *"
)

type Job struct {
	inner   cron.Job
	status  uint32
	EntryId int
	Status  string `json:"status"`
	Latency string `json:"latency"`
}

func Start() {
	// 初始化cron任务（精确到秒）
	Cron = cron.New(cron.WithSeconds())

	// 更新里程碑和发布计划状态，超deadline将状态置为“已过期”
	if _, err := addPlanJob(updatePlanStatusCron); err != nil {
		logger.Error("添加更新里程碑和发布计划状态任务出错：" + err.Error())
	}

	// 同步Review生成的Jira Issue数据
	if _, err := addJiraIssueJob(syncJiraIssueCron); err != nil {
		logger.Error("添加同步Review生成的Jira Issue数据任务出错：" + err.Error())
	}

	// 启动定时任务
	Cron.Start()
}

// 添加更新里程碑和发布计划状态任务
func addPlanJob(spec string) (entryId cron.EntryID, err error) {
	job := &plan.Job{}
	entryId, err = Cron.AddJob(spec, New(job))
	if err == nil {
		job.EntryId = int(entryId)
	}

	return
}

// 添加更新ReviewJiraIssuce信息任务
func addJiraIssueJob(spec string) (entryId cron.EntryID, err error) {
	job := &jira.Job{}
	entryId, err = Cron.AddJob(spec, New(job))
	if err == nil {
		job.EntryId = int(entryId)
	}

	return
}

func New(job cron.Job) *Job {
	return &Job{
		inner: job,
	}
}

func (j *Job) Run() {
	start := time.Now()
	// If the job panics, just print a stack trace.
	// Don't let the whole process die.
	defer func() {
		if err := recover(); err != nil {
			var buf bytes.Buffer
			logger := log.New(&buf, "JobRunner Log: ", log.Lshortfile)
			logger.Panic(err, "\n", string(debug.Stack()))
		}
	}()

	atomic.StoreUint32(&j.status, 1)
	j.StatusUpdate()
	defer j.StatusUpdate()
	defer atomic.StoreUint32(&j.status, 0)

	j.inner.Run()

	end := time.Now()
	j.Latency = end.Sub(start).String()
}

func (j *Job) StatusUpdate() {
	if atomic.LoadUint32(&j.status) > 0 {
		j.Status = "RUNNING"
	}
	j.Status = "IDLE"
}

func JobInfo(job cron.Job) *Job {
	return job.(*Job)
}

// Stop ALL active jobs from running at the next scheduled time
func JobStop() {
	go Cron.Stop()
}

// Remove a specific job from running
// Get EntryID from the list job entries jobrunner.Entries()
// If job is in the middle of running, once the process is finished it will be removed
func RemoveJob(id int) {
	Cron.Remove(cron.EntryID(id))
}
