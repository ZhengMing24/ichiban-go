package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ichibango-backend/internal/models"
	"ichibango-backend/internal/response"
)

type ProductHandler struct {
	DB *gorm.DB
}

func NewProductHandler(db *gorm.DB) *ProductHandler {
	return &ProductHandler{DB: db}
}

type productResponse struct {
	models.Product
	Remaining int `json:"remaining_count"`
	Total     int `json:"total_count"`
}

// publishedProducts loads published products with their remaining/total draw counts.
// The last prize is a bonus and does not count towards the draw total.
func (h *ProductHandler) publishedProducts(id string) ([]productResponse, error) {
	query := h.DB.Table("products").
		Select("products.*, COALESCE(SUM(prizes.stock), 0) AS remaining, COALESCE(SUM(prizes.total_stock), 0) AS total").
		Joins("LEFT JOIN prizes ON prizes.product_id = products.id AND prizes.tier <> ?", "最後賞").
		Where("products.is_published = ?", true).
		Group("products.id").
		Order("products.sort_order ASC, products.created_at ASC")
	if id != "" {
		query = query.Where("products.id = ?", id)
	}

	var rows []productResponse
	err := query.Scan(&rows).Error
	return rows, err
}

// requirePublished responds 404 and returns false unless the product exists and is
// published, so unpublished products' details can't be read by calling the API directly.
func requirePublished(c *gin.Context, db *gorm.DB, id string) bool {
	var count int64
	if err := db.Model(&models.Product{}).Where("id = ? AND is_published = ?", id, true).Count(&count).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to load product")
		return false
	}
	if count == 0 {
		response.Error(c, http.StatusNotFound, "找不到這個商品")
		return false
	}
	return true
}

func (h *ProductHandler) List(c *gin.Context) {
	rows, err := h.publishedProducts("")
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to load products")
		return
	}
	if rows == nil {
		rows = []productResponse{}
	}
	response.OK(c, "查詢成功", rows)
}

func (h *ProductHandler) Get(c *gin.Context) {
	rows, err := h.publishedProducts(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to load product")
		return
	}
	if len(rows) == 0 {
		response.Error(c, http.StatusNotFound, "找不到這個商品")
		return
	}
	response.OK(c, "查詢成功", rows[0])
}

func (h *ProductHandler) ListTakenSlots(c *gin.Context) {
	productID := c.Param("id")
	if !requirePublished(c, h.DB, productID) {
		return
	}

	var slots []int
	err := h.DB.Model(&models.DrawRecord{}).
		Where("product_id = ? AND slot_number IS NOT NULL", productID).
		Pluck("slot_number", &slots).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to load taken slots")
		return
	}
	if slots == nil {
		slots = []int{}
	}

	response.OK(c, "查詢成功", gin.H{"taken": slots})
}
