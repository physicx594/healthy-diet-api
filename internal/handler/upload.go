package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"healthy-diet-api/internal/db/sqlc"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UploadHandler struct {
	queries   *sqlc.Queries
	uploadDir string
}

func NewUploadHandler(pool *pgxpool.Pool, uploadDir string) *UploadHandler {
	return &UploadHandler{
		queries:   sqlc.New(pool),
		uploadDir: uploadDir,
	}
}

// 允許的圖片格式
var allowedExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
}

// UploadImage 上傳圖片
func (h *UploadHandler) UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "請選擇要上傳的檔案")
		return
	}

	// 檢查檔案大小（2MB）
	if file.Size > 2*1024*1024 {
		errorResponse(c, http.StatusBadRequest, "檔案大小不能超過 2MB")
		return
	}

	// 檢查檔案類型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExts[ext] {
		errorResponse(c, http.StatusBadRequest, "只允許上傳圖片格式 (jpg, jpeg, png, gif, webp)")
		return
	}

	// 產生唯一檔名
	newFilename := uuid.New().String() + ext

	// 確保上傳目錄存在
	os.MkdirAll(h.uploadDir, 0755)

	// 儲存檔案
	savePath := filepath.Join(h.uploadDir, newFilename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		errorResponse(c, http.StatusInternalServerError, "儲存檔案失敗")
		return
	}

	// 產生 URL
	imageURL := fmt.Sprintf("http://%s/uploads/%s", c.Request.Host, newFilename)

	// 儲存記錄到資料庫
	img, err := h.queries.CreateUploadedImage(c.Request.Context(), sqlc.CreateUploadedImageParams{
		Filename: newFilename,
		Url:      imageURL,
	})
	if err != nil {
		// 如果資料庫存取失敗，刪除已上傳的檔案
		os.Remove(savePath)
		errorResponse(c, http.StatusInternalServerError, "儲存圖片記錄失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"imageUrl": img.Url,
	})
}

// ListImages 圖片列表
func (h *UploadHandler) ListImages(c *gin.Context) {
	images, err := h.queries.ListUploadedImages(c.Request.Context())
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	var items []gin.H
	for _, img := range images {
		items = append(items, gin.H{
			"id":       uuid.UUID(img.ID.Bytes).String(),
			"filename": img.Filename,
			"url":      img.Url,
		})
	}
	if items == nil {
		items = []gin.H{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"images":  items,
	})
}

// DeleteImage 刪除圖片
func (h *UploadHandler) DeleteImage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的圖片 ID")
		return
	}

	pgID := pgtype.UUID{Bytes: id, Valid: true}

	// 先查詢圖片資訊
	img, err := h.queries.GetUploadedImage(c.Request.Context(), pgID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "找不到圖片")
		return
	}

	// 刪除實體檔案
	filePath := filepath.Join(h.uploadDir, img.Filename)
	os.Remove(filePath)

	// 刪除資料庫記錄
	if err := h.queries.DeleteUploadedImage(c.Request.Context(), pgID); err != nil {
		errorResponse(c, http.StatusInternalServerError, "刪除圖片記錄失敗")
		return
	}

	successMessageResponse(c, "圖片已刪除")
}
