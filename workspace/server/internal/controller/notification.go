package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

const defaultNotificationHeartbeat = 25 * time.Second

type notificationSessionState interface {
	Active(ctx context.Context, sessionID string) (model.LoginSession, error)
}

type notificationAccountState interface {
	ByID(ctx context.Context, userID string) (model.User, error)
}

type NotificationController struct {
	uc                usecase.NotificationUsecase
	sessions          notificationSessionState
	users             notificationAccountState
	heartbeatInterval time.Duration
}

func NewNotificationController(uc usecase.NotificationUsecase, sessions notificationSessionState, users notificationAccountState, heartbeat ...time.Duration) *NotificationController {
	interval := defaultNotificationHeartbeat
	if len(heartbeat) > 0 && heartbeat[0] > 0 {
		interval = heartbeat[0]
	}
	return &NotificationController{uc: uc, sessions: sessions, users: users, heartbeatInterval: interval}
}

// ListNotifications implements UC-05-0014.
//
//	@Summary	List the current account's notifications, newest first
//	@Tags		notifications
//	@Produce	json
//	@Param		page		query		int		false	"Page number (default 1)"
//	@Param		page_size	query		int		false	"Items per page (default 20, maximum 50)"
//	@Param		unread		query		bool	false	"Return only unread notifications"
//	@Success	200			{object}	response.OKBody{data=notificationListResponse}
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT; errors.page/page_size/unread: INVALID_INPUT"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/notifications [get]
func (nc *NotificationController) ListNotifications() gin.HandlerFunc {
	return Invoke(toNotificationListInput, nc.uc.ListNotifications, func(c *gin.Context, out *usecase.NotificationListOutput) {
		items := make([]notificationResponse, 0, len(out.Notifications))
		for _, notification := range out.Notifications {
			items = append(items, presentNotification(notification))
		}
		response.OK(c, notificationListResponse{Items: items, Page: out.Page, PageSize: out.PageSize, Total: out.Total})
	})
}

// UnreadNotificationCount implements UC-05-0014.
//
//	@Summary	Count the current account's unread notifications
//	@Tags		notifications
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=notificationCountResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/notifications/unread-count [get]
func (nc *NotificationController) UnreadNotificationCount() gin.HandlerFunc {
	return Invoke(toNotificationUserInput, nc.uc.UnreadNotificationCount, writeNotificationCount)
}

// OpenNotification implements UC-05-0014.
//
//	@Summary	Open a notification and automatically mark it read
//	@Tags		notifications
//	@Produce	json
//	@Param		notification_id	path		string	true	"Notification id (UUID)"
//	@Success	200				{object}	response.OKBody{data=openNotificationResponse}
//	@Failure	401				{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403				{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404				{object}	response.ErrorBody	"NOTIFICATION_NOT_FOUND"
//	@Failure	422				{object}	response.ErrorBody	"INVALID_INPUT; errors.notification_id: INVALID_FORMAT"
//	@Failure	500				{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/notifications/{notification_id}/open [post]
func (nc *NotificationController) OpenNotification() gin.HandlerFunc {
	return Invoke(toNotificationOpenInput, nc.uc.OpenNotification, func(c *gin.Context, out *usecase.NotificationOpenOutput) {
		response.OK(c, openNotificationResponse{notificationResponse: presentNotification(out.Notification), Available: out.Available})
	})
}

// ReadNotificationsByLink implements UC-05-0014.
//
//	@Summary	Automatically mark matching notifications read when their linked object is opened
//	@Tags		notifications
//	@Accept		json
//	@Produce	json
//	@Param		body	body		notificationLinkRequest	true	"Opened relative link"
//	@Success	200		{object}	response.OKBody{data=notificationCountResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.link: REQUIRED, INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/notifications/read-by-link [post]
func (nc *NotificationController) ReadNotificationsByLink() gin.HandlerFunc {
	return Invoke(toNotificationLinkInput, nc.uc.ReadNotificationsByLink, writeNotificationCount)
}

