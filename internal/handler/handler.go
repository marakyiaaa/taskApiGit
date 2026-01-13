package handler

import (
	"strconv"
	"time"

	"github-repo-tracker/internal/service"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	Service *service.RepoService
}

func NewHandler(s *service.RepoService) *Handler {
	return &Handler{Service: s}
}

type RegisterRequest struct {
	Owner string `json:"owner"`
	Name  string `json:"name"`
}

func (h *Handler) RegisterRepo(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Owner == "" || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Owner and Name are required"})
	}

	repo, err := h.Service.Register(c.Context(), req.Owner, req.Name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.Service.Kafka.SendEvent(c.Context(), repo.ID, "repo_registered", nil)

	return c.Status(fiber.StatusCreated).JSON(repo)
}

func (h *Handler) ListRepos(c *fiber.Ctx) error {
	repos, err := h.Service.List()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(repos)
}

func (h *Handler) SyncRepo(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	if err := h.Service.Sync(c.Context(), uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "Sync started"})
}

func (h *Handler) GetIssues(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	filter := service.IssueFilter{
		State: c.Query("state"),
		Label: c.Query("label"),
	}

	if startStr := c.Query("from"); startStr != "" {
		if t, err := time.Parse(time.RFC3339, startStr); err == nil {
			filter.StartDate = &t
		}
	}
	if endStr := c.Query("to"); endStr != "" {
		if t, err := time.Parse(time.RFC3339, endStr); err == nil {
			filter.EndDate = &t
		}
	}

	issues, err := h.Service.GetIssues(uint(id), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(issues)
}
