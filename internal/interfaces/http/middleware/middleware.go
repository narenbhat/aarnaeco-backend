package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"github.com/naren/b2b-backend/internal/infrastructure/cache"
	"github.com/naren/b2b-backend/pkg/jwt"
	"github.com/naren/b2b-backend/pkg/response"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type MiddlewareManager interface {
	RequestID() gin.HandlerFunc
	Logger(log *zap.Logger) gin.HandlerFunc
	Recovery(log *zap.Logger) gin.HandlerFunc
	CORS() gin.HandlerFunc
	Auth() gin.HandlerFunc
	RBAC(permissions ...string) gin.HandlerFunc
	RateLimiter(rps int, burst int) gin.HandlerFunc
	AuditLogger(action string) gin.HandlerFunc
}

type middlewareManager struct {
	jwtGen    jwt.TokenGenerator
	userRepo  repositories.UserRepository
	cache     cache.TokenBlacklistCache
	auditRepo repositories.AuditLogRepository
}

func NewMiddlewareManager(
	jwtGen jwt.TokenGenerator,
	userRepo repositories.UserRepository,
	cache cache.TokenBlacklistCache,
	auditRepo repositories.AuditLogRepository,
) MiddlewareManager {
	return &middlewareManager{
		jwtGen:    jwtGen,
		userRepo:  userRepo,
		cache:     cache,
		auditRepo: auditRepo,
	}
}

// RequestID generates X-Request-ID and injects it into headers and context.
func (m *middlewareManager) RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = uuid.New().String()
		}
		c.Set("RequestID", reqID)
		c.Header("X-Request-ID", reqID)
		c.Next()
	}
}

// Logger logs requests using structured Zap logger.
func (m *middlewareManager) Logger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		reqID, _ := c.Get("RequestID")
		userID, _ := c.Get("UserID")

		if raw != "" {
			path = path + "?" + raw
		}

		log.Info("HTTP Request",
			zap.Any("request_id", reqID),
			zap.Any("user_id", userID),
			zap.String("endpoint", path),
			zap.String("method", method),
			zap.Int("status", status),
			zap.Duration("execution_time", latency),
		)
	}
}

// Recovery handles panic recovery and logs stack traces.
func (m *middlewareManager) Recovery(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				reqID, _ := c.Get("RequestID")
				log.Error("Panic recovered",
					zap.Any("request_id", reqID),
					zap.Any("error", err),
				)
				response.InternalServerError(c, "An unexpected error occurred")
				c.Abort()
			}
		}()
		c.Next()
	}
}

// CORS adds secure headers and enables Cross-Origin Resource Sharing.
func (m *middlewareManager) CORS() gin.HandlerFunc {
	allowedEnv := os.Getenv("ALLOWED_ORIGINS")
	if allowedEnv == "" {
		allowedEnv = "http://localhost:5173,http://localhost:3000"
	}
	originsList := strings.Split(allowedEnv, ",")
	allowedOrigins := make(map[string]bool)
	for _, o := range originsList {
		allowedOrigins[strings.TrimSpace(o)] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if !allowedOrigins[origin] {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.Header("Access-Control-Allow-Origin", origin)
		}
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-Request-ID")
		c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, X-Request-ID")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Content-Security-Policy", "default-src 'self'")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// Auth validates JWT and verifies that it is not blacklisted.
func (m *middlewareManager) Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		tokenStr := ""

		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				response.Unauthorized(c, "Invalid authorization header format")
				c.Abort()
				return
			}
			tokenStr = parts[1]
		} else {
			tokenStr = c.Query("token")
			if tokenStr == "" {
				response.Unauthorized(c, "Authorization token is required")
				c.Abort()
				return
			}
		}
		
		// Check Redis Blacklist
		blacklisted, err := m.cache.IsTokenBlacklisted(c.Request.Context(), tokenStr)
		if err != nil || blacklisted {
			response.Unauthorized(c, "Token has been revoked or is blacklisted")
			c.Abort()
			return
		}

		claims, err := m.jwtGen.ValidateToken(tokenStr)
		if err != nil {
			if errors := err.Error(); strings.Contains(errors, "expired") {
				response.Error(c, http.StatusUnauthorized, "Token expired", nil)
			} else {
				response.Unauthorized(c, "Invalid token")
			}
			c.Abort()
			return
		}

		c.Set("UserID", claims.UserID)
		c.Set("Email", claims.Email)
		c.Set("Roles", claims.Roles)
		c.Set("ZoneIDs", claims.ZoneIDs)
		c.Set("AccessToken", tokenStr)
		c.Next()
	}
}