// StreamNotifications implements UC-05-0014.
//
//	@Summary	Stream new notifications to every open tab
//	@Tags		notifications
//	@Produce	text/event-stream
//	@Success	200	{string}	string				"event: notification; data: notificationResponse"
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/notifications/stream [get]
func (nc *NotificationController) StreamNotifications() gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, err := authPrincipal(c)
		if err != nil {
			response.Error(c, inputError(err))
			return
		}
		notifications, err := nc.uc.StreamNotifications(c.Request.Context(), &usecase.NotificationUserInput{UserID: principal.UserID})
		if err != nil {
			response.Error(c, err)
			return
		}
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")
		c.Writer.WriteHeader(http.StatusOK)
		c.Writer.Flush()
		heartbeat := time.NewTicker(nc.heartbeatInterval)
		defer heartbeat.Stop()
		for {
			select {
			case <-c.Request.Context().Done():
				return
			case <-heartbeat.C:
				if !nc.streamActive(c.Request.Context(), principal) {
					return
				}
				if _, err := fmt.Fprint(c.Writer, ": heartbeat\n\n"); err != nil {
					return
				}
				c.Writer.Flush()
			case notification, ok := <-notifications:
				if !ok {
					return
				}
				encoded, err := json.Marshal(presentNotification(notification))
				if err != nil {
					return
				}
				if _, err := fmt.Fprintf(c.Writer, "event: notification\ndata: %s\n\n", encoded); err != nil {
					return
				}
				c.Writer.Flush()
			}
		}
	}
}

func (nc *NotificationController) streamActive(ctx context.Context, principal model.Principal) bool {
	if nc.sessions == nil || nc.users == nil {
		return false
	}
	user, err := nc.users.ByID(ctx, principal.UserID)
	if err != nil || user.Locked {
		return false
	}
	session, err := nc.sessions.Active(ctx, principal.SessionID)
	return err == nil && session.UserID == principal.UserID
}

func notificationUserID(c *gin.Context) (string, error) {
	principal, ok := model.PrincipalFrom(c.Request.Context())
	if !ok {
		return "", model.ErrUnauthenticated
	}
	return principal.UserID, nil
}

func toNotificationUserInput(c *gin.Context) (*usecase.NotificationUserInput, error) {
	userID, err := notificationUserID(c)
	if err != nil {
		return nil, err
	}
	return &usecase.NotificationUserInput{UserID: userID}, nil
}

func toNotificationListInput(c *gin.Context) (*usecase.NotificationListInput, error) {
	userID, err := notificationUserID(c)
	if err != nil {
		return nil, err
	}
	page, err := notificationIntQuery(c, "page")
	if err != nil {
		return nil, err
	}
	pageSize, err := notificationIntQuery(c, "page_size")
	if err != nil {
		return nil, err
	}
	unread := false
	if raw := c.Query("unread"); raw != "" {
		unread, err = strconv.ParseBool(raw)
		if err != nil {
			return nil, model.InvalidFields{"unread": model.RuleFormat}
		}
	}
	return &usecase.NotificationListInput{UserID: userID, Page: page, PageSize: pageSize, UnreadOnly: unread}, nil
}

func notificationIntQuery(c *gin.Context, field string) (int, error) {
	if c.Query(field) == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(c.Query(field))
	if err != nil {
		return 0, model.InvalidFields{field: model.RuleFormat}
	}
	return value, nil
}

func toNotificationOpenInput(c *gin.Context) (*usecase.NotificationOpenInput, error) {
	userID, err := notificationUserID(c)
	if err != nil {
		return nil, err
	}
	return &usecase.NotificationOpenInput{UserID: userID, NotificationID: c.Param(common.ParamNotificationID)}, nil
}

type notificationLinkRequest struct {
	Link string `json:"link" binding:"required"`
}

func toNotificationLinkInput(c *gin.Context) (*usecase.NotificationLinkInput, error) {
	userID, err := notificationUserID(c)
	if err != nil {
		return nil, err
	}
	var request notificationLinkRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.NotificationLinkInput{UserID: userID, Link: request.Link}, nil
}

type notificationResponse struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Link      string     `json:"link"`
	Read      bool       `json:"read"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type notificationListResponse struct {
	Items    []notificationResponse `json:"items"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
	Total    int64                  `json:"total"`
}

type notificationCountResponse struct {
	Count int64 `json:"count"`
}

type openNotificationResponse struct {
	notificationResponse
	Available bool `json:"available"`
}

func presentNotification(n model.Notification) notificationResponse {
	return notificationResponse{ID: n.ID, Type: n.Type, Title: n.Title, Body: n.Body, Link: n.Link,
		Read: n.ReadAt != nil, ReadAt: n.ReadAt, CreatedAt: n.CreatedAt}
}

func writeNotificationCount(c *gin.Context, out *usecase.NotificationCountOutput) {
	response.OK(c, notificationCountResponse{Count: out.Count})
}
