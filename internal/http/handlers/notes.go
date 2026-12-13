package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"example.com/pz12-swagger/internal/core"
	"example.com/pz12-swagger/internal/core/service"
)

type Handler struct {
	service *service.NoteService
}

func NewHandler(noteService *service.NoteService) *Handler {
	return &Handler{service: noteService}
}

// CreateNote godoc
// @Summary Создать заметку
// @Description Заголовок после удаления пробелов по краям должен содержать от 1 до 200 символов Unicode. Содержимое можно оставить пустым. Неизвестные поля отклоняются; максимальное тело запроса - 1 МиБ.
// @Tags notes
// @ID createNote
// @Accept json
// @Produce json
// @Param input body core.NoteCreate true "Новая заметка"
// @Success 201 {object} core.Note
// @Header 201 {string} Location "Адрес созданной заметки"
// @Failure 400 {object} core.ErrorResponse "Неверный JSON или заголовок"
// @Failure 415 {object} core.ErrorResponse "Требуется application/json"
// @Failure 500 {object} core.ErrorResponse
// @Router /notes [post]
func (h *Handler) CreateNote(w http.ResponseWriter, r *http.Request) {
	var input core.NoteCreate

	if !readJSON(w, r, &input) {
		return
	}

	ctx, cancel := requestContext(r)
	defer cancel()

	note, err := h.service.Create(ctx, input.Title, input.Content)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set(
		"Location",
		"/api/v1/notes/"+strconv.FormatInt(note.ID, 10),
	)
	writeJSON(w, http.StatusCreated, note)
}

// ListNotes godoc
// @Summary Список заметок
// @Description Возвращает заметки по возрастанию ID. Пустая коллекция представлена массивом []. Фильтрация и пагинация не предусмотрены.
// @Tags notes
// @ID listNotes
// @Produce json
// @Success 200 {array} core.Note
// @Failure 500 {object} core.ErrorResponse
// @Router /notes [get]
func (h *Handler) ListNotes(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := requestContext(r)
	defer cancel()

	notes, err := h.service.List(ctx)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, notes)
}

// GetNote godoc
// @Summary Получить заметку по ID
// @Tags notes
// @ID getNote
// @Produce json
// @Param id path int64 true "Положительный ID заметки" minimum(1)
// @Success 200 {object} core.Note
// @Failure 400 {object} core.ErrorResponse "Некорректный ID"
// @Failure 404 {object} core.ErrorResponse "Заметка не найдена"
// @Failure 500 {object} core.ErrorResponse
// @Router /notes/{id} [get]
func (h *Handler) GetNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}

	ctx, cancel := requestContext(r)
	defer cancel()

	note, err := h.service.ByID(ctx, id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, note)
}

// UpdateNote godoc
// @Summary Частично обновить заметку
// @Description Отсутствующие и null-поля сохраняют прежние значения. Нужно хотя бы одно ненулевое поле. Пустой content очищает содержимое; пустой title запрещён. createdAt сохраняется, updatedAt назначается сервером.
// @Tags notes
// @ID updateNote
// @Accept json
// @Produce json
// @Param id path int64 true "Положительный ID заметки" minimum(1)
// @Param input body core.NoteUpdate true "Изменяемые поля заметки"
// @Success 200 {object} core.Note
// @Failure 400 {object} core.ErrorResponse "Некорректный ID, JSON или поля обновления"
// @Failure 404 {object} core.ErrorResponse "Заметка не найдена"
// @Failure 415 {object} core.ErrorResponse "Требуется application/json"
// @Failure 500 {object} core.ErrorResponse
// @Router /notes/{id} [patch]
func (h *Handler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}

	var input core.NoteUpdate
	if !readJSON(w, r, &input) {
		return
	}

	ctx, cancel := requestContext(r)
	defer cancel()

	note, err := h.service.Update(ctx, id, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, note)
}

// DeleteNote godoc
// @Summary Удалить заметку
// @Description Успешный ответ не содержит тела.
// @Tags notes
// @ID deleteNote
// @Produce json
// @Param id path int64 true "Положительный ID заметки" minimum(1)
// @Success 204 "No Content"
// @Failure 400 {object} core.ErrorResponse "Некорректный ID"
// @Failure 404 {object} core.ErrorResponse "Заметка не найдена"
// @Failure 500 {object} core.ErrorResponse
// @Router /notes/{id} [delete]
func (h *Handler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}

	ctx, cancel := requestContext(r)
	defer cancel()

	if err := h.service.Delete(ctx, id); err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func requestContext(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 5*time.Second)
}

func noteID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_id")
		return 0, false
	}

	return id, true
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "application_json_required")
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return false
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return false
	}

	return true
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, core.ErrNoteNotFound):
		writeError(w, http.StatusNotFound, "note_not_found")
	case errors.Is(err, core.ErrTitleRequired):
		writeError(w, http.StatusBadRequest, "title_required")
	case errors.Is(err, core.ErrTitleTooLong):
		writeError(w, http.StatusBadRequest, "title_max_200_characters")
	case errors.Is(err, core.ErrNoFieldsToUpdate):
		writeError(w, http.StatusBadRequest, "no_fields_to_update")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
