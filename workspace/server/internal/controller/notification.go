package controller

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type NotificationController struct {
	uc                usecase.NotificationUsecase
	heartbeatInterval time.Duration
	stillAuthorized   func(context.Context) error
}

type NotificationControllerOptions struct {
	Usecase           usecase.NotificationUsecase
	HeartbeatInterval time.Duration
	StillAuthorized   func(context.Context) error
}

func NewNotificationController(options NotificationControllerOptions) *NotificationController {
	return &NotificationController{uc: options.Usecase, heartbeatInterval: options.HeartbeatInterval, stillAuthorized: options.StillAuthorized}
}

// ListNotifications implements UC-05-0014.
//
//	@Summary	List the current account's notifications, newest first
//	@Tags		notifications
//	@Produce	json
//	@Param		page		query		int		false	"Page number"
//	@Param		page_size	query		int		false	"Items per page (defaults from config)"
//	@Param		unread		query		bool	false	"Return only unread notifications"
//	@Success	200			{object}	response.OKBody{data=notificationListResponse}
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT; errors.page/page_size/unread: INVALID_INPUT"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/notifications [get]
func (nc *NotificationController) ListNotifications() gin.HandlerFunc {
	return Invoke(toNotificationListInput, nc.uc.ListNotifications, writeNotificationList)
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
//	@Security	BearerAuth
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
//	@Security	BearerAuth
//	@Router		/api/v1/notifications/{notification_id}/open [post]
func (nc *NotificationController) OpenNotification() gin.HandlerFunc {
	return Invoke(toNotificationOpenInput, nc.uc.OpenNotification, writeNotificationOpen)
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
//	@Security	BearerAuth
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
//	@Security	BearerAuth
//	@Router		/api/v1/notifications/stream [get]
func (nc *NotificationController) StreamNotifications() gin.HandlerFunc {
	return InvokeStream(toNotificationUserInput, nc.uc.StreamNotifications, presentNotificationEvent,
		StreamOptions{HeartbeatInterval: nc.heartbeatInterval, StillAuthorized: nc.stillAuthorized})
}

func toNotificationUserInput(c *gin.Context) (*usecase.NotificationUserInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.NotificationUserInput{UserID: principal.UserID}, nil
}

type notificationListRequest struct {
	Page     int  `form:"page" json:"page" binding:"omitempty,gte=0"`
	PageSize int  `form:"page_size" json:"page_size" binding:"omitempty,gte=0"`
	Unread   bool `form:"unread" json:"unread" binding:"omitempty"`
}

func toNotificationListInput(c *gin.Context) (*usecase.NotificationListInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request notificationListRequest
	if err := c.ShouldBindQuery(&request); err != nil {
		return nil, queryInputError(c, err)
	}
	return &usecase.NotificationListInput{UserID: principal.UserID, Page: request.Page,
		PageSize: request.PageSize, UnreadOnly: request.Unread}, nil
}

func toNotificationOpenInput(c *gin.Context) (*usecase.NotificationOpenInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.NotificationOpenInput{UserID: principal.UserID, NotificationID: c.Param(common.ParamNotificationID)}, nil
}

type notificationLinkRequest struct {
	Link string `json:"link" binding:"required"`
}

func toNotificationLinkInput(c *gin.Context) (*usecase.NotificationLinkInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request notificationLinkRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.NotificationLinkInput{UserID: principal.UserID, Link: request.Link}, nil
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

func writeNotificationList(c *gin.Context, out *usecase.NotificationListOutput) {
	items := make([]notificationResponse, 0, len(out.Notifications))
	for _, notification := range out.Notifications {
		items = append(items, presentNotification(notification))
	}
	response.OK(c, notificationListResponse{Items: items, Page: out.Page, PageSize: out.PageSize, Total: out.Total})
}

func writeNotificationOpen(c *gin.Context, out *usecase.NotificationOpenOutput) {
	response.OK(c, openNotificationResponse{notificationResponse: presentNotification(out.Notification), Available: out.Available})
}

func presentNotificationEvent(notification model.Notification) (string, any) {
	return "notification", presentNotification(notification)
}
