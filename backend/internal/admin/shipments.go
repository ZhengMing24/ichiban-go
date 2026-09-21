package admin

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ichibango-backend/internal/handlers"
	"ichibango-backend/internal/models"
)

const shipmentsPerPage = 30

type shipmentRow struct {
	models.Shipment
	UserEmail    string
	UserNickname string
	ItemCount    int
}

func (h *Handler) listShipments(c *gin.Context) {
	status := c.Query("status")
	if !slices.Contains(shipmentStatuses, status) {
		status = ""
	}
	q := strings.TrimSpace(c.Query("q"))
	page, _ := strconv.Atoi(c.Query("page"))
	if page < 1 {
		page = 1
	}

	base := h.DB.Table("shipments").Joins("JOIN users ON users.id = shipments.user_id")
	if q != "" {
		like := "%" + q + "%"
		base = base.Where(
			"shipments.id ILIKE ? OR shipments.recipient_name ILIKE ? OR shipments.phone ILIKE ? OR shipments.tracking_number ILIKE ? OR users.email ILIKE ? OR users.nickname ILIKE ?",
			like, like, like, like, like, like,
		)
	}

	// Tab counts ignore the status filter but respect the search box.
	type statusCount struct {
		Status string
		Count  int
	}
	var counts []statusCount
	if err := base.Session(&gorm.Session{}).Select("shipments.status, COUNT(*) AS count").
		Group("shipments.status").Scan(&counts).Error; err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入寄送單。"})
		return
	}
	countByStatus := map[string]int{}
	total := 0
	for _, sc := range counts {
		countByStatus[sc.Status] = sc.Count
		total += sc.Count
	}

	filtered := base.Session(&gorm.Session{})
	if status != "" {
		filtered = filtered.Where("shipments.status = ?", status)
	}

	var rows []shipmentRow
	if err := filtered.
		Select(`shipments.*, users.email AS user_email, users.nickname AS user_nickname,
			(SELECT COUNT(*) FROM draw_records WHERE draw_records.shipment_id = shipments.id) +
			(SELECT COUNT(*) FROM shop_redemptions WHERE shop_redemptions.shipment_id = shipments.id) AS item_count`).
		Order("shipments.created_at DESC").
		Limit(shipmentsPerPage + 1).
		Offset((page - 1) * shipmentsPerPage).
		Scan(&rows).Error; err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入寄送單。"})
		return
	}
	hasNext := len(rows) > shipmentsPerPage
	if hasNext {
		rows = rows[:shipmentsPerPage]
	}

	type tab struct {
		Label  string
		URL    string
		Count  int
		Active bool
	}
	tabs := []tab{{Label: "全部", URL: listURL("", q, 1), Count: total, Active: status == ""}}
	for _, s := range shipmentStatuses {
		tabs = append(tabs, tab{Label: statusLabels[s], URL: listURL(s, q, 1), Count: countByStatus[s], Active: status == s})
	}

	data := gin.H{
		"Title":  "寄送單管理",
		"Rows":   rows,
		"Tabs":   tabs,
		"Status": status,
		"Query":  q,
		"Page":   page,
	}
	if page > 1 {
		data["PrevURL"] = listURL(status, q, page-1)
	}
	if hasNext {
		data["NextURL"] = listURL(status, q, page+1)
	}
	h.render(c, http.StatusOK, "shipments", "layout", data)
}

func listURL(status, q string, page int) string {
	v := url.Values{}
	if status != "" {
		v.Set("status", status)
	}
	if q != "" {
		v.Set("q", q)
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return "/admin/shipments"
	}
	return "/admin/shipments?" + v.Encode()
}

func (h *Handler) loadShipment(c *gin.Context) (*shipmentRow, bool) {
	var row shipmentRow
	err := h.DB.Table("shipments").
		Select("shipments.*, users.email AS user_email, users.nickname AS user_nickname").
		Joins("JOIN users ON users.id = shipments.user_id").
		Where("shipments.id = ?", c.Param("id")).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		h.render(c, http.StatusNotFound, "message", "layout", gin.H{"Title": "找不到寄送單", "Body": "這筆寄送單不存在。"})
		return nil, false
	}
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入寄送單。"})
		return nil, false
	}
	return &row, true
}

