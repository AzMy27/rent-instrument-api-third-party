package middleware

import (
	"errors"
	"fmt"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"

	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

func LogrusLogger(log *logrus.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			if err != nil {
				c.Error(err)
			}
			log.WithFields(logrus.Fields{
				"method":  c.Request().Method,
				"uri":     c.Request().RequestURI,
				"status":  c.Response().Status,
				"latency": time.Since(start).String(),
			}).Info("incoming request")
			return nil
		}
	}
}

func AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := strings.TrimSpace(c.Request().Header.Get("Authorization"))
		if authHeader == "" {
			return model.ErrUnauthorized
		}
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			authHeader = strings.TrimSpace(authHeader[7:])
		}
		if authHeader == "" {
			return model.ErrUnauthorized
		}

		token, err := jwt.Parse(authHeader, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, model.ErrUnauthorized
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})
		if err != nil || !token.Valid {
			return model.ErrUnauthorized
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return model.ErrUnauthorized
		}
		uidFloat, ok := claims["user_id"].(float64)
		if !ok || int(uidFloat) <= 0 {
			return model.ErrUnauthorized
		}

		c.Set("user_id", uint(uidFloat))
		role, _ := claims["role"].(string)
		c.Set("role", role)

		return next(c)
	}
}

func AdminOnly(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		role, ok := c.Get("role").(string)
		if !ok || role != "admin" {
			return model.ErrForbidden
		}
		return next(c)
	}
}

func NewHTTPErrorHandler(logger *logrus.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		status := http.StatusInternalServerError
		msg := "internal server error"

		var echoErr *echo.HTTPError
		switch {
		case errors.Is(err, model.ErrInvalidInput),
			errors.Is(err, model.ErrInsufficientStock),
			errors.Is(err, model.ErrInsufficientDeposit),
			errors.Is(err, model.ErrAlreadyReturn),
			errors.Is(err, model.ErrTopupAlreadyPaid),
			errors.Is(err, model.ErrPaymentAlreadyPaid),
			errors.Is(err, model.ErrInvalidCondition):
			status = http.StatusBadRequest
			msg = err.Error()
		case errors.Is(err, model.ErrInvalidCredential), 
			errors.Is(err, model.ErrUnauthorized):
			status = http.StatusUnauthorized
			msg = err.Error()
		case errors.Is(err, model.ErrForbidden):
			status = http.StatusForbidden
			msg = err.Error()
		case errors.Is(err, model.ErrNotFound):
			status = http.StatusNotFound
			msg = err.Error()
		case errors.Is(err, model.ErrEmailExists):
			status = http.StatusConflict
			msg = err.Error()		
		case errors.As(err, &echoErr):
			status = echoErr.Code
			msg = fmt.Sprint(echoErr.Message)
		default:
			logger.WithFields(logrus.Fields{
				"method": c.Request().Method,
				"uri":    c.Request().RequestURI,
				"error":  err,
			}).Error("internal server error")
		}

		_ = c.JSON(status, httpmodel.ErrorResponse{Message: msg})
	}
}