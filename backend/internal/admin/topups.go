package admin

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ichibango-backend/internal/models"
)

const topupsPerPage = 50

var topupStatusLabels = map[string]string{"pending": "待付款", "paid": "已付款", "abnormal": "異常"}
var topupMethodLabels = map[string]string{"card": "信用卡", "atm": "ATM 轉帳", "cvs": "超商代碼"}

type topupRow struct {
	models.TopupOrder
	UserEmail    string
	UserNickname string
}

func (h *Handler) listTopups(c *gin.Context) {
	status := c.Query("status")
	if _, ok := topupStatusLabels[status]; !ok {
		status = ""
	}
	method := c.Query("method")
	if _, ok := topupMethodLabels[method]; !ok {
		method = ""
	}
	q := strings.TrimSpace(c.Query("q"))
	page, _ := strconv.Atoi(c.Query("page"))
	if page < 1 {
		page = 1
	}

	base := h.DB.Table("topup_orders").Joins("JOIN users ON users.id = topup_orders.user_id")
	if method != "" {
		base = base.Where("topup_orders.payment_method = ?", method)
	}
	if q != "" {
		like := "%" + q + "%"
		base = base.Where(
			"topup_orders.merchant_trade_no ILIKE ? OR topup_orders.ecpay_trade_no ILIKE ? OR users.email ILIKE ? OR users.nickname ILIKE ?",
			like, like, like, like,
		)
	}

	var summary []struct {
		Status string
		Count  int
		Amount int
	}
	if err := base.Session(&gorm.Session{}).
		Select("topup_orders.status, COUNT(*) AS count, COALESCE(SUM(topup_orders.amount), 0) AS amount").
		Group("topup_orders.status").Scan(&summary).Error; err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入儲值訂單。"})
		return
	}
	counts := map[string]int{}
	total, paidAmount := 0, 0
	for _, s := range summary {
		counts[s.Status] = s.Count
		total += s.Count
		if s.Status == "paid" {
			paidAmount = s.Amount
		}
	}

	filtered := base.Session(&gorm.Session{})
	if status != "" {
		filtered = filtered.Where("topup_orders.status = ?", status)
	}
	var rows []topupRow
	if err := filtered.
		Select("topup_orders.*, users.email AS user_email, users.nickname AS user_nickname").
		Order("topup_orders.created_at DESC").
		Limit(topupsPerPage + 1).
		Offset((page - 1) * topupsPerPage).
		Scan(&rows).Error; err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入儲值訂單。"})
		return
	}
	hasNext := len(rows) > topupsPerPage
	if hasNext {
		rows = rows[:topupsPerPage]
	}

	type tab struct {
		Label  string
		URL    string
		Count  int
		Active bool
	}
	tabs := []tab{{Label: "全部", URL: topupsURL("", method, q, 1), Count: total, Active: status == ""}}
	for _, s := range []string{"pending", "paid", "abnormal"} {
		tabs = append(tabs, tab{Label: topupStatusLabels[s], URL: topupsURL(s, method, q, 1), Count: counts[s], Active: status == s})
	}
	type option struct{ Value, Label string }
	methods := []option{}
	for _, m := range []string{"card", "atm", "cvs"} {
		methods = append(methods, option{m, topupMethodLabels[m]})
	}

	data := gin.H{
		"Title":        "儲值訂單",
		"Rows":         rows,
		"Tabs":         tabs,
		"Status":       status,
		"Method":       method,
		"Methods":      methods,
		"Query":        q,
		"Page":         page,
		"PaidAmount":   paidAmount,
		"StatusLabels": topupStatusLabels,
		"MethodLabels": topupMethodLabels,
	}
	if page > 1 {
		data["PrevURL"] = topupsURL(status, method, q, page-1)
	}
	if hasNext {
		data["NextURL"] = topupsURL(status, method, q, page+1)
	}
	h.render(c, http.StatusOK, "topups", "layout", data)
}

func topupsURL(status, method, q string, page int) string {
	v := url.Values{}
	for k, val := range map[string]string{"status": status, "method": method, "q": q} {
		if val != "" {
			v.Set(k, val)
		}
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return "/admin/topups"
	}
	return "/admin/topups?" + v.Encode()
}