func (h *Handler) shipmentData(row *shipmentRow) (gin.H, error) {
	items, err := handlers.LoadShipmentItems(h.DB, row.ID)
	if err != nil {
		return nil, err
	}
	row.ItemCount = len(items)

	type statusOption struct {
		Value, Label string
	}
	options := make([]statusOption, len(shipmentStatuses))
	for i, s := range shipmentStatuses {
		options[i] = statusOption{Value: s, Label: statusLabels[s]}
	}

	return gin.H{
		"Title":          "寄送單 " + row.ID[:8],
		"S":              row,
		"Form":           shipmentForm{Status: row.Status, Carrier: row.Carrier, TrackingNumber: row.TrackingNumber},
		"Items":          items,
		"StatusOptions":  options,
		"CarrierOptions": carrierOptions,
	}, nil
}

type shipmentForm struct {
	Status, Carrier, TrackingNumber string
}

func (h *Handler) showShipment(c *gin.Context) {
	row, ok := h.loadShipment(c)
	if !ok {
		return
	}
	data, err := h.shipmentData(row)
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入寄送商品。"})
		return
	}
	if c.Query("saved") == "1" {
		data["Flash"] = "已儲存"
	}
	h.render(c, http.StatusOK, "shipment", "layout", data)
}

func (h *Handler) updateShipment(c *gin.Context) {
	row, ok := h.loadShipment(c)
	if !ok {
		return
	}
	isHTMX := c.GetHeader("HX-Request") == "true"

	status := c.PostForm("status")
	carrier := strings.TrimSpace(c.PostForm("carrier"))
	tracking := strings.TrimSpace(c.PostForm("tracking_number"))

	var formErr string
	switch {
	case !slices.Contains(shipmentStatuses, status):
		formErr = "狀態不正確"
	case (status == models.ShipmentStatusShipped || status == models.ShipmentStatusDelivered) && (carrier == "" || tracking == ""):
		formErr = "設為「已出貨」或「已送達」時，物流商和追蹤單號都必須填寫"
	}

	if formErr == "" {
		updates := map[string]any{
			"status":          status,
			"carrier":         carrier,
			"tracking_number": tracking,
		}
		now := time.Now()
		switch status {
		case models.ShipmentStatusPending, models.ShipmentStatusProcessing:
			updates["shipped_at"] = nil
			updates["delivered_at"] = nil
		case models.ShipmentStatusShipped:
			if row.ShippedAt == nil {
				updates["shipped_at"] = now
			}
			updates["delivered_at"] = nil
		case models.ShipmentStatusDelivered:
			if row.ShippedAt == nil {
				updates["shipped_at"] = now
			}
			if row.DeliveredAt == nil {
				updates["delivered_at"] = now
			}
		}
		if err := h.DB.Model(&models.Shipment{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
			formErr = "儲存失敗，請稍後再試"
		}
	}

	if formErr == "" && !isHTMX {
		c.Redirect(http.StatusSeeOther, "/admin/shipments/"+row.ID+"?saved=1")
		return
	}

	// Reload so the panel reflects what is actually stored.
	if formErr == "" {
		if row, ok = h.loadShipment(c); !ok {
			return
		}
	}
	data, err := h.shipmentData(row)
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入寄送商品。"})
		return
	}
	if formErr != "" {
		// Keep what the admin typed so they can fix it.
		data["Error"] = formErr
		data["Form"] = shipmentForm{Status: status, Carrier: carrier, TrackingNumber: tracking}
	} else {
		data["Flash"] = "已儲存"
	}

	if isHTMX {
		// htmx only swaps 2xx responses, so validation errors are still 200 here.
		h.render(c, http.StatusOK, "shipment", "panel", data)
		return
	}
	h.render(c, http.StatusUnprocessableEntity, "shipment", "layout", data)
}
