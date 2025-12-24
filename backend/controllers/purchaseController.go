package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"technical-test-backend/database"
	"technical-test-backend/models"
	"time"

	"github.com/gofiber/fiber/v2"
)

type PurchaseRequest struct {
	SupplierID uint `json:"supplier_id"`
	Items      []struct {
		ItemID uint `json:"item_id"`
		Qty    int  `json:"qty"`
	} `json:"items"`
}

func CreatePurchase(c *fiber.Ctx) error {
	// Parse Request
	var req PurchaseRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	// Get User ID from Token
	userToken := c.Locals("user_id").(float64)
	userID := uint(userToken)

	// Start Transaction
	tx := database.DB.Begin()

	// Defer Rollback in case of panic
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if tx.Error != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}

	// Create Header
	purchasing := models.Purchasing{
		SupplierID: req.SupplierID,
		UserID:     userID,
		Date:       time.Now(),
	}

	if err := tx.Create(&purchasing).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create purchasing header"})
	}

	var grandTotal float64

	// Process Items
	for _, reqItem := range req.Items {
		var item models.Item
		// Lock the item row for update to prevent race conditions
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&item, reqItem.ItemID).Error; err != nil {
			tx.Rollback()
			return c.Status(404).JSON(fiber.Map{"error": fmt.Sprintf("Item %d not found", reqItem.ItemID)})
		}

		if item.Stock < reqItem.Qty {
			tx.Rollback()
			return c.Status(400).JSON(fiber.Map{"error": fmt.Sprintf("Insufficient stock for item %s", item.Name)})
		}

		// Calculate SubTotal
		subTotal := item.Price * float64(reqItem.Qty)
		grandTotal += subTotal

		// Create Detail
		detail := models.PurchasingDetail{
			PurchasingID: purchasing.ID,
			ItemID:       item.ID,
			Qty:          reqItem.Qty,
			SubTotal:     subTotal,
		}

		if err := tx.Create(&detail).Error; err != nil {
			tx.Rollback()
			return c.Status(500).JSON(fiber.Map{"error": "Failed to create purchasing detail"})
		}

		// Deduct Stock
		item.Stock -= reqItem.Qty
		if err := tx.Save(&item).Error; err != nil {
			tx.Rollback()
			return c.Status(500).JSON(fiber.Map{"error": "Failed to update stock"})
		}
	}

	// Update GrandTotal
	purchasing.GrandTotal = grandTotal
	if err := tx.Save(&purchasing).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update grand total"})
	}

	// Commit Transaction
	if err := tx.Commit().Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Transaction commit failed"})
	}

	var enriched models.Purchasing
	database.DB.Preload("Supplier").Preload("User").Preload("Details").Preload("Details.Item").First(&enriched, purchasing.ID)
	go sendWebhook(enriched)

	return c.JSON(purchasing)
}

func sendWebhook(data models.Purchasing) {
	webhookURL := os.Getenv("WEBHOOK_URL")
	if webhookURL == "" {
		return
	}

	payload, _ := json.Marshal(data)
	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		fmt.Println("Webhook failed:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Webhook sent, status:", resp.Status)
}

func GetPurchases(c *fiber.Ctx) error {
	var purchases []models.Purchasing
	database.DB.Preload("Supplier").Preload("User").Preload("Details").Preload("Details.Item").Find(&purchases)
	return c.JSON(purchases)
}
