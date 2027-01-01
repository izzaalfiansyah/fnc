package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"time"
	"uuid"

	"fnc/internal/core/logger"

	"github.com/gin-gonic/gin"
)

func LogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		requestID := c.Request.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewV4().String()
		}

		c.Set("requestID", requestID)

		method := c.Request.Method
		path := c.Request.URL.Path
		host := c.Request.Host

		ctxLog := logger.Logger.With(
			"requestID", requestID,
		)

		params := map[string]any{}
		query := map[string]any{}

		for _, param := range c.Params {
			params[param.Key] = param.Value
		}

		for key, values := range c.Request.URL.Query() {
			query[key] = values
		}

		body, err := io.ReadAll(c.Request.Body)

		if err == nil {
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		}

		var bodyJSON map[string]any
		if err := json.Unmarshal(body, &bodyJSON); err != nil {
			// do nothing
		}

		ctxLog.Info("Request started",
			"path", path,
			"method", method,
			"host", host,
			"params", params,
			"queries", query,
			"body", bodyJSON,
		)

		c.Next()

		duration := time.Since(start)

		ctxLog.Info("Request completed",
			"status", c.Writer.Status(),
			"duration", fmt.Sprintf("%dms", duration.Milliseconds()),
		)
	}
}
