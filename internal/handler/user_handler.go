package handler

import (
	"log"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"ainyx.com/internal/repository"
	"ainyx.com/internal/service"
)
type Handler struct {
	repo *repository.UserRepository
	log  *zap.Logger
	val  *validator.Validate
}

func New(repo *repository.UserRepository, log *zap.Logger) *Handler {
	return &Handler{
		repo: repo,
		log:  log,
		val:  validator.New(),
	}
}

type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=2"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

type UpdateUserRequest struct {
	Name string `json:"name" validate:"min=2"`
	DOB  string `json:"dob" validate:"datetime=2006-01-02"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateUserRequest
	log.Print("body data : ", string(c.Body()))
	if err := c.BodyParser(&req); err != nil {
		return fiber.ErrBadRequest
	}

	if err := h.val.Struct(req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	user, err := h.repo.Create(c.Context(), req.Name, req.DOB)
	if err != nil {
		h.log.Error("create user failed", zap.Error(err))
		return fiber.ErrInternalServerError
	}

	return c.Status(fiber.StatusCreated).JSON(service.ToPostResponse(*user))
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	user, err := h.repo.Get(c.Context(), int32(id))
	if err != nil {
		return fiber.ErrNotFound
	}
	return c.JSON(service.ToUserResponse(user))
}

func (h *Handler) List(c *fiber.Ctx) error {
	limit := 10
	offset := 0

	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}
	if o := c.Query("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil {
			offset = v
		}
	}

	users, err := h.repo.List(c.Context(), int32(limit), int32(offset))
	if err != nil {
		h.log.Error("list users failed", zap.Error(err))
		return fiber.ErrInternalServerError
	}

	resp := make([]interface{}, 0, len(users))
	for _, u := range users {
		resp = append(resp, service.ToUserResponse(u))
	}
	return c.JSON(fiber.Map{
		"items":  resp,
		"limit":  limit,
		"offset": offset,
		"count":  len(resp),
	})
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))	
	var req UpdateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return fiber.ErrBadRequest
	}
	if req.Name == "" && req.DOB == "" {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "at least one field (name or dob) must be provided for update")
	}

	var user, Update_err = h.repo.Update(c.Context(), int32(id), repository.UpdateUserRequest(req))
	if Update_err != nil {
		h.log.Error("update user failed", zap.Error(Update_err))
		return fiber.ErrInternalServerError
	}
	return c.JSON(service.ToPostResponse(user))
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var _, err_1 = h.repo.Get(c.Context(), int32(id))
	if err_1 != nil {
		return fiber.ErrNotFound
	}

	err := h.repo.Delete(c.Context(), int32(id))
	if err != nil {
		h.log.Error("delete user failed", zap.Error(err))
		return fiber.ErrInternalServerError
	}
	return c.Status(fiber.StatusNoContent).JSON(fiber.Map{"message": "User Deleted Successfully"})
}

