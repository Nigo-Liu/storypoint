# Story Point Estimation System

一個基於 Golang + Gin 的 Scrum Story Point 估算系統，採用 Clean Architecture 架構設計。

## 功能特色

- 🔐 使用者認證系統（預設管理員帳號：admin/admin）
- 👥 使用者管理（建立、編輯、刪除用戶）
- 📊 Story Point 估算功能
- 🗳️ 投票系統（1, 2, 3, 5, 8, 13 點）
- 📈 即時狀態顯示（線上/離線/已投票）
- 🎯 權限控制（只有擁有者可以結算）
- 📱 響應式網頁設計

## 技術架構

- **後端**: Golang + Gin Framework
- **資料庫**: SQLite
- **前端**: HTML + CSS + JavaScript + Bootstrap 5
- **架構**: Clean Architecture
- **認證**: JWT Token

## 專案結構

```
storypoint/
├── cmd/server/          # 主程式入口
├── internal/
│   ├── domain/          # 領域模型
│   ├── usecase/         # 業務邏輯
│   ├── infrastructure/  # 基礎設施層
│   └── interfaces/      # 介面層（HTTP handlers）
├── pkg/
│   ├── database/        # 資料庫相關
│   └── auth/           # 認證相關
├── web/
│   ├── templates/       # HTML 模板
│   └── static/         # 靜態資源
└── data/               # 資料庫檔案
```

## 安裝與執行

1. 確保已安裝 Go 1.21 或更高版本

2. 下載依賴套件：
```bash
go mod tidy
```

3. 執行程式：
```bash
go run cmd/server/main.go
```

4. 開啟瀏覽器訪問：http://localhost:8080

## 預設帳號

- **管理員帳號**: admin
- **密碼**: admin

## API 端點

### 認證
- `POST /api/login` - 登入
- `POST /api/logout` - 登出
- `GET /api/me` - 取得當前用戶資訊

### 用戶管理
- `GET /api/users` - 取得所有用戶
- `POST /api/users` - 建立新用戶
- `GET /api/users/:id` - 取得特定用戶
- `PUT /api/users/:id` - 更新用戶
- `DELETE /api/users/:id` - 刪除用戶

### 估算管理
- `GET /api/estimations` - 取得所有估算
- `POST /api/estimations` - 建立新估算
- `GET /api/estimations/:id` - 取得特定估算
- `GET /api/estimations/:id/votes` - 取得估算投票
- `POST /api/estimations/:id/vote` - 投票
- `POST /api/estimations/:id/unvote` - 取消投票
- `POST /api/estimations/:id/finish` - 結算估算
- `GET /api/estimations/:id/results` - 取得估算結果

## 使用說明

1. **登入系統**：使用預設管理員帳號登入
2. **建立用戶**：在用戶管理頁面建立新的開發者帳號
3. **建立估算**：在估算頁面建立新的 Story Point 估算任務
4. **投票**：進入估算詳情頁面進行投票
5. **結算**：只有估算擁有者可以結算結果

## 開發職稱選項

- UI/UX
- 前端
- 後端
- DevOps / Infra
- 其他

## Story Point 選項

- 1, 2, 3, 5, 8, 13

## 環境變數

- `PORT`: 服務器端口（預設：8080）

## 授權

MIT License
