# IchibanGo Backend

Go + Gin + GORM + PostgreSQL，提供會員、抽獎、儲值（綠界 ECPay）、出貨等 API，
以及後台管理介面 `/admin`。

## 啟動方式

```bash
# 在專案根目錄先起資料庫
docker compose up -d postgres

# 啟動後端
cd backend
cp .env.example .env
go mod tidy
UPLOAD_DIR=../uploads go run main.go

# 要讓 8080 同時提供前端網頁：先在根目錄 npm run build，再
WEB_DIR=../dist UPLOAD_DIR=../uploads go run main.go
```

伺服器預設跑在 `http://localhost:8080`，啟動時會自動建立 / 更新資料表。

- `UPLOAD_DIR=../uploads`：跟 Docker 共用根目錄的 `uploads/` 圖片
- `WEB_DIR=../dist`：提供打包好的前端

## 主要環境變數（`.env`）

| 變數              | 說明                                  |
| ----------------- | ------------------------------------- |
| `PORT`            | 伺服器 port，預設 `8080`              |
| `JWT_SECRET`      | JWT 簽章金鑰                          |
| `DATABASE_URL`    | PostgreSQL 連線字串                   |
| `FRONTEND_ORIGIN` | 前端網址（付款完成後導回）            |
| `ECPAY_*`         | 綠界金流設定（預設為測試環境）        |
| `PUBLIC_API_URL`  | 對外網址，給綠界回呼用（本機可用 ngrok） |