package main

import (
	"net/http"
	"strconv"

	"github.com/knadh/listmonk/internal/auth"
	"github.com/labstack/echo/v4"
)

// GetFeatureFlags returns the feature flag values for the current user.
func (a *App) GetFeatureFlags(c echo.Context) error {
	// Get the current user from the context.
	targetingKey := "anonymous"
	if user, ok := c.Get(auth.UserHTTPCtxKey).(auth.User); ok {
		// Use the user ID as the targeting key for consistent flag evaluation.
		targetingKey = strconv.Itoa(user.ID)
	}

	// Get the feature flag values.
	flags := a.featureFlags.GetFlagValues(c.Request().Context(), targetingKey)

	return c.JSON(http.StatusOK, okResp{flags})
}
