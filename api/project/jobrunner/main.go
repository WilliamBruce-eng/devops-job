package jobrunner

import (
	"bytes"
	"log"
	"runtime/debug"
	"sync/atomic"
	"time"

	"Micro/plugin/logger"
	"job/api/project/jobrunner/daily"
	"job/api/project/jobrunner/status"
	taskNotcie "job/api/project/jobrunner/task-notice"

	"github.com/robfig/cron"
)

var (
	// Singleton instance of the underlying job scheduler.
	Cron *cron.Cron
	// 每天8点更新项目状态
	updateProjectStatusCron = "0 0/1 * * * *"
	// 任务提醒
	projectTaskNoticeCron = "0 0 9 * * 1-5"
	// 项目日报
	projectDailyReportCron = "0 0 9 * * 1-5"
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

	// 添加任务
	if _, err := addProjectStatusJob(updateProjectStatusCron); err != nil {
		logger.Error("添加统计里程碑任务逾期情况任务出错：" + err.Error())
	}
	if _, err := addTaskNoticeJob(projectTaskNoticeCron); err != nil {
		logger.Error("添加任务提醒任务出错：" + err.Error())
	}
	if _, err := addProjectDailyReportJob(projectDailyReportCron); err != nil {
		logger.Error("添加项目日报任务出错：" + err.Error())
	}

	// 启动定时任务
	Cron.Start()
}

// 添加统计里程碑任务逾期情况任务
func addProjectStatusJob(spec string) (entryId cron.EntryID, err error) {
	job := &status.Job{}
	entryId, err = Cron.AddJob(spec, New(job))
	if err == nil {
		job.EntryId = int(entryId)
	}

	return
}

// 任务提醒（for用户）
func addTaskNoticeJob(spec string) (entryId cron.EntryID, err error) {
	job := &taskNotcie.Job{}
	entryId, err = Cron.AddJob(spec, New(job))
	if err == nil {
		job.EntryId = int(entryId)
	}

	return
}

// 项目日报
func addProjectDailyReportJob(spec string) (entryId cron.EntryID, err error) {
	job := &daily.Job{}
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
