package handler

import (
	"net/http"
	"strconv"
	"todo-app/repository"

	"github.com/labstack/echo/v4"
)

type TodoHandler struct {
	repo *repository.TodoRepository
}

func NewTodoHandler(repo *repository.TodoRepository) *TodoHandler {
	return &TodoHandler{repo: repo}
}

func (h *TodoHandler) GetTodos(c echo.Context) error {
	todos := h.repo.GetAll()
	return c.JSON(http.StatusOK, todos)
}

func (h *TodoHandler) CreateTodo(c echo.Context) error {
	title := c.FormValue("title")
	if title == "" {
		return c.JSON(http.StatusBadRequest, "title is required")
	}
	todo := h.repo.Create(title)
	return c.JSON(http.StatusCreated, todo)
}

func (h *TodoHandler) DeleteTodo(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, "invalid id")
	}

	err = h.repo.Delete(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, "todo not found")
	}

	return c.JSON(http.StatusOK, "deleted")
}

func (h *TodoHandler) UpdateTodo(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, "invalid id")
	}

	title := c.FormValue("title")
	done := c.FormValue("done") == "true"

	todo, err := h.repo.Update(id, title, done)
	if err != nil {
		return c.JSON(http.StatusNotFound, "todo not found")
	}

	return c.JSON(http.StatusOK, todo)
}