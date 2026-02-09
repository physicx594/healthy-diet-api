# Phase 7：圖片上傳

## 這個階段在做什麼？

實作圖片上傳功能，讓管理員可以上傳商品圖片。圖片存在伺服器的 `uploads/` 目錄，透過靜態檔案路由提供存取。

---

## 重要觀念

### 1. Multipart Form Data — 檔案上傳的格式

一般的 JSON 請求無法傳送檔案。上傳檔案時，前端會用 `multipart/form-data` 格式：

```html
<form enctype="multipart/form-data">
  <input type="file" name="file" />
</form>
```

或者用 JavaScript：
```javascript
const formData = new FormData();
formData.append('file', fileInput.files[0]);
axios.post('/api/admin/upload', formData);
```

Gin 裡面用 `c.FormFile("file")` 來接收：

```go
file, err := c.FormFile("file")  // "file" 對應前端 <input name="file">
```

### 2. 檔案驗證 — 安全第一

上傳檔案是非常危險的功能，必須做好驗證：

```go
// 限制檔案大小（2MB）
if file.Size > 2*1024*1024 {
    return "檔案太大"
}

// 限制檔案類型（只允許圖片）
ext := filepath.Ext(file.Filename)  // 例如 ".jpg"
allowedExts := map[string]bool{
    ".jpg": true, ".jpeg": true,
    ".png": true, ".gif": true, ".webp": true,
}
if !allowedExts[ext] {
    return "不允許的檔案格式"
}
```

**為什麼要限制？**
- 不限制大小 → 使用者上傳 1GB 的檔案，把伺服器磁碟塞爆
- 不限制格式 → 使用者上傳 .exe 惡意程式

### 3. 唯一檔名 — 避免覆蓋

如果兩個使用者都上傳了 `photo.jpg`，後者會覆蓋前者。所以我們用 UUID 產生唯一檔名：

```go
newFilename := uuid.New().String() + ext
// 例如 "3f2504e0-4f89-11d3-9a0c-0305e82c3301.jpg"
```

### 4. 靜態檔案路由

Gin 的 `r.Static()` 可以將目錄映射到 URL：

```go
r.Static("/uploads", "./uploads")
```

效果：
- 檔案位置：`./uploads/photo.jpg`
- 存取 URL：`http://localhost:8080/uploads/photo.jpg`

### 5. 清理機制

刪除圖片時要同時做兩件事：
1. 刪除實體檔案（`os.Remove`）
2. 刪除資料庫記錄

上傳失敗時也要清理：
```go
img, err := queries.CreateUploadedImage(ctx, ...)
if err != nil {
    os.Remove(savePath)  // 資料庫存取失敗 → 刪除已上傳的檔案
    return
}
```

---

## API 端點

| Method | Path | Auth | 說明 |
|--------|------|------|------|
| POST | `/api/admin/upload` | Yes | 上傳圖片 |
| GET | `/api/admin/upload` | Yes | 圖片列表 |
| DELETE | `/api/admin/upload/:id` | Yes | 刪除圖片 |

### 上傳圖片

```bash
curl -X POST http://localhost:8080/api/admin/upload \
  -H "Authorization: <your-token>" \
  -F "file=@/path/to/photo.jpg"
```

回應：
```json
{
  "success": true,
  "imageUrl": "http://localhost:8080/uploads/3f2504e0-4f89-11d3-9a0c-0305e82c3301.jpg"
}
```

### 圖片列表

```bash
curl http://localhost:8080/api/admin/upload \
  -H "Authorization: <your-token>"
```

回應：
```json
{
  "success": true,
  "images": [
    {
      "id": "image-uuid",
      "filename": "3f2504e0.jpg",
      "url": "http://localhost:8080/uploads/3f2504e0.jpg"
    }
  ]
}
```

---

## 常見問題

**Q: 為什麼不用雲端儲存（S3、GCS）？**
A: 這是教學專案，用本地儲存最簡單。正式專案建議用雲端儲存，好處是：CDN 加速、高可用、不怕伺服器掛掉。

**Q: 如果伺服器重啟，圖片還在嗎？**
A: 在，因為圖片存在檔案系統的 `uploads/` 目錄裡。但如果用 Docker 容器，記得要掛載 volume，不然容器重建就沒了。

**Q: 為什麼不用 base64 直接存在資料庫？**
A: 圖片用 base64 編碼後會增大約 33% 的大小，存在資料庫會讓資料庫變得很大且很慢。存在檔案系統是更好的做法。
