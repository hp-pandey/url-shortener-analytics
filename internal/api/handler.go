package api

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hp-pandey/url-shortener-analytics/internal/cache"
	"github.com/hp-pandey/url-shortener-analytics/internal/shortener"
	"github.com/hp-pandey/url-shortener-analytics/internal/store"
)

const maxRetries = 5

type Handler struct {
	store *store.PostgresStore
	cache *cache.RedisCache
}

func NewHandler(s *store.PostgresStore, c *cache.RedisCache) *Handler {
	return &Handler{store: s, cache: c}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.POST("/shorten", h.Shorten)
	r.GET("/:code", h.Redirect)
	r.GET("/stats/:code", h.Stats)
}

type ShortenRequest struct {
	URL       string  `json:"url" binding:"required,url"`
	ExpiresIn *int    `json:"expires_in_hours"`
}

type ShortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
}

func (h *Handler) Shorten(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var expiresAt *time.Time
	if req.ExpiresIn != nil {
		t := time.Now().Add(time.Duration(*req.ExpiresIn) * time.Hour)
		expiresAt = &t
	}

	// Retry on the rare collision.
	var code string
	for i := 0; i < maxRetries; i++ {
		var err error
		code, err = shortener.Generate()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "code generation failed"})
			return
		}
		err = h.store.Save(c.Request.Context(), code, req.URL, expiresAt)
		if err == nil {
			break
		}
		if i == maxRetries-1 {
			log.Printf("shorten: exhausted retries: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create short URL"})
			return
		}
	}

	// Warm the cache immediately.
	_ = h.cache.Set(c.Request.Context(), code, req.URL, 0)

	c.JSON(http.StatusCreated, ShortenResponse{
		ShortCode: code,
		ShortURL:  c.Request.Host + "/" + code,
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")
	ctx := c.Request.Context()

	// Cache hit — fast path.
	if longURL, ok := h.cache.Get(ctx, code); ok {
		go func() {
			if err := h.store.IncrementClicks(ctx, code); err != nil {
				log.Printf("increment clicks: %v", err)
			}
		}()
		c.Redirect(http.StatusMovedPermanently, longURL)
		return
	}

	// Cache miss — query DB, then warm cache.
	u, err := h.store.FindByCode(ctx, code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup failed"})
		return
	}
	if u == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if u.ExpiresAt != nil && time.Now().After(*u.ExpiresAt) {
		c.JSON(http.StatusGone, gin.H{"error": "link expired"})
		return
	}

	_ = h.cache.Set(ctx, code, u.LongURL, 0)
	go func() {
		if err := h.store.IncrementClicks(ctx, code); err != nil {
			log.Printf("increment clicks: %v", err)
		}
	}()
	c.Redirect(http.StatusMovedPermanently, u.LongURL)
}

func (h *Handler) Stats(c *gin.Context) {
	code := c.Param("code")
	u, err := h.store.Stats(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup failed"})
		return
	}
	if u == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, u)
}
