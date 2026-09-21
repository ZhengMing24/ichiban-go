package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"ichibango-backend/internal/config"
	"ichibango-backend/internal/ecpay"
	"ichibango-backend/internal/models"
	"ichibango-backend/internal/response"
)

var topupPlans = map[int]int{
	100: 0, 300: 0, 500: 10, 1000: 30,
	3000: 150, 5000: 300, 10000: 800, 30000: 3000,
}

var ecpayPayments = map[string]string{"card": "Credit", "atm": "ATM", "cvs": "CVS"}

var taipei = time.FixedZone("Asia/Taipei", 8*60*60)

var errAmountMismatch = errors.New("amount mismatch")

type TopupHandler struct {
	DB  *gorm.DB
	Cfg config.Config
}

func NewTopupHandler(db *gorm.DB, cfg config.Config) *TopupHandler {
	return &TopupHandler{DB: db, Cfg: cfg}
}

func newMerchantTradeNo(now time.Time) string {
	return "T" + now.Format("20060102150405") + fmt.Sprintf("%05d", rand.Intn(100000))
}

type CreateTopupRequest struct {
	Amount  int    `json:"amount" binding:"required"`
	Payment string `json:"payment" binding:"required"`
}

func (h *TopupHandler) CreateOrder(c *gin.Context) {
	userID := c.GetString("userID")

	var req CreateTopupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "請選擇儲值方案與付款方式")
		return
	}
	bonus, ok := topupPlans[req.Amount]
	if !ok {
		response.Error(c, http.StatusBadRequest, "儲值方案不存在")
		return
	}
	choosePayment, ok := ecpayPayments[req.Payment]
	if !ok {
		response.Error(c, http.StatusBadRequest, "不支援的付款方式")
		return
	}

	now := time.Now().In(taipei)
	order := models.TopupOrder{
		ID:              uuid.NewString(),
		MerchantTradeNo: newMerchantTradeNo(now),
		UserID:          userID,
		Amount:          req.Amount,
		Points:          req.Amount + bonus,
		PaymentMethod:   req.Payment,
		Status:          "pending",
	}
	if err := h.DB.Create(&order).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "建立訂單失敗")
		return
	}

	params := map[string]string{
		"MerchantID":        h.Cfg.ECPayMerchantID,
		"MerchantTradeNo":   order.MerchantTradeNo,
		"MerchantTradeDate": now.Format("2006/01/02 15:04:05"),
		"PaymentType":       "aio",
		"TotalAmount":       strconv.Itoa(order.Amount),
		"TradeDesc":         "IchibanGo點數儲值",
		"ItemName":          fmt.Sprintf("IchibanGo點數 %d 點", order.Points),
		"ReturnURL":         h.Cfg.PublicAPIURL + "/webhooks/ecpay",
		"ChoosePayment":     choosePayment,
		"ClientBackURL":     h.Cfg.FrontendOrigin + "/topup/result?order=" + order.ID,
		"EncryptType":       "1",
	}
	params["CheckMacValue"] = ecpay.CheckMacValue(params, h.Cfg.ECPayHashKey, h.Cfg.ECPayHashIV)

	// 資料 POST 到 action_url，使用者就會進到綠界付款頁。
	response.Created(c, "訂單建立成功", gin.H{
		"order_id":   order.ID,
		"action_url": h.Cfg.ECPayCheckoutURL,
		"params":     params,
	})
}

func (h *TopupHandler) ECPayNotify(c *gin.Context) {
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusBadRequest, "0|bad request")
		return
	}
	params := make(map[string]string, len(c.Request.PostForm))
	for k, v := range c.Request.PostForm {
		params[k] = v[0]
	}

	if !ecpay.Verify(params, h.Cfg.ECPayHashKey, h.Cfg.ECPayHashIV) {
		c.String(http.StatusBadRequest, "0|CheckMacValue error")
		return
	}

	// SimulatePaid=1 是綠界廠商後台的「模擬付款」，簽章合法但沒有真的收到錢的話無法入帳
	// if params["RtnCode"] != "1" || params["SimulatePaid"] == "1"
	if params["RtnCode"] != "1" {
		c.String(http.StatusOK, "1|OK")
		return
	}

	merchantTradeNo := params["MerchantTradeNo"]
	err := h.markPaid(merchantTradeNo, params["TradeAmt"], params["TradeNo"])
	switch {
	case err == nil:

	case errors.Is(err, errAmountMismatch):
		log.Printf("ecpay notify: amount mismatch, order marked abnormal (params=%v)", params)
		if err := h.markAbnormal(merchantTradeNo, params["TradeNo"]); err != nil {
			log.Printf("ecpay notify: mark abnormal failed: %v (MerchantTradeNo=%s)", err, merchantTradeNo)
			c.String(http.StatusInternalServerError, "0|error")
			return
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		log.Printf("ecpay notify: order not found, needs manual review (params=%v)", params)
	default:
		log.Printf("ecpay notify failed: %v (MerchantTradeNo=%s)", err, merchantTradeNo)
		c.String(http.StatusInternalServerError, "0|error")
		return
	}

	c.String(http.StatusOK, "1|OK")
}

