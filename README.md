# Golang TCP/IP 連線專案

這是一個使用 Go 語言實作的 TCP/IP 連線專案，包含 Server 和 Client 兩個部分，支援 AES-256 加密通訊。

## 專案結構

```
golangTCP/
├── server/              # 伺服器端目錄
│   ├── main.go         # 主程式入口
│   ├── config/         # 配置管理 package
│   │   └── config.go
│   ├── crypto/         # 解密功能 package
│   │   └── crypto.go
│   ├── network/        # 網路處理 package
│   │   └── network.go
│   ├── config.cfg      # 配置檔
│   └── go.mod
├── client/              # 客戶端目錄
│   ├── main.go         # 主程式入口
│   ├── config/         # 配置管理 package
│   │   └── config.go
│   ├── crypto/         # 加密功能 package
│   │   └── crypto.go
│   ├── network/        # 網路處理 package
│   │   └── network.go
│   ├── config.cfg      # 配置檔
│   └── go.mod
├── .gitignore
└── README.md           # 專案說明文件
```

## 配置檔說明

### Server 配置 (server/config.cfg)
```json
{
  "encryption_key": "12345678901234567890123456789012"
}
```

### Client 配置 (client/config.cfg)
```json
{
  "server_ip": "127.0.0.1",
  "server_port": "8888",
  "encryption_key": "12345678901234567890123456789012"
}
```

**重要提醒：** 
- Server 和 Client 的 `encryption_key` 必須完全相同
- 金鑰必須是32位元（32個字元）以使用 AES-256 加密
- 在正式環境中請更換為隨機生成的強金鑰

## 使用方式

### 1. 啟動伺服器

進入 server 目錄並執行：

```bash
cd server
go run main.go
```

伺服器將會在 8888 埠監聽客戶端連線。

### 2. 啟動客戶端

在另一個終端機，進入 client 目錄並執行：

```bash
cd client
go run main.go
```

客戶端會自動讀取 `config.cfg` 檔案並連線到指定的伺服器。

### 3. 測試通訊

- 在客戶端終端機輸入訊息，按下 Enter 發送
- 訊息會被 AES-256 加密後傳送到伺服器
- 伺服器解密並顯示收到的訊息，同時回傳確認訊息
- 客戶端會顯示伺服器的回應
- 輸入 `quit` 可以離開客戶端

## 功能特點

- ✅ TCP/IP 通訊協定
- ✅ AES-256 GCM 模式加密
- ✅ JSON 格式配置檔
- ✅ 支援多客戶端同時連線（Server端使用 goroutine）
- ✅ 即時雙向訊息傳輸
- ✅ 帶時間戳記的訊息回應
- ✅ 優雅的連線關閉處理
- ✅ 模組化設計，獨立 package 架構

## 技術架構

### Package 職責劃分

**config package** - 配置管理
- `Config` 結構體：定義配置資料結構
- `Load()` 函數：讀取並解析 JSON 配置檔案

**crypto package** - 加解密功能
- Server: `Decrypt()` - AES-256 GCM 解密
- Client: `Encrypt()` - AES-256 GCM 加密
- 每次加密使用隨機 Nonce，提高安全性
- Base64 編碼便於 TCP 傳輸

**network package** - 網路傳輸
- Server: `HandleClient()` - 處理客戶端連線和訊息
- Client: `ReceiveMessages()` - 接收伺服器回應

**main package** - 程式入口
- 協調各個 package 的功能
- 控制主流程和錯誤處理

## 編譯

如需編譯成執行檔：

```bash
# Server
cd server
go build -o server.exe main.go

# Client
cd client
go build -o client.exe main.go
```

## 系統需求

- Go 1.21 或更高版本
- Windows / Linux / macOS

## 注意事項

- Client 的 `config.cfg` 檔案位於 `client/` 目錄下
- Server 的 `config.cfg` 檔案位於 `server/` 目錄下
- 請先啟動 Server，再啟動 Client
- 確認防火牆允許指定埠的連線
- Server 和 Client 各自擁有獨立的 Go 模組，方便維護和部署
- 所有傳輸的訊息都經過 AES-256 加密，確保通訊安全

## 安全性

- 使用 AES-256 加密標準
- GCM 模式提供認證加密（AEAD），確保訊息完整性
- 每次加密使用不同的隨機 Nonce
- 建議在生產環境中：
  - 使用環境變數或密鑰管理服務存儲加密金鑰
  - 定期更換加密金鑰
  - 使用 TLS/SSL 提供額外的傳輸層安全性

## License

MIT License
