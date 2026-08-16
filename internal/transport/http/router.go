package httptransport

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry014/internal/application"
	appmw "github.com/wyw14/cry014/internal/middleware"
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
		secured.POST("/archives", h.CreateArchive)
		secured.POST("/archives/:archiveID/invitations", h.Invite)
		secured.POST("/invitations/:invitationID/accept", h.AcceptInvitation)
		secured.POST("/archives/:archiveID/transfer", h.TransferOwnership)
		secured.POST("/archives/:archiveID/illnessCases", h.CreateIllnessCase)
		secured.GET("/archives/:archiveID/illnessCases", h.SearchIllnessCases)
		secured.GET("/archives/:archiveID/activity", h.Activity)
		secured.GET("/archives/:archiveID/stats", h.ArchiveStats)
		secured.PATCH("/illnessCases/:illnessCaseID/status", h.TransitionIllnessCase)
		secured.POST("/illnessCases/:illnessCaseID/comments", h.Comment)
		secured.GET("/admin/stats", h.AdminStats)
	}
	return r
}