func (h *TopupHandler) markAbnormal(merchantTradeNo, ecpayTradeNo string) error {
	return h.DB.Model(&models.TopupOrder{}).
		Where("merchant_trade_no = ? AND status = ?", merchantTradeNo, "pending").
		Updates(map[string]any{
			"status":         "abnormal",
			"ecpay_trade_no": ecpayTradeNo,
		}).Error
}

func (h *TopupHandler) markPaid(merchantTradeNo, tradeAmt, ecpayTradeNo string) error {
	return h.DB.Transaction(func(tx *gorm.DB) error {
		var order models.TopupOrder
		if err := tx.Where("merchant_trade_no = ?", merchantTradeNo).First(&order).Error; err != nil {
			return err
		}
		if strconv.Itoa(order.Amount) != tradeAmt {
			return errAmountMismatch
		}

		result := tx.Model(&models.TopupOrder{}).
			Where("id = ? AND status = ?", order.ID, "pending").
			Updates(map[string]any{
				"status":         "paid",
				"ecpay_trade_no": ecpayTradeNo,
				"paid_at":        time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}

		return tx.Model(&models.User{}).
			Where("id = ?", order.UserID).
			Update("points", gorm.Expr("points + ?", order.Points)).Error
	})
}

type topupOrderResponse struct {
	models.TopupOrder
	// 向綠界查到的付款結果：paid / unpaid / failed，查詢失敗時是 unknown。
	PaymentResult string `json:"payment_result"`
}

func (h *TopupHandler) GetOrder(c *gin.Context) {
	var order models.TopupOrder
	if err := h.DB.Where("id = ? AND user_id = ?", c.Param("id"), c.GetString("userID")).
		First(&order).Error; err != nil {
		response.Error(c, http.StatusNotFound, "找不到這筆訂單")
		return
	}
	// 已付款或異常的訂單都是綠界確認收到錢的，不用再去查綠界。
	if order.Status != "pending" {
		response.OK(c, "查詢成功", topupOrderResponse{order, "paid"})
		return
	}

	result := h.queryECPay(c.Request.Context(), &order)
	response.OK(c, "查詢成功", topupOrderResponse{order, result})
}

func (h *TopupHandler) queryECPay(ctx context.Context, order *models.TopupOrder) string {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	info, err := ecpay.QueryTradeInfo(ctx, h.Cfg.ECPayQueryURL, h.Cfg.ECPayMerchantID,
		order.MerchantTradeNo, h.Cfg.ECPayHashKey, h.Cfg.ECPayHashIV)
	if err != nil {
		log.Printf("ecpay query failed: %v (MerchantTradeNo=%s)", err, order.MerchantTradeNo)
		return "unknown"
	}

	switch info["TradeStatus"] {
	case "1":
		err := h.markPaid(order.MerchantTradeNo, info["TradeAmt"], info["TradeNo"])
		if errors.Is(err, errAmountMismatch) {
			log.Printf("ecpay query: amount mismatch, order marked abnormal (MerchantTradeNo=%s, TradeAmt=%s)",
				order.MerchantTradeNo, info["TradeAmt"])
			err = h.markAbnormal(order.MerchantTradeNo, info["TradeNo"])
		}
		if err != nil {
			log.Printf("ecpay query mark paid failed: %v (MerchantTradeNo=%s)", err, order.MerchantTradeNo)
			return "unknown"
		}
		if err := h.DB.First(order, "id = ?", order.ID).Error; err != nil {
			return "unknown"
		}
		return "paid"
	case "10200095":
		return "failed"
	default:
		// 0 是未付款；使用者在綠界選付款方式那頁離開的話 綠界查不到這筆 也算未付款
		return "unpaid"
	}
}

func (h *TopupHandler) ListMyOrders(c *gin.Context) {
	query := h.DB.Where("user_id = ?", c.GetString("userID"))

	if from := c.Query("from"); from != "" {
		t, err := time.ParseInLocation("2006-01-02", from, taipei)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "起始日期格式錯誤")
			return
		}
		query = query.Where("created_at >= ?", t)
	}
	if to := c.Query("to"); to != "" {
		t, err := time.ParseInLocation("2006-01-02", to, taipei)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "結束日期格式錯誤")
			return
		}
		query = query.Where("created_at < ?", t.AddDate(0, 0, 1))
	}

	orders := []models.TopupOrder{}
	if err := query.Order("created_at DESC").Limit(100).Find(&orders).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "查詢儲值紀錄失敗")
		return
	}
	response.OK(c, "查詢成功", orders)
}
