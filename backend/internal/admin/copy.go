package admin

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"ichibango-backend/internal/models"
)

var roundSuffix = regexp.MustCompile(`^(.*)-r(\d+)$`)

func (h *Handler) nextRoundID(id string) string {
	base, n := id, 2
	if m := roundSuffix.FindStringSubmatch(id); m != nil {
		if k, err := strconv.Atoi(m[2]); err == nil {
			base, n = m[1], k+1
		}
	}
	for ; n < 1000; n++ {
		candidate := fmt.Sprintf("%s-r%d", base, n)
		if len(candidate) > 63 {
			return ""
		}
		var count int64
		if err := h.DB.Model(&models.Product{}).Where("id = ?", candidate).Count(&count).Error; err != nil || count == 0 {
			return candidate
		}
	}
	return ""
}

func (h *Handler) copyUpload(url, dir, base string) (string, error) {
	clean, _, _ := strings.Cut(url, "?")
	rel, ok := strings.CutPrefix(clean, "/uploads/")
	if !ok {
		return url, nil
	}
	parts := strings.Split(rel, "/")
	if len(parts) > 2 {
		return url, nil
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." || p != filepath.Base(p) {
			return url, nil
		}
	}
	data, err := os.ReadFile(filepath.Join(h.uploadDir, filepath.Join(parts...)))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(h.uploadDir, dir), 0o755); err != nil {
		return "", err
	}
	name := base + "-" + uuid.NewString()[:8] + filepath.Ext(parts[len(parts)-1])
	if err := os.WriteFile(filepath.Join(h.uploadDir, dir, name), data, 0o644); err != nil {
		return "", err
	}
	return "/uploads/" + dir + "/" + name, nil
}

func (h *Handler) copyProduct(c *gin.Context) {
	product, ok := h.loadProduct(c)
	if !ok {
		return
	}
	newID := strings.TrimSpace(c.PostForm("new_id"))
	publish := c.PostForm("publish") == "1"

	fail := func(msg string) {
		data, err := h.productPageData(product, formFromProduct(product))
		if err != nil {
			h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入獎項。"})
			return
		}
		data["CopyError"] = msg
		data["CopyID"] = newID
		h.render(c, http.StatusUnprocessableEntity, "product", "layout", data)
	}

	if !productIDPattern.MatchString(newID) {
		fail("商品代碼只能用小寫英文、數字和連字號（-），2–63 字")
		return
	}

	var prizes []models.Prize
	if err := h.DB.Where("product_id = ?", product.ID).Order("sort_order ASC, created_at ASC").Find(&prizes).Error; err != nil {
		fail("無法載入獎項，請稍後再試")
		return
	}
	if len(prizes) == 0 {
		fail("這個商品還沒有獎項，不需要複製")
		return
	}

	var copied []string
	cleanup := func() {
		for _, u := range copied {
			h.removeUpload(u)
		}
		h.removeUploadDir(newID)
	}
	copyImage := func(url, base string) (string, error) {
		u, err := h.copyUpload(url, newID, base)
		if err == nil && u != url && u != "" {
			copied = append(copied, u)
		}
		return u, err
	}

	np := *product
	np.ID = newID
	np.IsPublished = publish
	np.CreatedAt, np.UpdatedAt = time.Time{}, time.Time{}
	var err error
	if np.ImageURL, err = copyImage(product.ImageURL, newID+"-cover"); err != nil {
		log.Printf("admin: copy product image %q: %v", product.ImageURL, err)
		cleanup()
		fail("複製圖片失敗，請稍後再試")
		return
	}
	newPrizes := make([]models.Prize, len(prizes))
	for i, p := range prizes {
		img, err := copyImage(p.ImageURL, newID+"-"+tierFileSlug(p.Tier))
		if err != nil {
			log.Printf("admin: copy prize image %q: %v", p.ImageURL, err)
			cleanup()
			fail("複製圖片失敗，請稍後再試")
			return
		}
		newPrizes[i] = models.Prize{
			ID:         uuid.NewString(),
			ProductID:  newID,
			Tier:       p.Tier,
			Name:       p.Name,
			Stock:      p.TotalStock,
			TotalStock: p.TotalStock,
			Weight:     p.Weight,
			SortOrder:  p.SortOrder,
			ImageURL:   img,
		}
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var exists int64
		if err := tx.Model(&models.Product{}).Where("id = ?", newID).Count(&exists).Error; err != nil {
			return err
		}
		if exists > 0 {
			return failf("商品代碼已被使用")
		}
		if err := tx.Create(&np).Error; err != nil {
			return err
		}
		if err := tx.Create(&newPrizes).Error; err != nil {
			return err
		}
		if publish {
			return tx.Model(&models.Product{}).Where("id = ?", product.ID).Update("is_published", false).Error
		}
		return nil
	})
	if err != nil {
		cleanup()
		var ue userFacingError
		if !errors.As(err, &ue) {
			log.Printf("admin: copy product %q -> %q: %v", product.ID, newID, err)
			ue = userFacingError{"複製失敗，請稍後再試"}
		}
		fail(ue.msg)
		return
	}
	saved := "copied"
	if publish {
		saved = "copied-published"
	}
	c.Redirect(http.StatusSeeOther, "/admin/products/"+newID+"?saved="+saved)
}
