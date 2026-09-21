package admin

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"ichibango-backend/internal/models"
)

const (
	usersPerPage      = 30
	maxPointDelta     = 10_000_000
	maxReasonLength   = 200
	adjustmentsOnPage = 50
)

var errPointsWouldGoNegative = errors.New("points would go negative")

func (h *Handler) listUsers(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	page, _ := strconv.Atoi(c.Query("page"))
	if page < 1 {
		page = 1
	}

	query := h.DB.Model(&models.User{})
	if q != "" {
		like := "%" + q + "%"
		query = query.Where(
			"id ILIKE ? OR email ILIKE ? OR nickname ILIKE ? OR phone ILIKE ? OR real_name ILIKE ?",
			like, like, like, like, like,
		)
	}

	var users []models.User
	if err := query.Order("created_at DESC").
		Limit(usersPerPage + 1).
		Offset((page - 1) * usersPerPage).
		Find(&users).Error; err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入會員。"})
		return
	}
	hasNext := len(users) > usersPerPage
	if hasNext {
		users = users[:usersPerPage]
	}

	data := gin.H{
		"Title": "會員管理",
		"Users": users,
		"Query": q,
		"Page":  page,
	}
	if page > 1 {
		data["PrevURL"] = usersURL(q, page-1)
	}
	if hasNext {
		data["NextURL"] = usersURL(q, page+1)
	}
	h.render(c, http.StatusOK, "users", "layout", data)
}

func usersURL(q string, page int) string {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return "/admin/users"
	}
	return "/admin/users?" + v.Encode()
}

func (h *Handler) loadUser(c *gin.Context) (*models.User, bool) {
	var user models.User
	err := h.DB.First(&user, "id = ?", c.Param("id")).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		h.render(c, http.StatusNotFound, "message", "layout", gin.H{"Title": "找不到會員", "Body": "這個會員不存在。"})
		return nil, false
	}
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入會員。"})
		return nil, false
	}
	return &user, true
}

type userStats struct {
	DrawCount     int
	DrawSpent     int
	TopupAmount   int
	TopupPoints   int
	ShipmentCount int
}

type adjustmentRow struct {
	models.PointAdjustment
	AdminNickname string
	AdminEmail    string
}

type pointsForm struct {
	Delta, Reason string
}

func (h *Handler) userData(user *models.User) (gin.H, error) {
	var stats userStats
	if err := h.DB.Model(&models.DrawRecord{}).
		Select("COUNT(*) AS draw_count, COALESCE(SUM(cost), 0) AS draw_spent").
		Where("user_id = ?", user.ID).Scan(&stats).Error; err != nil {
		return nil, err
	}
	var topup struct{ TopupAmount, TopupPoints int }
	if err := h.DB.Model(&models.TopupOrder{}).
		Select("COALESCE(SUM(amount), 0) AS topup_amount, COALESCE(SUM(points), 0) AS topup_points").
		Where("user_id = ? AND status = ?", user.ID, "paid").Scan(&topup).Error; err != nil {
		return nil, err
	}
	stats.TopupAmount, stats.TopupPoints = topup.TopupAmount, topup.TopupPoints
	var shipments int64
	if err := h.DB.Model(&models.Shipment{}).Where("user_id = ?", user.ID).Count(&shipments).Error; err != nil {
		return nil, err
	}
	stats.ShipmentCount = int(shipments)

	var adjustments []adjustmentRow
	if err := h.DB.Table("point_adjustments").
		Select("point_adjustments.*, admins.nickname AS admin_nickname, admins.email AS admin_email").
		Joins("LEFT JOIN users AS admins ON admins.id = point_adjustments.admin_id").
		Where("point_adjustments.user_id = ?", user.ID).
		Order("point_adjustments.created_at DESC").
		Limit(adjustmentsOnPage).
		Scan(&adjustments).Error; err != nil {
		return nil, err
	}

	return gin.H{
		"Title":        "會員 " + user.Nickname,
		"U":            user,
		"Stats":        stats,
		"Adjustments":  adjustments,
		"Form":         pointsForm{},
		"ShipmentsURL": listURL("", user.Email, 1),
	}, nil
}

func (h *Handler) showUser(c *gin.Context) {
	user, ok := h.loadUser(c)
	if !ok {
		return
	}
	data, err := h.userData(user)
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入會員資料。"})
		return
	}
	if c.Query("saved") == "1" {
		data["Flash"] = "點數已調整"
	}
	h.render(c, http.StatusOK, "user", "layout", data)
}

func (h *Handler) adjustPoints(c *gin.Context) {
	user, ok := h.loadUser(c)
	if !ok {
		return
	}
	admin := c.MustGet("adminUser").(models.User)
	isHTMX := c.GetHeader("HX-Request") == "true"

	rawDelta := strings.TrimSpace(c.PostForm("delta"))
	reason := strings.TrimSpace(c.PostForm("reason"))
	delta, parseErr := strconv.Atoi(strings.TrimPrefix(rawDelta, "+"))

	var formErr string
	switch {
	case parseErr != nil || delta == 0:
		formErr = "請輸入不為 0 的整數，例如 500 或 -200"
	case delta > maxPointDelta || delta < -maxPointDelta:
		formErr = "單次調整不可超過 ±10,000,000 點"
	case reason == "":
		formErr = "請填寫調整原因"
	case utf8.RuneCountInString(reason) > maxReasonLength:
		formErr = "調整原因最多 200 字"
	}

	if formErr == "" {
		err := h.DB.Transaction(func(tx *gorm.DB) error {
			// Same conditional-update pattern as drawing, so concurrent spends can't push the balance negative.
			result := tx.Model(&models.User{}).
				Where("id = ? AND points + ? >= 0", user.ID, delta).
				Update("points", gorm.Expr("points + ?", delta))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return errPointsWouldGoNegative
			}

			var balance int
			if err := tx.Model(&models.User{}).Select("points").Where("id = ?", user.ID).Scan(&balance).Error; err != nil {
				return err
			}
			return tx.Create(&models.PointAdjustment{
				ID:           uuid.NewString(),
				UserID:       user.ID,
				AdminID:      admin.ID,
				Delta:        delta,
				BalanceAfter: balance,
				Reason:       reason,
				CreatedAt:    time.Now(),
			}).Error
		})
		switch {
		case errors.Is(err, errPointsWouldGoNegative):
			formErr = "扣點後餘額會小於 0，請確認金額"
		case err != nil:
			formErr = "調整失敗，請稍後再試"
		}
	}

	if formErr == "" && !isHTMX {
		c.Redirect(http.StatusSeeOther, "/admin/users/"+user.ID+"?saved=1")
		return
	}

	if formErr == "" {
		if user, ok = h.loadUser(c); !ok {
			return
		}
	}
	data, err := h.userData(user)
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入會員資料。"})
		return
	}
	if formErr != "" {
		data["Error"] = formErr
		data["Form"] = pointsForm{Delta: rawDelta, Reason: reason}
	} else {
		data["Flash"] = "點數已調整"
	}

	if isHTMX {
		h.render(c, http.StatusOK, "user", "points", data)
		return
	}
	h.render(c, http.StatusUnprocessableEntity, "user", "layout", data)
}
