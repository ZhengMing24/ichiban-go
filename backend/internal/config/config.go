package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	JWTSecret        []byte
	DatabaseURL      string
	FrontendOrigin   string
	UploadDir        string
	WebDir           string
	ECPayMerchantID  string
	ECPayHashKey     string
	ECPayHashIV      string
	ECPayCheckoutURL string
	ECPayQueryURL    string
	PublicAPIURL     string
	TrustedProxies   []string
}

func Load() Config {
	_ = godotenv.Load()
	checkoutURL := getEnv("ECPAY_CHECKOUT_URL", "")

	return Config{
		Port:             getEnv("PORT", "8080"),
		JWTSecret:        []byte(getEnv("JWT_SECRET", "dev-secret-change-me")),
		DatabaseURL:      getEnv("DATABASE_URL", "postgres://ichiban:ichiban@localhost:5432/ichibango?sslmode=disable"),
		FrontendOrigin:   getEnv("FRONTEND_ORIGIN", "http://localhost:5174"),
		WebDir:           getEnv("WEB_DIR", ""),
		UploadDir:        getEnv("UPLOAD_DIR", "uploads"),
		ECPayMerchantID:  getEnv("ECPAY_MERCHANT_ID", ""),
		ECPayHashKey:     getEnv("ECPAY_HASH_KEY", ""),
		ECPayHashIV:      getEnv("ECPAY_HASH_IV", ""),
		ECPayCheckoutURL: checkoutURL,
		ECPayQueryURL: getEnv("ECPAY_QUERY_URL", strings.Replace(checkoutURL, "AioCheckOut", "QueryTradeInfo", 1)),
		PublicAPIURL: strings.TrimRight(getEnv("PUBLIC_API_URL", ""), "/"),
		TrustedProxies: splitList(getEnv("TRUSTED_PROXIES", "")),
	}
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
