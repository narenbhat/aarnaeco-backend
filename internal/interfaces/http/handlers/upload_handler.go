package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/pkg/response"
)

// UploadFile handles multipart form uploads under key 'file'
func UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "No file provided under key 'file'", nil)
		return
	}

	// Create uploads directory if it does not exist
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		response.InternalServerError(c, "Failed to create uploads directory")
		return
	}

	// Generate a unique filename using timestamp and UUID
	ext := filepath.Ext(file.Filename)
	uniqueFilename := fmt.Sprintf("%d-%s%s", time.Now().Unix(), uuid.New().String(), ext)
	filePath := filepath.Join(uploadDir, uniqueFilename)

	// Save the file to disk
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		response.InternalServerError(c, "Failed to save file: "+err.Error())
		return
	}

	// Construct public URL
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	publicURL := fmt.Sprintf("%s://%s/uploads/%s", scheme, c.Request.Host, uniqueFilename)

	response.Success(c, http.StatusOK, "File uploaded successfully", gin.H{
		"url": publicURL,
	})
}
