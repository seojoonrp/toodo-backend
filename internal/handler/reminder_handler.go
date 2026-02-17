// internal/handler/reminder_handler.go

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type ReminderHandler struct {
	svc domain.ReminderService
}

func NewReminderHandler(svc domain.ReminderService) *ReminderHandler {
	return &ReminderHandler{svc: svc}
}

// Create 리마인더 생성 API
// @Summary 리마인더 생성
// @Description 제목과 날짜를 받아 새로운 리마인더를 생성합니다.
// @Tags Reminder
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body domain.CreateReminderRequest true "리마인더 생성 요청"
// @Success 201 {object} utils.APIResponse{data=domain.Reminder}
// @Router /reminders [post]
func (h *ReminderHandler) Create(c echo.Context) error {
	userID := c.Get("userID").(string)

	var req domain.CreateReminderRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	reminder, err := h.svc.Create(c.Request().Context(), userID, req)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusCreated, reminder)
}

// GetByID 단일 리마인더 조회 API
// @Summary 단일 리마인더 조회
// @Description 리마인더 ID를 기반으로 해당 리마인더의 상세 정보를 조회합니다.
// @Tags Reminder
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "리마인더 ID"
// @Success 200 {object} utils.APIResponse{data=domain.Reminder}
// @Router /reminders/{id} [get]
func (h *ReminderHandler) GetByID(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")

	reminder, err := h.svc.GetByID(c.Request().Context(), id, userID)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, reminder)
}

// ListByMonth 월별 리마인더 목록 조회 API
// @Summary 월별 리마인더 목록 조회
// @Description 지정된 기간 내에 해당하는 리마인더 목록을 조회합니다.
// @Tags Reminder
// @Produce json
// @Security ApiKeyAuth
// @Param start_date query string true "시작일 (YYYY-MM-DD)"
// @Param end_date query string true "종료일 (YYYY-MM-DD)"
// @Success 200 {object} utils.APIResponse{data=[]domain.Reminder}
// @Router /reminders [get]
func (h *ReminderHandler) ListByMonth(c echo.Context) error {
	userID := c.Get("userID").(string)
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")

	if startDate == "" || endDate == "" {
		return utils.BadRequest(nil, "MISSING_DATE_PARAMETERS")
	}

	reminders, err := h.svc.ListByMonth(c.Request().Context(), userID, startDate, endDate)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, reminders)
}

// Update 리마인더 수정 API
// @Summary 리마인더 수정
// @Description 리마인더 ID를 기반으로 제목과 날짜를 수정합니다.
// @Tags Reminder
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "리마인더 ID"
// @Param request body domain.UpdateReminderRequest true "리마인더 수정 요청"
// @Success 200 {object} utils.APIResponse{data=domain.Reminder}
// @Router /reminders/{id} [put]
func (h *ReminderHandler) Update(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")

	var req domain.UpdateReminderRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	reminder, err := h.svc.Update(c.Request().Context(), id, userID, req)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, reminder)
}

// Delete 리마인더 삭제 API
// @Summary 리마인더 삭제
// @Description 리마인더 ID를 기반으로 해당 리마인더를 삭제합니다.
// @Tags Reminder
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "리마인더 ID"
// @Success 204 "삭제 성공"
// @Router /reminders/{id} [delete]
func (h *ReminderHandler) Delete(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")

	err := h.svc.Delete(c.Request().Context(), id, userID)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
