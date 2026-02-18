// internal/api/handler/reminder_handler.go

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/api/dto"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/domain"
)

type ReminderHandler struct {
	svc domain.ReminderService
}

func NewReminderHandler(svc domain.ReminderService) *ReminderHandler {
	return &ReminderHandler{svc: svc}
}

// Create 리마인더 생성 API
// @Summary 리마인더 생성
// @Tags Reminder
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body dto.CreateReminderRequest true "리마인더 생성 요청"
// @Success 201 {object} httputil.APIResponse{data=dto.ReminderResponse}
// @Router /reminders [post]
func (h *ReminderHandler) Create(c echo.Context) error {
	userID := c.Get("userID").(string)

	var req dto.CreateReminderRequest
	if err := c.Bind(&req); err != nil {
		return httputil.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	reminder, err := h.svc.Create(c.Request().Context(), userID, req.Title, req.Date)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusCreated, dto.NewReminderResponse(reminder))
}

// GetByID 단일 리마인더 조회 API
// @Summary 단일 리마인더 조회
// @Tags Reminder
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "리마인더 ID"
// @Success 200 {object} httputil.APIResponse{data=dto.ReminderResponse}
// @Router /reminders/{id} [get]
func (h *ReminderHandler) GetByID(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")

	reminder, err := h.svc.GetByID(c.Request().Context(), id, userID)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewReminderResponse(reminder))
}

// ListByMonth 월별 리마인더 목록 조회 API
// @Summary 월별 리마인더 목록 조회
// @Tags Reminder
// @Produce json
// @Security ApiKeyAuth
// @Param start_date query string true "시작일 (YYYY-MM-DD)"
// @Param end_date query string true "종료일 (YYYY-MM-DD)"
// @Success 200 {object} httputil.APIResponse{data=[]dto.ReminderResponse}
// @Router /reminders [get]
func (h *ReminderHandler) ListByMonth(c echo.Context) error {
	userID := c.Get("userID").(string)
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")

	if startDate == "" || endDate == "" {
		return httputil.BadRequest(nil, "MISSING_DATE_PARAMETERS")
	}

	reminders, err := h.svc.ListByMonth(c.Request().Context(), userID, startDate, endDate)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewReminderListResponse(reminders))
}

// Update 리마인더 수정 API
// @Summary 리마인더 수정
// @Tags Reminder
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "리마인더 ID"
// @Param request body dto.UpdateReminderRequest true "리마인더 수정 요청"
// @Success 200 {object} httputil.APIResponse{data=dto.ReminderResponse}
// @Router /reminders/{id} [put]
func (h *ReminderHandler) Update(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")

	var req dto.UpdateReminderRequest
	if err := c.Bind(&req); err != nil {
		return httputil.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	reminder, err := h.svc.Update(c.Request().Context(), id, userID, req.Title, req.Date)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewReminderResponse(reminder))
}

// Delete 리마인더 삭제 API
// @Summary 리마인더 삭제
// @Tags Reminder
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "리마인더 ID"
// @Success 204 "삭제 성공"
// @Router /reminders/{id} [delete]
func (h *ReminderHandler) Delete(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")

	if err := h.svc.Delete(c.Request().Context(), id, userID); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