// RBAC checks if the authenticated user has the required permissions or SUPER_ADMIN access.
func (m *middlewareManager) RBAC(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("UserID")
		if !exists {
			response.Unauthorized(c, "Unauthenticated request")
			c.Abort()
			return
		}

		userID, ok := userIDVal.(uuid.UUID)
		if !ok {
			response.Unauthorized(c, "Invalid user session")
			c.Abort()
			return
		}

		userRoles, _ := c.Get("Roles")
		rolesSlice, ok := userRoles.([]string)
		
		// SUPER_ADMIN has full access
		if ok && contains(rolesSlice, "SUPER_ADMIN") {
			c.Next()
			return
		}

		ctx := c.Request.Context()
		redisKey := fmt.Sprintf("user:%s:permissions", userID.String())

		var client *redis.Client
		if m.cache != nil {
			client = m.cache.GetRedisClient()
		}

		userPermissions := make(map[string]bool)
		cacheHit := false

		if client != nil {
			val, err := client.Get(ctx, redisKey).Result()
			if err == nil {
				var perms []string
				if json.Unmarshal([]byte(val), &perms) == nil {
					for _, p := range perms {
						userPermissions[p] = true
					}
					cacheHit = true
				}
			}
		}

		if !cacheHit {
			// Fetch complete user with roles & permissions to verify RBAC
			user, err := m.userRepo.FindByID(ctx, userID)
			if err != nil || user == nil {
				response.Unauthorized(c, "User profile not found")
				c.Abort()
				return
			}

			// Compile list of permissions the user has
			var permsList []string
			for _, role := range user.Roles {
				for _, perm := range role.Permissions {
					if !userPermissions[perm.Name] {
						userPermissions[perm.Name] = true
						permsList = append(permsList, perm.Name)
					}
				}
			}

			if client != nil {
				if permBytes, err := json.Marshal(permsList); err == nil {
					client.Set(ctx, redisKey, permBytes, 10*time.Minute)
				}
			}
		}

		// Verify if the user possesses the required permission(s)
		authorized := false
		for _, p := range permissions {
			if userPermissions[p] {
				authorized = true
				break
			}
		}

		if !authorized {
			response.Forbidden(c, "You do not have permission to access this resource")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RateLimiter implements an IP-based token-bucket rate limiter.
type rateLimiter struct {
	tokens float64
	last   time.Time
	sync.Mutex
}

var limiters sync.Map

func (m *middlewareManager) RateLimiter(rps int, burst int) gin.HandlerFunc {
	return func(c *gin.Context) {
		var limiterKey string
		if userIDVal, exists := c.Get("UserID"); exists {
			if id, ok := userIDVal.(uuid.UUID); ok {
				limiterKey = "ratelimit:user:" + id.String()
			} else if idStr, ok := userIDVal.(string); ok {
				limiterKey = "ratelimit:user:" + idStr
			}
		}
		
		if limiterKey == "" {
			ip := c.ClientIP()
			limiterKey = "ratelimit:ip:" + ip
		}

		var client *redis.Client
		if m.cache != nil {
			client = m.cache.GetRedisClient()
		}

		if client != nil {
			now := time.Now().UnixMilli()
			windowMs := int64(1000)

			pipe := client.Pipeline()
			ctx := c.Request.Context()

			pipe.ZRemRangeByScore(ctx, limiterKey, "-inf", fmt.Sprintf("%d", now-windowMs))
			countCmd := pipe.ZCard(ctx, limiterKey)
			member := fmt.Sprintf("%d-%s", now, uuid.New().String())
			pipe.ZAdd(ctx, limiterKey, redis.Z{Score: float64(now), Member: member})
			pipe.Expire(ctx, limiterKey, time.Duration(windowMs)*time.Millisecond)

			_, err := pipe.Exec(ctx)
			if err == nil {
				if countCmd.Val() >= int64(burst) {
					response.Error(c, http.StatusTooManyRequests, "Too many requests. Please try again later.", nil)
					c.Abort()
					return
				}
				c.Next()
				return
			}
		}

		val, _ := limiters.LoadOrStore(limiterKey, &rateLimiter{
			tokens: float64(burst),
			last:   time.Now(),
		})
		lim := val.(*rateLimiter)

		lim.Lock()
		defer lim.Unlock()

		now := time.Now()
		elapsed := now.Sub(lim.last)
		lim.last = now

		// Refill tokens
		lim.tokens += elapsed.Seconds() * float64(rps)
		if lim.tokens > float64(burst) {
			lim.tokens = float64(burst)
		}

		if lim.tokens < 1.0 {
			response.Error(c, http.StatusTooManyRequests, "Too many requests. Please try again later.", nil)
			c.Abort()
			return
		}

		lim.tokens -= 1.0
		c.Next()
	}
}

// AuditLogger records critical actions in the database.
func (m *middlewareManager) AuditLogger(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read body for details (we clone request reader to avoid consuming the stream)
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		c.Next()

		// Log after request completes (specifically for successful modifications)
		status := c.Writer.Status()
		if status >= 200 && status < 300 {
			var detailsMap map[string]interface{}
			_ = json.Unmarshal(bodyBytes, &detailsMap)
			if detailsMap != nil {
				delete(detailsMap, "password")
				delete(detailsMap, "old_password")
				delete(detailsMap, "new_password")
			}

			detailsJSON, _ := json.Marshal(detailsMap)

			var uID *uuid.UUID
			userIDVal, exists := c.Get("UserID")
			if exists {
				if id, ok := userIDVal.(uuid.UUID); ok {
					uID = &id
				}
			}

			audit := &entities.AuditLog{
				UserID:    uID,
				Action:    action,
				Endpoint:  c.Request.URL.Path,
				IPAddress: c.ClientIP(),
				UserAgent: c.Request.UserAgent(),
				Details:   string(detailsJSON),
			}

			// Save to DB asynchronously
			go func(log *entities.AuditLog) {
				_ = m.auditRepo.Create(context.Background(), log)
			}(audit)
		}
	}
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}
