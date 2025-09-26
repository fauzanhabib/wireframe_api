package main

import (
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type BlockedSupplier struct {
	ID               uint   `gorm:"primaryKey" json:"id"`
	SupplierName     string `json:"supplier_name"`
	SupplierCategory string `json:"supplier_category"`
	Reason           string `json:"reason"`
	Status           string `json:"status" gorm:"default:blocked"`
}

type SupplierDocument struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	SupplierID uint   `json:"supplier_id"`
	FileName   string `json:"file_name"`
	FilePath   string `json:"file_path"`
}

type SupplierHistory struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	SupplierID uint   `json:"supplier_id"`
	Action     string `json:"action"`
	Note       string `json:"note"`
}

type BlockSupplierRequest struct {
	SupplierName     string `json:"supplier_name" binding:"required"`
	SupplierCategory string `json:"supplier_category" binding:"required"`
	Reason           string `json:"reason" binding:"required"`
}

var db *gorm.DB

func main() {
	// Connect PostgreSQL
	dsn := "host=localhost user=postgres password= dbname=supplierdb port=5432 sslmode=disable"
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// Auto migrate
	db.AutoMigrate(&BlockedSupplier{}, &SupplierDocument{}, &SupplierHistory{})

	router := gin.Default()

	// 1. Block supplier
	router.POST("/suppliers/block", blockSupplier)

	// 2. Upload document
	router.POST("/suppliers/:id/documents", uploadDocument)

	// 3. Change status (unblock/block)
	router.POST("/suppliers/:id/status", changeStatus)

	// 4. Get history
	router.GET("/suppliers/:id/history", getHistory)

	router.Run(":8080")
}

func blockSupplier(c *gin.Context) {
	var req BlockSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	supplier := BlockedSupplier{
		SupplierName:     req.SupplierName,
		SupplierCategory: req.SupplierCategory,
		Reason:           req.Reason,
		Status:           "blocked",
	}
	db.Create(&supplier)

	history := SupplierHistory{
		SupplierID: supplier.ID,
		Action:     "blocked",
		Note:       req.Reason,
	}
	db.Create(&history)

	c.JSON(http.StatusOK, gin.H{"message": "Supplier has been blocked", "supplier": supplier})
}

func uploadDocument(c *gin.Context) {
	supplierID := c.Param("id")

	// File upload
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// Save file
	path := filepath.Join("uploads", file.Filename)
	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	doc := SupplierDocument{
		SupplierID: parseUint(supplierID),
		FileName:   file.Filename,
		FilePath:   path,
	}
	db.Create(&doc)

	c.JSON(http.StatusOK, gin.H{"message": "File uploaded", "document": doc})
}

func changeStatus(c *gin.Context) {
	supplierID := c.Param("id")
	var req struct {
		Status string `json:"status" binding:"required"` // blocked/unblocked
		Note   string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var supplier BlockedSupplier
	if err := db.First(&supplier, supplierID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Supplier not found"})
		return
	}

	// Update status
	supplier.Status = req.Status
	db.Save(&supplier)

	history := SupplierHistory{
		SupplierID: supplier.ID,
		Action:     req.Status,
		Note:       req.Note,
	}
	db.Create(&history)

	c.JSON(http.StatusOK, gin.H{"message": "Status updated", "supplier": supplier})
}

func getHistory(c *gin.Context) {
	supplierID := c.Param("id")
	var history []SupplierHistory
	db.Where("supplier_id = ?", supplierID).Find(&history)

	c.JSON(http.StatusOK, history)
}

func parseUint(s string) uint {
	var id uint
	fmt.Sscanf(s, "%d", &id)
	return id
}
