package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/idempotency"
	"go.uber.org/zap"
)

var notificationKeySyntax = regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`)

// Notification sends reject unsupported keys instead of silently changing their
// identity. Keep legacy extraction behavior for unrelated application endpoints.
func notificationOperationKey(c *fiber.Ctx) (string, bool) {
	key, valid := "", true
	c.Request().Header.VisitAll(func(name, value []byte) {
		if !strings.EqualFold(string(name), "Idempotency-Key") && !strings.EqualFold(string(name), "X-Idempotency-Key") {
			return
		}
		candidate := string(value)
		if !notificationKeySyntax.MatchString(candidate) || key != "" && key != candidate {
			valid = false
		}
		key = candidate
	})
	return key, valid
}

type notificationOperation struct {
	store                      *idempotency.Store
	appID, key, hash, endpoint string
	logger                     *zap.Logger
}

func beginNotificationOperation(c *fiber.Ctx, store *idempotency.Store, appID, endpoint string, request interface{}, logger *zap.Logger) (*notificationOperation, bool, error) {
	key, valid := notificationOperationKey(c)
	if !valid {
		return nil, true, c.Status(400).JSON(fiber.Map{"error": "Idempotency key must contain 1–256 letters, digits, underscores or hyphens; both headers must agree"})
	}
	if key == "" {
		return nil, false, nil
	}
	if store == nil {
		return nil, true, c.Status(503).JSON(fiber.Map{"error": "Idempotency storage unavailable; notification not started"})
	}
	environment, _ := c.Locals("environment_id").(string)
	if environment == "" {
		environment = "default"
	}
	payload, err := json.Marshal(struct {
		Version     string      `json:"version"`
		AppID       string      `json:"app_id"`
		Environment string      `json:"environment_id"`
		Endpoint    string      `json:"endpoint"`
		Request     interface{} `json:"request"`
	}{"notification-v2", appID, environment, endpoint, request})
	if err != nil {
		return nil, true, c.Status(400).JSON(fiber.Map{"error": "Invalid notification request"})
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	claimCtx, cancel := context.WithTimeout(c.UserContext(), 5*time.Second)
	cached, claimed, err := store.BeginOperation(claimCtx, appID, key, hash)
	cancel()
	if err != nil {
		logger.Warn("Notification idempotency claim unavailable", zap.String("app_id", appID), zap.String("endpoint", endpoint))
		return nil, true, c.Status(503).JSON(fiber.Map{"error": "Idempotency claim unavailable; notification not started"})
	}
	if !claimed {
		if cached == nil || cached.RequestHash == "" || cached.RequestHash != hash {
			return nil, true, c.Status(409).JSON(fiber.Map{"error": "This key belongs to an earlier request; check its outcome before retrying", "retryable": false})
		}
		if cached.Status < 100 || cached.Status > 599 || !json.Valid(cached.Body) {
			return nil, true, c.Status(503).JSON(fiber.Map{"error": "Notification receipt unavailable; reconcile before retrying", "retryable": false})
		}
		return nil, true, c.Status(cached.Status).Type("json").Send(cached.Body)
	}
	return &notificationOperation{store: store, appID: appID, key: key, hash: hash, endpoint: endpoint, logger: logger}, false, nil
}

// Defer directly from the handler. A panic, failed response serialization or
// server error leaves the nonexpiring claim, since side effects may have begun.
func (op *notificationOperation) finish(c *fiber.Ctx, returnedErr *error) {
	if interrupted := recover(); interrupted != nil {
		panic(interrupted)
	}
	if *returnedErr != nil || c.Response().StatusCode() >= 500 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.UserContext()), 5*time.Second)
	defer cancel()
	body := append([]byte(nil), c.Response().Body()...)
	if err := op.store.CompleteOperation(ctx, op.appID, op.key, op.hash, c.Response().StatusCode(), body); err != nil {
		op.logger.Error("Notification receipt incomplete; pending claim blocks replay", zap.String("app_id", op.appID), zap.String("endpoint", op.endpoint))
	}
}
