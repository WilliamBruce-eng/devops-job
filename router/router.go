package router

import (
	"net/http"

	"Micro/plugin/header"
	"Micro/plugin/jwt"
	"job/api"
	"job/api/cicd"
	"job/api/dingtalk"
	"job/api/gitlab"
	"job/api/jenkins"
	"job/api/jira"
	"job/api/project"
	"job/api/stats"
	"job/util/auth"

	"github.com/gin-gonic/gin"
)

// Load loads the middlewares, routes, handlers.
func Load(g *gin.Engine, orm gin.HandlerFunc, mw ...gin.HandlerFunc) *gin.Engine {
	// Middlewares.
	g.Use(gin.Recovery())
	g.Use(header.NoCache)
	g.Use(header.Options)
	g.Use(header.Secure)
	g.Use(header.RequestId)
	// Database.
	g.Use(orm)
	// Middlewares.
	g.Use(mw...)
	// Token & Auth.
	g.Use(jwt.Token)
	g.Use(auth.IAM)

	// 404 Handler.
	g.NoRoute(func(c *gin.Context) {
		c.String(http.StatusNotFound, "The incorrect API route.")
	})

	// The api handler.
	// 任务
	task := g.Group("/v1/tasks")
	{
		task.POST("", api.CreateTask)
		task.GET("", api.GetTasks)
		task.GET("/:id", api.GetTaskById)
		task.PUT("/:id", api.UpdateTask)
		task.PUT("/:id/execute", api.ExecuteTask)
	}

	// 工具集
	tool := g.Group("/v1/tools")
	{
		tool.POST("", api.CreateTool)
		tool.GET("", api.GetTools)
		tool.GET("/:id", api.GetToolById)
		tool.DELETE("/:id", api.DeleteTool)
		tool.PUT("/:id", api.UpdateTool)
		tool.PATCH("/verify/:id", api.VerifyTool)
	}

	// 策略管理
	policy := g.Group("/v1/policies")
	{
		policy.POST("", api.CreatePolicy)
		policy.GET("", api.GetPolicies)
		policy.GET("/:id", api.GetPolicyById)
		policy.DELETE("/:id", api.DeletePolicy)
		policy.PUT("/:id", api.UpdatePolicy)
		policy.PATCH("/sort", api.UpdatePolicySort)
	}

	// 发布构建
	cc := g.Group("/v1/cicd")
	{
		plan := cc.Group("/plans")
		{
			plan.POST("", cicd.CreateCicdPlan)
			plan.GET("", cicd.GetCicdPlans)
			plan.GET("/:id", cicd.GetCicdPlanById)
			plan.DELETE("/:id", cicd.DeleteCicdPlan)
			plan.PUT("/:id", cicd.UpdateCicdPlan)
		}
		pr := cc.Group("/points-rule")
		{
			pr.POST("", cicd.CreatePointsRule)
			pr.GET("", cicd.GetPointsRule)
			pr.PUT("", cicd.UpdatePointsRule)
		}
	}

	// 项目管理
	projs := g.Group("/v1/projects")
	{
		projs.POST("", project.CreateProject)
		projs.GET("", project.GetProjects)
		projs.GET("/:id", project.GetProjectById)
		projs.DELETE("/:id", project.DeleteProject)
		projs.PUT("/:id", project.UpdateProject)
		// 发布项目里程碑新版本
		projs.PATCH("/:id/release", project.ReleaseProject)
		// 更新项目里程碑任务进度
		projs.PATCH("/:id/progress", project.UpdateProjectProgress)
		// 更新项目里程碑任务节点
		projs.PATCH("/:id/milestone/matter", project.PatchProjectMilestoneMatter)
		// 获取项目所有里程碑列表
		projs.GET("/:id/milestones", project.GetProjectMilestonesById)
		// 获取项目所有可选里程碑任务
		projs.GET("/:id/matters", project.GetProjectMattersById)
		// 获取项目历史状态
		projs.GET("/:id/statuses", project.GetProjectStatusHistories)
		// 创建项目群
		projs.POST("/:id/scenegroup", project.CreateProjectScenegroup)
	}
	proj := g.Group("/v1/project")
	{
		item := proj.Group("/items")
		{
			item.POST("", project.CreateProject)
			item.GET("", project.GetProjects)
			item.GET("/:id", project.GetProjectById)
			item.DELETE("/:id", project.DeleteProject)
			item.PUT("/:id", project.UpdateProject)
			// 更新项目里程碑任务进度
			item.PATCH("/:id/progress", project.UpdateProjectProgress)
			// 获取项目历史状态
			item.GET("/:id/statuses", project.GetProjectStatusHistories)
		}
		tpl := proj.Group("/templates")
		{
			tpl.POST("", project.CreateProjectTemplate)
			tpl.GET("", project.GetProjectTemplates)
			tpl.GET("/:id", project.GetProjectTemplateById)
			tpl.DELETE("/:id", project.DeleteProjectTemplate)
			tpl.PUT("/:id", project.UpdateProjectTemplate)
		}
		msm := proj.Group("/milestone/matters")
		{
			msm.POST("", project.CreateProjectMilestoneMatter)
			msm.GET("", project.GetProjectMilestoneMatters)
			msm.GET("/:id", project.GetProjectMilestoneMatterById)
			msm.DELETE("/:id", project.DeleteProjectMilestoneMatter)
			msm.PUT("/:id", project.UpdateProjectMilestoneMatter)
		}
		role := proj.Group("/roles")
		{
			role.POST("", project.CreateProjectRole)
			role.GET("", project.GetProjectRoles)
			role.GET("/:id", project.GetProjectRoleById)
			role.DELETE("/:id", project.DeleteProjectRole)
			role.PUT("/:id", project.UpdateProjectRole)
		}
		doc := proj.Group("/documents")
		{
			doc.POST("", project.CreateProjectDocument)
			doc.GET("", project.GetProjectDocuments)
			doc.GET("/:id", project.GetProjectDocumentById)
			doc.DELETE("/:id", project.DeleteProjectDocument)
			doc.PUT("/:id", project.UpdateProjectDocument)
		}
		status := proj.Group("/statuses")
		{
			status.POST("", project.CreateProjectStatus)
			status.GET("", project.GetProjectStatuses)
			status.GET("/:id", project.GetProjectStatusById)
			status.DELETE("/:id", project.DeleteProjectStatus)
			status.PUT("/:id", project.UpdateProjectStatus)
		}
	}

	// Gitlab
	git := g.Group("/v1/gitlab")
	{
		git.GET("/users", gitlab.GetUsers)
		git.GET("/branches", gitlab.GetBranches)
		git.POST("/webhook", gitlab.HandleWebhook)
		git.GET("/merge/requests", gitlab.GetMergeRequests)
		git.POST("/merge/requests", gitlab.CreateMergeRequest)
		git.PUT("/merge/requests/:id", gitlab.AcceptMergeRequest)
	}

	// Jenkins
	jk := g.Group("/v1/jenkins")
	{
		jk.POST("/job/build", jenkins.CreateJobBuild) // 兼容，待删
		jk.POST("/job/builds", jenkins.CreateJobBuild)
		jk.PUT("/job/builds/:build_number", jenkins.StopJobBuild)
		jk.POST("/job/execute", jenkins.HandleInputAction)
		jk.POST("/job/callback", jenkins.JobCallback)
		jk.GET("/job/info", jenkins.GetJobInfo)
		jk.GET("/job/stages", jenkins.GetJobStages)
		jk.GET("/job/log", jenkins.GetJobLog)
		jk.GET("/job/histories", jenkins.GetJobHistories)
	}

	// Jira
	jr := g.Group("/v1/jira")
	{
		// JIRA面板
		jr.GET("/rapid/views", jira.GetRapidViews)
		jr.GET("/rapid/view/issues", jira.GetRapidViewIssues)
		issue := jr.Group("/issues")
		{
			issue.POST("", jira.CreateIssue)
		}
		proj := jr.Group("/projects")
		{
			proj.GET("", jira.GetProjects)
			proj.GET("/:projectKey/issues", jira.GetProjectIssues)
			proj.GET("/:projectKey/boards", jira.GetProjectBoards)
			proj.GET("/:projectKey/boards/:id", jira.GetProjectBoardAllData)
		}
	}

	// 统计
	stat := g.Group("/v1/stats")
	{
		// CICD相关统计
		sCicd := stat.Group("/cicd")
		{
			sCicd.GET("/:key", stats.StatCICD)
		}
		sRanking := stat.Group("/ranking")
		{
			sRanking.GET("/cicd", stats.StatCICDRanking)
		}
		// 项目相关统计
		sProj := stat.Group("/project")
		{
			sProj.GET("/milestone/matters", stats.StatMilestoneMattersByUser)
			sProj.GET("/weekly/user", stats.StatWeeklyUserTasks)
			sProj.GET("/weekly/project", stats.StatWeeklyProjectTasks)
		}
	}

	// 问题反馈
	issue := g.Group("/v1/issues")
	{
		issue.POST("", api.CreateIssue)
		issue.GET("", api.GetIssues)
		issue.GET("/:id", api.GetIssueById)
		issue.DELETE("/:id", api.DeleteIssue)
		issue.PUT("/:id", api.UpdateIssue)
		issue.PATCH("/:id", api.PatchIssue)
		// 获取transitions
		issue.GET("/:id/transitions", api.GetIssueTransitions)
	}

	// OpenApi
	oapi := g.Group("/v1/openapi")
	{
		// 钉钉
		ding := oapi.Group("/dingtalk")
		{
			// 发送钉钉消息
			ding.POST("/sendmessage", dingtalk.SendMessage)
			// 获取sso用户信息
			ding.GET("/userinfo", dingtalk.GetSsoUserInfo)
			// 机器人
			robot := ding.Group("/robot")
			{
				robot.POST("/interact", dingtalk.RobotInteract)
				robot.POST("/callback", dingtalk.RobotCallback)
			}
		}
		// Jenkins
		jk := oapi.Group("/jenkins")
		{
			jk.POST("/job/execute", jenkins.HandleInputAction)
			jk.POST("/job/build", jenkins.CreateJobBuild)
			jk.POST("/job/callback", jenkins.JobCallback)
			jk.GET("/job/info", jenkins.GetJobInfo)
			jk.GET("/job/stages", jenkins.GetJobStages)
			jk.GET("/job/log", jenkins.GetJobLog)
			jk.GET("/job/histories", jenkins.GetJobHistories)
		}
		// Gitlab
		git := oapi.Group("/gitlab")
		{
			git.GET("/users", gitlab.GetUsers)
			git.GET("/branches", gitlab.GetBranches)
			git.POST("/webhook", gitlab.HandleWebhook)
		}
		// 统计
		stat := oapi.Group("/stats")
		{
			stat.GET("/cicd/:key", stats.StatCICD)
		}
	}

	// WebSockets.
	g.GET("/v1/websocket", api.WebSocket)

	// Health check handler.
	g.GET("/health", healthCheck)

	return g
}

// healthCheck shows `OK` as the ping-pong result.
func healthCheck(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}
