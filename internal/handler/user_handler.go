package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/example/user-dob-api/internal/models"
	"github.com/example/user-dob-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type UserHandler struct {
	service  *service.UserService
	validate *validator.Validate
	logger   *zap.Logger
}

func NewUserHandler(service *service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: validator.New(),
		logger:   logger,
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.UserRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "name is required and dob must use YYYY-MM-DD")
	}

	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user created", zap.Int32("user_id", user.ID))
	return c.Status(fiber.StatusCreated).JSON(user)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "id must be a positive integer")
	}

	user, err := h.service.GetUser(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(user)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "id must be a positive integer")
	}

	var req models.UserRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "name is required and dob must use YYYY-MM-DD")
	}

	user, err := h.service.UpdateUser(c.Context(), id, req)
	if err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user updated", zap.Int32("user_id", user.ID))
	return c.JSON(user)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "id must be a positive integer")
	}

	if err := h.service.DeleteUser(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user deleted", zap.Int32("user_id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	page := int32(c.QueryInt("page", 1))
	limit := int32(c.QueryInt("limit", 20))

	users, err := h.service.ListUsers(c.Context(), page, limit)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(users)
}

func (h *UserHandler) handleError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidDOB), errors.Is(err, service.ErrFutureDOB):
		return jsonError(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, pgx.ErrNoRows):
		return jsonError(c, fiber.StatusNotFound, "user not found")
	default:
		h.logger.Error("request failed", zap.Error(err))
		return jsonError(c, fiber.StatusInternalServerError, "internal server error")
	}
}

func parseID(c *fiber.Ctx) (int32, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("invalid id")
	}
	return int32(id), nil
}

func jsonError(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(models.ErrorResponse{Error: message})
}
