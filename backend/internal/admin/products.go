package admin

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ichibango-backend/internal/models"
)

const lastPrizeTier = "最後賞"

var (
	productCategories = []string{"一番賞", "自製賞", "3C賞", "刮刮樂", "生活", "卡牌"}
	productStatuses   = []string{"現貨", "預購"} // 已售完 is derived from stock, never set by hand
	prizeTiers        = []string{"A賞", "B賞", "C賞", "D賞", "E賞", "F賞", lastPrizeTier}
	productIcons      = []string{
		"wand", "compass", "anchor", "skull", "vortex", "flame", "glasses", "smartphone", "waves",
		"sparkles", "sofa", "cards", "moon", "book", "trophy", "gift", "frame", "key", "ribbon", "crown",
	}
	productIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}$`)
	datePattern      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

var coverPresets = []struct{ Label, Value string }{
	{"翡翠青", "from-emerald-500 via-teal-400 to-cyan-300"},
	{"森林綠", "from-green-700 via-lime-500 to-yellow-400"},
	{"烈焰紅", "from-red-600 via-orange-500 to-yellow-400"},
	{"深海藍", "from-teal-500 via-cyan-500 to-blue-600"},
	{"太空灰", "from-gray-800 via-gray-600 to-gray-400"},
	{"金黃", "from-yellow-400 via-amber-400 to-orange-400"},
	{"奶茶粉", "from-rose-300 via-orange-200 to-amber-200"},
	{"魔法紫", "from-violet-600 via-purple-500 to-indigo-500"},
	{"海軍藍紅", "from-blue-700 via-indigo-600 to-red-500"},
	{"暗夜紫", "from-purple-700 via-indigo-600 to-slate-800"},
	{"櫻花綠", "from-rose-600 via-pink-500 to-teal-400"},
	{"晴空粉", "from-sky-400 via-indigo-300 to-pink-300"},
}

type productListRow struct {
	models.Product
	Remaining  int
	Total      int
	PrizeCount int
}

func (h *Handler) listProducts(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	query := h.DB.Table("products").
		Select(`products.*,
			COALESCE(SUM(prizes.stock) FILTER (WHERE prizes.tier <> ?), 0) AS remaining,
			COALESCE(SUM(prizes.total_stock) FILTER (WHERE prizes.tier <> ?), 0) AS total,
			COUNT(prizes.id) AS prize_count`, lastPrizeTier, lastPrizeTier).
		Joins("LEFT JOIN prizes ON prizes.product_id = products.id").
		Group("products.id").
		Order("products.sort_order ASC, products.created_at ASC")
	if q != "" {
		like := "%" + q + "%"
		query = query.Where("products.id ILIKE ? OR products.title ILIKE ?", like, like)
	}

	var all []productListRow
	if err := query.Scan(&all).Error; err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入商品。"})
		return
	}

	view := c.Query("view")
	if view != "unpublished" && view != "all" {
		view = "published"
	}
	var rows []productListRow
	published := 0
	for _, r := range all {
		if r.IsPublished {
			published++
		}
		if view == "all" || (view == "published") == r.IsPublished {
			rows = append(rows, r)
		}
	}
	type tab struct {
		Label, URL string
		Count      int
		Active     bool
	}
	tabURL := func(v string) string {
		u := url.Values{}
		if v != "published" {
			u.Set("view", v)
		}
		if q != "" {
			u.Set("q", q)
		}
		if len(u) == 0 {
			return "/admin/products"
		}
		return "/admin/products?" + u.Encode()
	}
	tabs := []tab{
		{"上架中", tabURL("published"), published, view == "published"},
		{"未上架", tabURL("unpublished"), len(all) - published, view == "unpublished"},
		{"全部", tabURL("all"), len(all), view == "all"},
	}
	data := gin.H{"Title": "商品管理", "Rows": rows, "Query": q, "View": view, "Tabs": tabs}
	switch c.Query("saved") {
	case "1":
		data["Flash"] = "已儲存"
	case "deleted":
		data["Flash"] = "商品已刪除"
	}
	h.render(c, http.StatusOK, "products", "layout", data)
}

type productForm struct {
	ID, Title, Category, Description, Price, OriginalPrice, Status string
	CoverGradient, Icon, SaleStart, SaleEnd, SortOrder, ImageURL   string
	IsHot, IsNew, IsPublished                                      bool
}

func formFromProduct(p *models.Product) productForm {
	f := productForm{
		ID: p.ID, Title: p.Title, Category: p.Category, Description: p.Description,
		Price: strconv.Itoa(p.Price), Status: p.Status, CoverGradient: p.CoverGradient, Icon: p.Icon,
		SaleStart: p.SaleStart, SaleEnd: p.SaleEnd, SortOrder: strconv.Itoa(p.SortOrder), ImageURL: p.ImageURL,
		IsHot: p.IsHot, IsNew: p.IsNew, IsPublished: p.IsPublished,
	}
	if p.OriginalPrice != nil {
		f.OriginalPrice = strconv.Itoa(*p.OriginalPrice)
	}
	return f
}

func readProductForm(c *gin.Context) productForm {
	return productForm{
		ID:            strings.TrimSpace(c.PostForm("id")),
		Title:         strings.TrimSpace(c.PostForm("title")),
		Category:      c.PostForm("category"),
		Description:   strings.TrimSpace(c.PostForm("description")),
		Price:         strings.TrimSpace(c.PostForm("price")),
		OriginalPrice: strings.TrimSpace(c.PostForm("original_price")),
		Status:        c.PostForm("status"),
		CoverGradient: c.PostForm("cover_gradient"),
		Icon:          c.PostForm("icon"),
		SaleStart:     strings.TrimSpace(c.PostForm("sale_start")),
		SaleEnd:       strings.TrimSpace(c.PostForm("sale_end")),
		SortOrder:     strings.TrimSpace(c.PostForm("sort_order")),
		IsHot:         c.PostForm("is_hot") == "1",
		IsNew:         c.PostForm("is_new") == "1",
		IsPublished:   c.PostForm("is_published") == "1",
	}
}

func (f productForm) apply(p *models.Product) error {
	price, err := strconv.Atoi(f.Price)
	switch {
	case f.Title == "":
		return errors.New("請填寫商品名稱")
	case err != nil || price < 1:
		return errors.New("每抽價格必須是大於 0 的整數")
	case !slices.Contains(productCategories, f.Category):
		return errors.New("請選擇分類")
	case !slices.Contains(productStatuses, f.Status):
		return errors.New("請選擇販售狀態")
	case f.Icon != "" && !slices.Contains(productIcons, f.Icon):
		return errors.New("圖示不正確")
	case f.SaleStart != "" && !datePattern.MatchString(f.SaleStart),
		f.SaleEnd != "" && !datePattern.MatchString(f.SaleEnd):
		return errors.New("日期格式不正確")
	case f.SaleStart != "" && f.SaleEnd != "" && f.SaleEnd < f.SaleStart:
		return errors.New("結束日期不可早於開始日期")
	}
	if f.CoverGradient != "" && !slices.ContainsFunc(coverPresets, func(p struct{ Label, Value string }) bool {
		return p.Value == f.CoverGradient
	}) {
		return errors.New("封面配色不正確")
	}

	var originalPrice *int
	if f.OriginalPrice != "" {
		op, err := strconv.Atoi(f.OriginalPrice)
		if err != nil || op <= price {
			return errors.New("原價必須是大於每抽價格的整數，沒有原價請留白")
		}
		originalPrice = &op
	}
	sortOrder := 0
	if f.SortOrder != "" {
		if sortOrder, err = strconv.Atoi(f.SortOrder); err != nil {
			return errors.New("排序必須是整數")
		}
	}

	p.Title, p.Category, p.Description = f.Title, f.Category, f.Description
	p.Price, p.OriginalPrice, p.Status = price, originalPrice, f.Status
	p.CoverGradient, p.Icon = f.CoverGradient, f.Icon
	p.SaleStart, p.SaleEnd, p.SortOrder = f.SaleStart, f.SaleEnd, sortOrder
	p.IsHot, p.IsNew, p.IsPublished = f.IsHot, f.IsNew, f.IsPublished
	return nil
}

func (h *Handler) productFormData(title string, form productForm, isNew bool) gin.H {
	return gin.H{
		"Title":         title,
		"Form":          form,
		"IsNew":         isNew,
		"Categories":    productCategories,
		"Statuses":      productStatuses,
		"Icons":         productIcons,
		"CoverPresets":  coverPresets,
		"Tiers":         prizeTiers,
		"LastPrizeTier": lastPrizeTier,
	}
}

func (h *Handler) newProduct(c *gin.Context) {
	form := productForm{Category: productCategories[0], Status: productStatuses[0], CoverGradient: coverPresets[0].Value, Icon: "gift"}
	h.render(c, http.StatusOK, "product", "layout", h.productFormData("新增商品", form, true))
}

func (h *Handler) createProduct(c *gin.Context) {
	form := readProductForm(c)
	mf, _ := c.MultipartForm()

	fail := func(msg string) {
		data := h.productFormData("新增商品", form, true)
		data["Error"] = msg
		h.render(c, http.StatusUnprocessableEntity, "product", "layout", data)
	}

	if !productIDPattern.MatchString(form.ID) {
		fail("商品代碼只能用小寫英文、數字和連字號（-），2–63 字")
		return
	}
	var product models.Product
	product.ID = form.ID
	if err := form.apply(&product); err != nil {
		fail(err.Error())
		return
	}
	var exists int64
	if err := h.DB.Model(&models.Product{}).Where("id = ?", form.ID).Count(&exists).Error; err != nil {
		log.Printf("admin: check product id %q: %v", form.ID, err)
		fail("無法確認商品代碼，請稍後再試")
		return
	}
	if exists > 0 {
		fail("商品代碼已被使用")
		return
	}

	imageURL, _, err := h.formImage(mf, "image", "", product.ID, product.ID+"-cover")
	if err != nil {
		fail(err.Error())
		return
	}
	product.ImageURL = imageURL
	if err := h.DB.Create(&product).Error; err != nil {
		h.removeUpload(imageURL)
		fail("建立失敗，請稍後再試")
		return
	}
	c.Redirect(http.StatusSeeOther, "/admin/products/"+product.ID+"?saved=created")
}

func (h *Handler) loadProduct(c *gin.Context) (*models.Product, bool) {
	var product models.Product
	err := h.DB.First(&product, "id = ?", c.Param("id")).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		h.render(c, http.StatusNotFound, "message", "layout", gin.H{"Title": "找不到商品", "Body": "這個商品不存在。"})
		return nil, false
	}
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入商品。"})
		return nil, false
	}
	return &product, true
}

type prizeRow struct {
	models.Prize
	Drawn int
}

func (h *Handler) productPageData(product *models.Product, form productForm) (gin.H, error) {
	var prizes []models.Prize
	if err := h.DB.Where("product_id = ?", product.ID).Order("sort_order ASC, created_at ASC").Find(&prizes).Error; err != nil {
		return nil, err
	}
	rows := make([]prizeRow, len(prizes))
	total, remaining, hasLast := 0, 0, false
	for i, p := range prizes {
		rows[i] = prizeRow{Prize: p, Drawn: p.TotalStock - p.Stock}
		if p.Tier == lastPrizeTier {
			hasLast = true
			continue
		}
		total += p.TotalStock
		remaining += p.Stock
	}
	var drawCount int64
	if err := h.DB.Model(&models.DrawRecord{}).Where("product_id = ?", product.ID).Count(&drawCount).Error; err != nil {
		return nil, err
	}

	data := h.productFormData("編輯商品", form, false)
	data["P"] = product
	data["Prizes"] = rows
	data["TotalDraws"] = total
	data["RemainingDraws"] = remaining
	data["DrawCount"] = drawCount
	data["HasLastPrize"] = hasLast
	data["NewPrize"] = prizeForm{Tier: prizeTiers[0], TotalStock: "1", Weight: "1"}
	data["CopyID"] = h.nextRoundID(product.ID)
	data["SoldOut"] = total > 0 && remaining == 0
	return data, nil
}

var productFlashes = map[string]string{
	"1":                "已儲存",
	"created":          "商品已建立，接著新增獎項，確認無誤後再勾選「上架」",
	"prize":            "獎項已新增",
	"deleted":          "獎項已刪除",
	"copied":           "已複製成新一期，獎項數量全部補滿。確認無誤後再勾選「上架」",
	"copied-published": "已複製成新一期並上架，原商品已下架",
}

func (h *Handler) editProduct(c *gin.Context) {
	product, ok := h.loadProduct(c)
	if !ok {
		return
	}
	data, err := h.productPageData(product, formFromProduct(product))
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入獎項。"})
		return
	}
	data["Flash"] = productFlashes[c.Query("saved")]
	h.render(c, http.StatusOK, "product", "layout", data)
}

func (h *Handler) updateProduct(c *gin.Context) {
	product, ok := h.loadProduct(c)
	if !ok {
		return
	}
	form := readProductForm(c)
	form.ID = product.ID
	form.ImageURL = product.ImageURL
	mf, _ := c.MultipartForm()

	fail := func(msg string) {
		data, err := h.productPageData(product, form)
		if err != nil {
			h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入獎項。"})
			return
		}
		data["Error"] = msg
		h.render(c, http.StatusUnprocessableEntity, "product", "layout", data)
	}

	updated := *product
	if err := form.apply(&updated); err != nil {
		fail(err.Error())
		return
	}
	oldImage := product.ImageURL
	imageURL, changed, err := h.formImage(mf, "image", oldImage, product.ID, product.ID+"-cover")
	if err != nil {
		fail(err.Error())
		return
	}
	updated.ImageURL = imageURL

	if err := h.DB.Model(&models.Product{}).Where("id = ?", product.ID).Select(
		"Title", "Category", "Description", "Price", "OriginalPrice", "Status", "CoverGradient",
		"Icon", "ImageURL", "IsHot", "IsNew", "SaleStart", "SaleEnd", "SortOrder", "IsPublished",
	).Updates(&updated).Error; err != nil {
		if changed {
			h.removeUpload(imageURL)
		}
		fail("儲存失敗，請稍後再試")
		return
	}
	if changed {
		h.removeUpload(oldImage)
	}
	c.Redirect(http.StatusSeeOther, "/admin/products/"+product.ID+"?saved=1")
}

// ---- prizes ----

type prizeForm struct {
	Tier, Name, TotalStock, Weight, SortOrder string
}

func readPrizeForm(c *gin.Context) prizeForm {
	return prizeForm{
		Tier:       c.PostForm("tier"),
		Name:       strings.TrimSpace(c.PostForm("name")),
		TotalStock: strings.TrimSpace(c.PostForm("total_stock")),
		Weight:     strings.TrimSpace(c.PostForm("weight")),
		SortOrder:  strings.TrimSpace(c.PostForm("sort_order")),
	}
}

type parsedPrize struct {
	Tier, Name               string
	TotalStock, Weight, Sort int
	HasSort                  bool
}

func (f prizeForm) parse() (parsedPrize, error) {
	var p parsedPrize
	var err error
	p.Tier, p.Name = f.Tier, f.Name
	switch {
	case !slices.Contains(prizeTiers, f.Tier):
		return p, errors.New("請選擇賞別")
	case f.Name == "":
		return p, errors.New("請填寫獎項名稱")
	}
	if p.TotalStock, err = strconv.Atoi(f.TotalStock); err != nil || p.TotalStock < 0 || p.TotalStock > 100000 {
		return p, errors.New("總數量必須是 0–100000 的整數")
	}
	if p.Weight, err = strconv.Atoi(f.Weight); err != nil || p.Weight < 1 {
		return p, errors.New("權重必須是大於 0 的整數")
	}
	if f.SortOrder != "" {
		if p.Sort, err = strconv.Atoi(f.SortOrder); err != nil {
			return p, errors.New("排序必須是整數")
		}
		p.HasSort = true
	}
	return p, nil
}

type userFacingError struct{ msg string }

func (e userFacingError) Error() string { return e.msg }

func failf(format string, args ...any) error { return userFacingError{fmt.Sprintf(format, args...)} }

func checkSlots(tx *gorm.DB, productID string, newTotal int) error {
	var maxSlot int
	if err := tx.Model(&models.DrawRecord{}).Where("product_id = ?", productID).
		Select("COALESCE(MAX(slot_number), 0)").Scan(&maxSlot).Error; err != nil {
		return err
	}
	if newTotal < maxSlot {
		return failf("已經有人抽走第 %d 號籤，總抽數不能少於 %d", maxSlot, maxSlot)
	}
	return nil
}

func lockProductPrizes(tx *gorm.DB, productID string) ([]models.Prize, error) {
	var product models.Product
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, "id = ?", productID).Error; err != nil {
		return nil, err
	}
	var prizes []models.Prize
	err := tx.Where("product_id = ?", productID).Find(&prizes).Error
	return prizes, err
}

func tierFileSlug(tier string) string {
	if tier == lastPrizeTier {
		return "last"
	}
	return strings.ToLower(strings.TrimSuffix(tier, "賞"))
}

func drawTotal(prizes []models.Prize, skipID string) int {
	total := 0
	for _, p := range prizes {
		if p.ID != skipID && p.Tier != lastPrizeTier {
			total += p.TotalStock
		}
	}
	return total
}

func (h *Handler) productError(c *gin.Context, product *models.Product, msg string, newPrize prizeForm) {
	data, err := h.productPageData(product, formFromProduct(product))
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入獎項。"})
		return
	}
	data["PrizeError"] = msg
	data["NewPrize"] = newPrize
	h.render(c, http.StatusUnprocessableEntity, "product", "layout", data)
}

func (h *Handler) createPrize(c *gin.Context) {
	product, ok := h.loadProduct(c)
	if !ok {
		return
	}
	form := readPrizeForm(c)
	parsed, err := form.parse()
	if err == nil && parsed.Tier == lastPrizeTier && parsed.TotalStock > 1 {
		err = errors.New("最後賞數量只能是 0 或 1")
	}
	if err == nil && parsed.Tier != lastPrizeTier && parsed.TotalStock < 1 {
		err = errors.New("一般獎項數量至少為 1")
	}
	if err != nil {
		h.productError(c, product, err.Error(), form)
		return
	}

	mf, _ := c.MultipartForm()
	imageURL, _, err := h.formImage(mf, "image", "", product.ID, product.ID+"-"+tierFileSlug(parsed.Tier))
	if err != nil {
		h.productError(c, product, err.Error(), form)
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		prizes, err := lockProductPrizes(tx, product.ID)
		if err != nil {
			return err
		}
		maxSort := -1
		for _, p := range prizes {
			if parsed.Tier == lastPrizeTier && p.Tier == lastPrizeTier {
				return failf("這個商品已經有最後賞了")
			}
			maxSort = max(maxSort, p.SortOrder)
		}
		sort := maxSort + 1
		if parsed.HasSort {
			sort = parsed.Sort
		}
		return tx.Create(&models.Prize{
			ID:         uuid.NewString(),
			ProductID:  product.ID,
			Tier:       parsed.Tier,
			Name:       parsed.Name,
			Stock:      parsed.TotalStock,
			TotalStock: parsed.TotalStock,
			Weight:     parsed.Weight,
			SortOrder:  sort,
			ImageURL:   imageURL,
		}).Error
	})
	if err != nil {
		h.removeUpload(imageURL)
		var ue userFacingError
		if !errors.As(err, &ue) {
			ue = userFacingError{"新增失敗，請稍後再試"}
		}
		h.productError(c, product, ue.msg, form)
		return
	}
	c.Redirect(http.StatusSeeOther, "/admin/products/"+product.ID+"?saved=prize#prizes")
}

func (h *Handler) loadPrize(c *gin.Context, product *models.Product) (*models.Prize, bool) {
	var prize models.Prize
	err := h.DB.First(&prize, "id = ? AND product_id = ?", c.Param("prizeID"), product.ID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		h.render(c, http.StatusNotFound, "message", "layout", gin.H{"Title": "找不到獎項", "Body": "這個獎項不存在。"})
		return nil, false
	}
	if err != nil {
		h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入獎項。"})
		return nil, false
	}
	return &prize, true
}

func (h *Handler) prizePageData(product *models.Product, prize *models.Prize, form prizeForm) gin.H {
	return gin.H{
		"Title":         "編輯獎項",
		"P":             product,
		"Prize":         prize,
		"Drawn":         prize.TotalStock - prize.Stock,
		"Form":          form,
		"Tiers":         prizeTiers,
		"LastPrizeTier": lastPrizeTier,
	}
}

func (h *Handler) editPrize(c *gin.Context) {
	product, ok := h.loadProduct(c)
	if !ok {
		return
	}
	prize, ok := h.loadPrize(c, product)
	if !ok {
		return
	}
	form := prizeForm{
		Tier: prize.Tier, Name: prize.Name, TotalStock: strconv.Itoa(prize.TotalStock),
		Weight: strconv.Itoa(prize.Weight), SortOrder: strconv.Itoa(prize.SortOrder),
	}
	data := h.prizePageData(product, prize, form)
	if c.Query("saved") == "1" {
		data["Flash"] = "已儲存"
	}
	h.render(c, http.StatusOK, "prize", "layout", data)
}

func (h *Handler) updatePrize(c *gin.Context) {
	product, ok := h.loadProduct(c)
	if !ok {
		return
	}
	prize, ok := h.loadPrize(c, product)
	if !ok {
		return
	}
	form := readPrizeForm(c)
	fail := func(msg string) {
		data := h.prizePageData(product, prize, form)
		data["Error"] = msg
		h.render(c, http.StatusUnprocessableEntity, "prize", "layout", data)
	}

	parsed, err := form.parse()
	if err != nil {
		fail(err.Error())
		return
	}
	mf, _ := c.MultipartForm()
	oldImage := prize.ImageURL
	imageURL, imageChanged, err := h.formImage(mf, "image", oldImage, product.ID, product.ID+"-"+tierFileSlug(parsed.Tier))
	if err != nil {
		fail(err.Error())
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		prizes, err := lockProductPrizes(tx, product.ID)
		if err != nil {
			return err
		}

		var current models.Prize
		if err := tx.First(&current, "id = ?", prize.ID).Error; err != nil {
			return err
		}
		drawn := current.TotalStock - current.Stock

		if parsed.Tier != current.Tier {
			if drawn > 0 {
				return failf("已經有人抽中這個獎項，不能更改賞別")
			}
			if parsed.Tier == lastPrizeTier {
				for _, p := range prizes {
					if p.ID != current.ID && p.Tier == lastPrizeTier {
						return failf("這個商品已經有最後賞了")
					}
				}
			}
		}
		if parsed.Tier == lastPrizeTier && parsed.TotalStock > 1 {
			return failf("最後賞數量只能是 0 或 1")
		}
		if parsed.TotalStock < drawn {
			return failf("已經抽出 %d 個，總數量不能少於 %d", drawn, drawn)
		}
		newTotal := drawTotal(prizes, current.ID)
		if parsed.Tier != lastPrizeTier {
			newTotal += parsed.TotalStock
		}
		if err := checkSlots(tx, product.ID, newTotal); err != nil {
			return err
		}

		sort := current.SortOrder
		if parsed.HasSort {
			sort = parsed.Sort
		}
		return tx.Model(&models.Prize{}).Where("id = ?", current.ID).Updates(map[string]any{
			"tier":        parsed.Tier,
			"name":        parsed.Name,
			"total_stock": parsed.TotalStock,
			"stock":       parsed.TotalStock - drawn,
			"weight":      parsed.Weight,
			"sort_order":  sort,
			"image_url":   imageURL,
			"updated_at":  time.Now(),
		}).Error
	})
	if err != nil {
		if imageChanged {
			h.removeUpload(imageURL)
		}
		var ue userFacingError
		if !errors.As(err, &ue) {
			ue = userFacingError{"儲存失敗，請稍後再試"}
		}
		fail(ue.msg)
		return
	}
	if imageChanged {
		h.removeUpload(oldImage)
	}
	c.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/products/%s/prizes/%s?saved=1", product.ID, prize.ID))
}

func (h *Handler) deletePrize(c *gin.Context) {
	product, ok := h.loadProduct(c)
	if !ok {
		return
	}
	prize, ok := h.loadPrize(c, product)
	if !ok {
		return
	}

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if _, err := lockProductPrizes(tx, product.ID); err != nil {
			return err
		}
		var used int64
		if err := tx.Model(&models.DrawRecord{}).Where("prize_id = ?", prize.ID).Count(&used).Error; err != nil {
			return err
		}
		if used > 0 {
			return failf("已經有人抽中這個獎項，不能刪除；可以把數量改成目前已抽出的數量")
		}
		return tx.Delete(&models.Prize{}, "id = ?", prize.ID).Error
	})
	if err != nil {
		var ue userFacingError
		if !errors.As(err, &ue) {
			ue = userFacingError{"刪除失敗，請稍後再試"}
		}
		form := prizeForm{
			Tier: prize.Tier, Name: prize.Name, TotalStock: strconv.Itoa(prize.TotalStock),
			Weight: strconv.Itoa(prize.Weight), SortOrder: strconv.Itoa(prize.SortOrder),
		}
		data := h.prizePageData(product, prize, form)
		data["Error"] = ue.msg
		h.render(c, http.StatusUnprocessableEntity, "prize", "layout", data)
		return
	}
	h.removeUpload(prize.ImageURL)
	c.Redirect(http.StatusSeeOther, "/admin/products/"+product.ID+"?saved=deleted#prizes")
}

func (h *Handler) deleteProduct(c *gin.Context) {
	product, ok := h.loadProduct(c)
	if !ok {
		return
	}

	var prizes []models.Prize
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var err error
		if prizes, err = lockProductPrizes(tx, product.ID); err != nil {
			return err
		}
		var used int64
		if err := tx.Model(&models.DrawRecord{}).Where("product_id = ?", product.ID).Count(&used).Error; err != nil {
			return err
		}
		if used > 0 {
			return failf("這個商品已經有 %d 筆抽獎紀錄，不能刪除；可以取消勾選「上架」讓前台看不到", used)
		}
		if err := tx.Delete(&models.Prize{}, "product_id = ?", product.ID).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Product{}, "id = ?", product.ID).Error
	})
	if err != nil {
		var ue userFacingError
		if !errors.As(err, &ue) {
			ue = userFacingError{"刪除失敗，請稍後再試"}
		}
		data, derr := h.productPageData(product, formFromProduct(product))
		if derr != nil {
			h.render(c, http.StatusInternalServerError, "message", "layout", gin.H{"Title": "系統錯誤", "Body": "無法載入獎項。"})
			return
		}
		data["Error"] = ue.msg
		h.render(c, http.StatusUnprocessableEntity, "product", "layout", data)
		return
	}

	h.removeUpload(product.ImageURL)
	for _, p := range prizes {
		h.removeUpload(p.ImageURL)
	}
	h.removeUploadDir(product.ID)
	c.Redirect(http.StatusSeeOther, "/admin/products?saved=deleted")
}
