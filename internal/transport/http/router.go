package httptransport

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry016/internal/application"
	appmw "github.com/wyw14/cry016/internal/middleware"
	"go.uber.org/zap"
)

func Router(h *Handler, tokens application.TokenManager, logger *zap.Logger, timeout time.Duration, origins []string) *gin.Engine {
	r := gin.New()
	r.Use(appmw.RequestID(), appmw.Recover(logger), appmw.Logger(logger), appmw.SecurityHeaders(), appmw.CORS(origins), appmw.Timeout(timeout))
	r.GET("/healthz", h.Health)
	r.GET("/readyz", h.Readiness)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", h.Register)
		v1.POST("/auth/login", h.Login)
		v1.POST("/auth/refresh", h.Refresh)
		v1.POST("/auth/logout", h.Logout)
	}
	secured := v1.Group("")
	secured.Use(appmw.Auth(tokens))
	{
		secured.POST("/pipelines", h.CreatePipeline)
		secured.POST("/pipelines/:pipelineID/exportJobs", h.StartExport)
		secured.POST("/exportJobs/:exportJobID/accept", h.AcceptExportJob)
		secured.POST("/pipelines/:pipelineID/transfer", h.RotateOutput)
		secured.POST("/pipelines/:pipelineID/logRecords", h.CreateLogRecord)
		secured.GET("/pipelines/:pipelineID/logRecords", h.SearchLogRecords)
		secured.GET("/pipelines/:pipelineID/activity", h.Activity)
		secured.GET("/pipelines/:pipelineID/stats", h.PipelineStats)
		secured.PATCH("/logRecords/:logRecordID/status", h.TransitionLogRecord)
		secured.POST("/logRecords/:logRecordID/comments", h.Comment)
		secured.GET("/admin/stats", h.AdminStats)
	}
	return r
}
