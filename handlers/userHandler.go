package handlers

import (
	"filter-pagination-statistic/responses"
	"filter-pagination-statistic/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	search := c.Query("search", "")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}

	users, total, err := services.GetUsers(page, limit, search)
	if err != nil {
		return responses.Error(c, 500, "failed to fetch users")
	}

	return responses.Success(c, fiber.Map{
		"items": users,
		"meta": fiber.Map{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func GetUserStats(c *fiber.Ctx) error {
	stats, err := services.GetUserStats()
	if err != nil {
		return responses.Error(c, 500, "failed to get stats")
	}
	return responses.Success(c, stats)
}
