package ecpay

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

func CheckMacValue(params map[string]string, hashKey, hashIV string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return strings.ToLower(keys[i]) < strings.ToLower(keys[j])
	})

	var b strings.Builder
	b.WriteString("HashKey=" + hashKey)
	for _, k := range keys {
		b.WriteString("&" + k + "=" + params[k])
	}
	b.WriteString("&HashIV=" + hashIV)

	encoded := strings.ToLower(url.QueryEscape(b.String()))
	encoded = strings.NewReplacer("%21", "!", "%2a", "*", "%28", "(", "%29", ")").Replace(encoded)

	sum := sha256.Sum256([]byte(encoded))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func Verify(params map[string]string, hashKey, hashIV string) bool {
	rest := make(map[string]string, len(params))
	for k, v := range params {
		if k != "CheckMacValue" {
			rest[k] = v
		}
	}
	want := CheckMacValue(rest, hashKey, hashIV)
	got := strings.ToUpper(params["CheckMacValue"])
	return subtle.ConstantTimeCompare([]byte(want), []byte(got)) == 1
}

// QueryTradeInfo 向綠界查詢訂單的付款狀態，回傳綠界的原始欄位（已驗過簽章）。
// 常用欄位：TradeStatus（0 未付款、1 已付款、10200095 付款失敗）、TradeAmt、TradeNo。
func QueryTradeInfo(ctx context.Context, queryURL, merchantID, merchantTradeNo, hashKey, hashIV string) (map[string]string, error) {
	params := map[string]string{
		"MerchantID":      merchantID,
		"MerchantTradeNo": merchantTradeNo,
		"TimeStamp":       strconv.FormatInt(time.Now().Unix(), 10),
	}
	params["CheckMacValue"] = CheckMacValue(params, hashKey, hashIV)

	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, queryURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ecpay query: HTTP %d", resp.StatusCode)
	}

	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, err
	}
	result := make(map[string]string, len(values))
	for k, v := range values {
		result[k] = v[0]
	}
	if !Verify(result, hashKey, hashIV) {
		return nil, errors.New("ecpay query: CheckMacValue error")
	}
	return result, nil
}
