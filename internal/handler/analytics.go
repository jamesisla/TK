package handler

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/jamesisla/TK/internal/model"
	"github.com/jamesisla/TK/internal/store"
)

type AnalyticsHandler struct {
	vStore *store.VisitStore
	pStore *store.Store
}

func NewAnalyticsHandler(vStore *store.VisitStore, pStore *store.Store) *AnalyticsHandler {
	return &AnalyticsHandler{
		vStore: vStore,
		pStore: pStore,
	}
}

// Track records a visitor pageview or session
func (h *AnalyticsHandler) Track(c *fiber.Ctx) error {
	var req model.TrackVisitRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid payload"})
	}

	clientIP := c.IP()
	if xff := c.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		clientIP = strings.TrimSpace(parts[0])
	}

	ua := c.Get("User-Agent")
	device := "Desktop"
	if strings.Contains(strings.ToLower(ua), "mobi") || strings.Contains(strings.ToLower(ua), "android") || strings.Contains(strings.ToLower(ua), "iphone") {
		device = "Mobile"
	} else if strings.Contains(strings.ToLower(ua), "ipad") || strings.Contains(strings.ToLower(ua), "tablet") {
		device = "Tablet"
	}
	if req.DeviceType != "" {
		device = req.DeviceType
	}

	browser := "Chrome"
	if strings.Contains(ua, "Safari") && !strings.Contains(ua, "Chrome") {
		browser = "Safari"
	} else if strings.Contains(ua, "Firefox") {
		browser = "Firefox"
	} else if strings.Contains(ua, "Edge") || strings.Contains(ua, "Edg") {
		browser = "Edge"
	}
	if req.Browser != "" {
		browser = req.Browser
	}

	os := "Linux"
	if strings.Contains(ua, "Windows") {
		os = "Windows"
	} else if strings.Contains(ua, "Macintosh") || strings.Contains(ua, "Mac OS") {
		os = "macOS"
	} else if strings.Contains(ua, "Android") {
		os = "Android"
	} else if strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad") {
		os = "iOS"
	}
	if req.OS != "" {
		os = req.OS
	}

	refDomain := "Directo / URL"
	ref := req.Referrer
	if ref != "" {
		lower := strings.ToLower(ref)
		if strings.Contains(lower, "instagram") {
			refDomain = "Instagram"
		} else if strings.Contains(lower, "whatsapp") {
			refDomain = "WhatsApp"
		} else if strings.Contains(lower, "facebook") {
			refDomain = "Facebook"
		} else if strings.Contains(lower, "google") {
			refDomain = "Google Search"
		} else if strings.Contains(lower, "tiktok") {
			refDomain = "TikTok"
		} else {
			refDomain = "Referido Web"
		}
	}

	v := model.Visit{
		VisitorID:      req.VisitorID,
		SessionID:      req.SessionID,
		IP:             clientIP,
		Path:           req.Path,
		PageTitle:      req.PageTitle,
		Referrer:       req.Referrer,
		ReferrerDomain: refDomain,
		DeviceType:     device,
		Browser:        browser,
		OS:             os,
		City:           "Santiago",
		Country:        "Chile",
		DurationSec:    req.DurationSec,
		CreatedAt:      time.Now(),
	}

	h.vStore.Record(v)

	return c.JSON(fiber.Map{
		"success": true,
		"status":  "recorded",
	})
}

// GetSummary returns aggregated analytics and barter trends
func (h *AnalyticsHandler) GetSummary(c *fiber.Ctx) error {
	summary := h.vStore.GetSummary(h.pStore)
	return c.JSON(fiber.Map{
		"success": true,
		"data":    summary,
	})
}

// GetVisits returns paginated visit logs
func (h *AnalyticsHandler) GetVisits(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 50)
	visits := h.vStore.GetAll(limit)
	return c.JSON(fiber.Map{
		"success": true,
		"count":   len(visits),
		"data":    visits,
	})
}

// Purge deletes analytics history
func (h *AnalyticsHandler) Purge(c *fiber.Ctx) error {
	if err := h.vStore.Purge(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Historial de analítica vaciado.",
	})
}
