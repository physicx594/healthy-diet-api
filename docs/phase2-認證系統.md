# Phase 2：認證系統（登入 + Token 驗證）

## 這個階段在做什麼？

實作管理員的登入功能。管理員輸入帳號密碼後，後端驗證正確就回傳一個 JWT token，之後管理員的每次請求都帶著這個 token 來證明身份。

---

## 重要觀念

### 1. JWT (JSON Web Token) — 身份證明

JWT 就像是一張「數位通行證」：

```
使用者登入 → 後端驗證密碼 → 發放 JWT → 使用者之後帶著 JWT 發請求
```

JWT 由三部分組成（用 `.` 分隔）：
- **Header**：演算法資訊（我們用 HS256）
- **Payload**：資料（例如使用者 ID、過期時間）
- **Signature**：簽名（用密鑰加密，防止竄改）

```go
// 產生 token
claims := jwt.MapClaims{
    "uid": "user-id-here",
    "exp": expiredAt,       // 過期時間（Unix 秒）
}
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
tokenStr, _ := token.SignedString(jwtSecret)
```

### 2. bcrypt — 密碼雜湊

**永遠不要用明文儲存密碼！**

bcrypt 是一種單向雜湊演算法，特點是：
- 不可逆（無法從雜湊值推回原始密碼）
- 每次雜湊結果不同（內建 salt）
- 可以調整運算強度（防暴力破解）

```go
// 雜湊密碼（存到資料庫）
hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)

// 驗證密碼（登入時比對）
err := bcrypt.CompareHashAndPassword(hash, []byte("admin123"))
// err == nil 表示密碼正確
```

### 3. Middleware — 中介層

Middleware 就是「攔截器」，在請求到達 handler 之前先執行。

```
請求進來 → CORS middleware → Auth middleware → Handler → 回應
```

我們用 Auth middleware 來自動檢查 token：
- token 有效 → 放行，把 uid 存到 context
- token 無效 → 直接回 401 Unauthorized

```go
func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")  // 注意：沒有 "Bearer " 前綴！
        uid, err := authService.ValidateToken(token)
        if err != nil {
            c.AbortWithStatusJSON(401, ...)
            return
        }
        c.Set("uid", uid)  // 把使用者 ID 傳給下游 handler
        c.Next()
    }
}
```

### 4. 前端的特殊寫法

這個專案的前端有個特別之處：`Authorization` header 放的是**原始 token**，沒有常見的 "Bearer " 前綴。

```
一般寫法：Authorization: Bearer eyJhbGciOiJIUzI1NiJ9...
這個專案：Authorization: eyJhbGciOiJIUzI1NiJ9...
```

所以後端解析 token 時不需要做 `strings.TrimPrefix(token, "Bearer ")`。

### 5. Seed — 種子資料

`cmd/seed/main.go` 是一個獨立的小程式，專門用來建立初始資料（管理員帳號）。

```bash
make seed  # 建立預設管理員 admin@example.com / admin123
```

---

## 程式架構

```
internal/
├── service/auth.go      → JWT 和 bcrypt 的商業邏輯
├── handler/auth.go      → HTTP 端點（SignIn、CheckUser）
├── handler/response.go  → 共用的回應格式 helper
├── middleware/auth.go   → JWT 驗證中介層
├── middleware/cors.go   → 跨域請求處理
├── middleware/logger.go → 請求日誌
├── middleware/session.go → 匿名購物車 session
└── router/router.go    → 路由註冊
```

### 為什麼要分 service 和 handler？

- **Handler**：只負責「接收 HTTP 請求」和「回傳 HTTP 回應」
- **Service**：負責「商業邏輯」（密碼驗證、token 產生等）

好處是：如果未來要從 Gin 換成其他框架，只需要改 handler，service 不用動。

---

## API 端點

### POST /admin/signin — 登入

```bash
curl -X POST http://localhost:8080/admin/signin \
  -H "Content-Type: application/json" \
  -d '{"username":"admin@example.com","password":"admin123"}'
```

回應：
```json
{
  "success": true,
  "token": "eyJhbGciOiJIUzI1NiJ9...",
  "expired": 1707523200
}
```

### POST /api/user/check — 驗證 token

```bash
curl -X POST http://localhost:8080/api/user/check \
  -H "Authorization: <your-token>"
```

回應：
```json
{
  "success": true
}
```

---

## 常見問題

**Q: JWT 過期了怎麼辦？**
A: 目前設定 24 小時過期。過期後前端會收到 401 回應，需要重新登入。

**Q: 為什麼不用 session-based 認證？**
A: JWT 是 stateless（無狀態）的，後端不用額外儲存 session 資料。適合 API 服務。

**Q: CORS 是什麼？**
A: 瀏覽器的安全機制。前端（localhost:5173）和後端（localhost:8080）是不同的 origin，瀏覽器預設會阻擋跨域請求。CORS middleware 告訴瀏覽器「這個 origin 是允許的」。
