package app

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"wordrec/common/httpx"
	"wordrec/internal/admin"
	"wordrec/internal/auth"
	"wordrec/internal/notify"
	"wordrec/internal/study"
	"wordrec/internal/teacher"
	"wordrec/internal/words"

	"github.com/gin-gonic/gin"
)

// NewRouter builds the Gin engine and registers all API routes.
func NewRouter(db *sql.DB, cfg Config) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), corsMiddleware(cfg.AllowedOrigin))

	authSvc := auth.NewService(db, cfg.JWTSecret)
	authH := auth.NewHandler(authSvc)

	wordsSvc := words.NewService(db)
	wordsH := words.NewHandler(wordsSvc)

	studySvc := study.NewService(db)
	studyH := study.NewHandler(studySvc)

	teacherSvc := teacher.NewService(db)
	teacherH := teacher.NewHandler(teacherSvc)

	studySvc.SetOverviewHook(teacherSvc.EnsureDailyTasksForStudent)

	adminSvc := admin.NewService(db)
	adminH := admin.NewHandler(adminSvc)

	notifySvc := notify.NewService(db)
	notifyH := notify.NewHandler(notifySvc)
	teacherSvc.SetNotifyHook(notifySvc.DispatchForOwner)

	r.GET("/healthz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			httpx.Error(c, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		httpx.OK(c, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		// Public auth endpoints
		api.POST("/auth/login", authH.Login)
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/refresh", authH.Refresh)

		// Authenticated endpoints
		authed := api.Group("")
		authed.Use(authH.RequireAuth())
		{
			authed.GET("/auth/me", authH.Me)
			authed.POST("/auth/logout", authH.Logout)
			authed.POST("/auth/change-password", authH.ChangePassword)

			// Shared word bank browsing
			authed.GET("/words", wordsH.List)
			authed.GET("/words/pos", wordsH.ListPOS)
			authed.GET("/words/tags", wordsH.ListTags)

			// Student study endpoints
			studyGroup := authed.Group("/study")
			{
				studyGroup.GET("/overview", studyH.Overview)
				studyGroup.GET("/forgetting-curve", studyH.ForgettingCurve)
				studyGroup.GET("/session", studyH.Session)
				studyGroup.POST("/answer", studyH.RecordAnswer)
				studyGroup.POST("/submit", studyH.Submit)
				studyGroup.GET("/mistakes", studyH.Mistakes)
				studyGroup.DELETE("/mistakes/:wid", studyH.RemoveMistake)
			}

			// Teacher (mini-admin) endpoints
			teacherGroup := authed.Group("/teacher")
			teacherGroup.Use(auth.RequireRoles(auth.RoleMiniAdmin, auth.RoleAdmin))
			{
				teacherGroup.GET("/students", teacherH.Students)
				teacherGroup.GET("/students/:id", teacherH.StudentDetail)
				teacherGroup.POST("/words/import", wordsH.Import)
				teacherGroup.POST("/words", wordsH.CreateWord)
				teacherGroup.GET("/words/ids", wordsH.ListIDs)
				teacherGroup.POST("/words/batch-delete", wordsH.BatchDeleteWords)
				teacherGroup.POST("/words/batch-update", wordsH.BatchUpdateWords)
				teacherGroup.PATCH("/words/:id", wordsH.UpdateWord)
				teacherGroup.DELETE("/words/:id", wordsH.DeleteWord)
				teacherGroup.GET("/words/presets", wordsH.ListPresets)
				teacherGroup.POST("/words/pull", wordsH.PullWordBank)
				teacherGroup.POST("/words/auto-tag", wordsH.AutoTag)
				teacherGroup.POST("/words/calibrate-difficulty", wordsH.CalibrateDifficulty)
				teacherGroup.POST("/invites", teacherH.GenerateInvites)
				teacherGroup.GET("/invites", teacherH.ListInvites)
				teacherGroup.POST("/assignments", teacherH.CreateAssignment)
				teacherGroup.GET("/assignments", teacherH.ListAssignments)
				teacherGroup.GET("/assignments/:id/progress", teacherH.AssignmentProgress)
				teacherGroup.PATCH("/assignments/:id", teacherH.UpdateAssignment)
				teacherGroup.DELETE("/assignments/:id", teacherH.DeleteAssignment)
				teacherGroup.POST("/auto-tasks", teacherH.CreateAutoDailyTasks)
				teacherGroup.GET("/auto-tasks", teacherH.ListAutoDailyTasks)
				teacherGroup.PATCH("/auto-tasks/:id", teacherH.ToggleAutoDailyTask)
				teacherGroup.DELETE("/auto-tasks/:id", teacherH.DeleteAutoDailyTask)
				teacherGroup.GET("/webhooks", notifyH.List)
				teacherGroup.POST("/webhooks", notifyH.Create)
				teacherGroup.POST("/webhooks/telegram/chats", notifyH.DiscoverTelegramChats)
				teacherGroup.POST("/webhooks/telegram/init", notifyH.InitTelegramBot)
				teacherGroup.PATCH("/webhooks/:id", notifyH.Update)
				teacherGroup.DELETE("/webhooks/:id", notifyH.Delete)
				teacherGroup.POST("/webhooks/:id/test", notifyH.Test)
			}

			// Admin endpoints (strictly NO individual answer details)
			adminGroup := authed.Group("/admin")
			adminGroup.Use(auth.RequireRoles(auth.RoleAdmin))
			{
				adminGroup.GET("/summary", adminH.Summary)
				adminGroup.GET("/users", adminH.ListUsers)
				adminGroup.POST("/users", adminH.CreateUser)
				adminGroup.PATCH("/users/:id/role", adminH.UpdateRole)
				adminGroup.PATCH("/users/:id/status", adminH.UpdateStatus)
				adminGroup.POST("/users/:id/reset-records", adminH.ResetRecords)
				adminGroup.POST("/users/:id/reset-password", adminH.ResetPassword)
				adminGroup.DELETE("/users/:id", adminH.DeleteUser)
				adminGroup.GET("/login-logs", adminH.LoginLogs)
				adminGroup.GET("/webhooks", notifyH.List)
				adminGroup.POST("/webhooks", notifyH.Create)
				adminGroup.POST("/webhooks/telegram/chats", notifyH.DiscoverTelegramChats)
				adminGroup.POST("/webhooks/telegram/init", notifyH.InitTelegramBot)
				adminGroup.PATCH("/webhooks/:id", notifyH.Update)
				adminGroup.DELETE("/webhooks/:id", notifyH.Delete)
				adminGroup.POST("/webhooks/:id/test", notifyH.Test)
			}
		}
	}

	return r
}

// RunDailyTaskScheduler periodically generates due auto-daily assignments for all active rules.
func RunDailyTaskScheduler(db *sql.DB, interval time.Duration, stop <-chan struct{}) {
	teacherSvc := teacher.NewService(db)
	notifySvc := notify.NewService(db)
	teacherSvc.SetNotifyHook(notifySvc.DispatchForOwner)

	teacherSvc.EnsureAllActiveDailyTasks()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			teacherSvc.EnsureAllActiveDailyTasks()
		case <-stop:
			return
		}
	}
}

// RunTelegramCommandPoller listens for bot commands (/start, /id, /check, /tasks, /mistakes, /help) on active Telegram bots.
func RunTelegramCommandPoller(db *sql.DB, stop <-chan struct{}) {
	notifySvc := notify.NewService(db)
	notifySvc.RunBotPoller(stop)
}

func corsMiddleware(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := allowedOrigin
		if origin == "" {
			origin = "*"
		}
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Max-Age", "86400")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
