package admin

import (
	"bytes"
	"embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ichibango-backend/internal/middleware"
	"ichibango-backend/internal/models"
)

//go:embed templates/*.html
var templateFS embed.FS

var taipei = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Taipei")
	if err != nil {
		return time.FixedZone("CST", 8*60*60)
	}
	return loc
}()

var statusLabels = map[string]string{
	models.ShipmentStatusPending:    "待處理",
	models.ShipmentStatusProcessing: "備貨中",
	models.ShipmentStatusShipped:    "已出貨",
	models.ShipmentStatusDelivered:  "已送達",
}

var shipmentStatuses = []string{
	models.ShipmentStatusPending,
	models.ShipmentStatusProcessing,
	models.ShipmentStatusShipped,
	models.ShipmentStatusDelivered,
}

var carrierOptions = []string{"黑貓宅急便", "新竹物流", "中華郵政", "7-11 交貨便", "全家店到店"}

type Handler struct {
	DB        *gorm.DB
	secret    []byte
	uploadDir string
	pages     map[string]*template.Template
}

func New(database *gorm.DB, jwtSecret []byte, uploadDir string) *Handler {
	funcs := template.FuncMap{
		"statusLabel": func(s string) string { return statusLabels[s] },
		"fmtTime":     func(t time.Time) string { return t.In(taipei).Format("2006/01/02 15:04") },
		"fmtTimePtr":  fmtTimePtr,
		"hasPrefix":   strings.HasPrefix,
	}

	pages := map[string]*template.Template{}
	for _, name := range []string{"shipments", "shipment", "users", "user", "topups", "products", "product", "prize", "message"} {
		pages[name] = template.Must(template.New("").Funcs(funcs).
			ParseFS(templateFS, "templates/layout.html", "templates/"+name+".html"))
	}

	return &Handler{DB: database, secret: jwtSecret, uploadDir: uploadDir, pages: pages}
}

func fmtTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.In(taipei).Format("2006/01/02 15:04")
}

func (h *Handler) Register(r *gin.Engine) {
	g := r.Group("/admin", h.requireAdmin)
	g.GET("", func(c *gin.Context) { c.Redirect(http.StatusFound, "/admin/shipments") })
	g.GET("/shipments", h.listShipments)
	g.GET("/shipments/:id", h.showShipment)
	g.POST("/shipments/:id", h.updateShipment)
	g.GET("/users", h.listUsers)
	g.GET("/users/:id", h.showUser)
	g.POST("/users/:id/points", h.adjustPoints)
	g.GET("/topups", h.listTopups)
	g.GET("/products", h.listProducts)
	g.GET("/products/new", h.newProduct)
	g.POST("/products", h.createProduct)
	g.GET("/products/:id", h.editProduct)
	g.POST("/products/:id", h.updateProduct)
	g.POST("/products/:id/delete", h.deleteProduct)
	g.POST("/products/:id/copy", h.copyProduct)
	g.POST("/products/:id/prizes", h.createPrize)
	g.GET("/products/:id/prizes/:prizeID", h.editPrize)
	g.POST("/products/:id/prizes/:prizeID", h.updatePrize)
	g.POST("/products/:id/prizes/:prizeID/delete", h.deletePrize)
}

// requireAdmin reuses the storefront login cookie; only users with is_admin may pass.
func (h *Handler) requireAdmin(c *gin.Context) {
	userID, err := middleware.UserIDFromCookie(c, h.secret)
	if err != nil {
		h.abortMessage(c, http.StatusUnauthorized, "請先登入", "請先在前台登入管理員帳號，再回到這個頁面。")
		return
	}

	var user models.User
	if err := h.DB.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			h.abortMessage(c, http.StatusUnauthorized, "請先登入", "登入狀態已失效，請重新登入。")
			return
		}
		h.abortMessage(c, http.StatusInternalServerError, "系統錯誤", "無法驗證帳號，請稍後再試。")
		return
	}
	if !user.IsAdmin {
		h.abortMessage(c, http.StatusForbidden, "沒有權限", "這個帳號不是管理員。")
		return
	}

	c.Set("adminUser", user)
	c.Next()
}

func (h *Handler) render(c *gin.Context, status int, page, tmpl string, data gin.H) {
	if user, ok := c.Get("adminUser"); ok {
		data["Admin"] = user
	}
	data["Path"] = c.Request.URL.Path

	// Render into a buffer first so a template error never sends a half-written page.
	var buf bytes.Buffer
	t, ok := h.pages[page]
	if !ok {
		log.Printf("admin: render %s/%s: unknown page", page, tmpl)
		c.String(http.StatusInternalServerError, "系統錯誤：頁面載入失敗，請稍後再試。")
		return
	}
	if err := t.ExecuteTemplate(&buf, tmpl, data); err != nil {
		log.Printf("admin: render %s/%s: %v", page, tmpl, err)
		c.String(http.StatusInternalServerError, "系統錯誤：頁面載入失敗，請稍後再試。")
		return
	}
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

func (h *Handler) abortMessage(c *gin.Context, status int, title, body string) {
	h.render(c, status, "message", "layout", gin.H{"Title": title, "Body": body})
	c.Abort()
}
