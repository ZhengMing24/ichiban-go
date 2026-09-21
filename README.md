# IchibanGo

一番賞線上抽獎網站。

- 前端：React + TypeScript + Vite + Tailwind CSS（根目錄）
- 後端：Go + Gin + GORM + PostgreSQL（`backend/`，詳見 [backend/README.md](backend/README.md)）
- 金流：綠界 ECPay

## 啟動方式

### 方式一：Docker Compose（一次跑起全部）

```bash
cp backend/.env.example backend/.env
docker compose up -d
```

打開 `http://localhost:8080`，前端、API、後台 `/admin` 都在同一個 port。

### 方式二：本機開發

1. 啟動資料庫（只起 PostgreSQL）：

   ```bash
   docker compose up -d postgres
   ```

2. 啟動後端（`http://localhost:8080`）：

   ```bash
   cd backend
   cp .env.example .env
   UPLOAD_DIR=../uploads go run main.go
   ```

   `UPLOAD_DIR=../uploads` 本機後端跟 Docker 共用根目錄的 `uploads/` 圖片

3. 啟動前端（`http://localhost:5173`）：

   ```bash
   npm run dev
   ```

### 方式三：本機只開 8080（用打包後的前端）

```bash
npm run build
cd backend
WEB_DIR=../dist UPLOAD_DIR=../uploads go run main.go
```