package controllers

import (
	"strconv"
	"technical-test-backend/database"
	"technical-test-backend/models"

	"github.com/gofiber/fiber/v2"
)

// Suppliers
func GetSuppliers(c *fiber.Ctx) error {
	var suppliers []models.Supplier
	database.DB.Find(&suppliers)
	return c.JSON(suppliers)
}

func CreateSupplier(c *fiber.Ctx) error {
	var supplier models.Supplier
	if err := c.BodyParser(&supplier); err != nil {
		return err
	}
	database.DB.Create(&supplier)
	return c.JSON(supplier)
}

func UpdateSupplier(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var supplier models.Supplier
	if err := database.DB.First(&supplier, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Supplier not found"})
	}
	if err := c.BodyParser(&supplier); err != nil {
		return err
	}
	database.DB.Save(&supplier)
	return c.JSON(supplier)
}

func DeleteSupplier(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	database.DB.Delete(&models.Supplier{}, id)
	return c.JSON(fiber.Map{"message": "Supplier deleted"})
}

// Items
func GetItems(c *fiber.Ctx) error {
	var items []models.Item
	database.DB.Find(&items)
	return c.JSON(items)
}

func CreateItem(c *fiber.Ctx) error {
	var item models.Item
	if err := c.BodyParser(&item); err != nil {
		return err
	}
	database.DB.Create(&item)
	return c.JSON(item)
}

func UpdateItem(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var item models.Item
	if err := database.DB.First(&item, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Item not found"})
	}
	if err := c.BodyParser(&item); err != nil {
		return err
	}
	database.DB.Save(&item)
	return c.JSON(item)
}

func DeleteItem(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	database.DB.Delete(&models.Item{}, id)
	return c.JSON(fiber.Map{"message": "Item deleted"})
}
