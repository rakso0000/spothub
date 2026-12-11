package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rakso0000/spothub/backend/internal/auth"
)

type NewsHandler struct {
	DB *pgxpool.Pool
}

type NewsItem struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	Author    *string `json:"author_nickname"`
}

// GET /api/news
func (h *NewsHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT n.id, n.title, n.body, n.created_at::text, u.nickname
		FROM news n
		LEFT JOIN users u ON u.id = n.author_id
		ORDER BY n.created_at DESC
		LIMIT 100`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка запроса")
		return
	}
	defer rows.Close()

	news := []NewsItem{}
	for rows.Next() {
		var n NewsItem
		if err := rows.Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt, &n.Author); err != nil {
			continue
		}
		news = append(news, n)
	}
	writeJSON(w, http.StatusOK, news)
}

// POST /api/news (только модератор)
func (h *NewsHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Body = strings.TrimSpace(req.Body)
	if len([]rune(req.Title)) < 3 || len([]rune(req.Title)) > 200 {
		writeError(w, http.StatusBadRequest, "заголовок: от 3 до 200 символов")
		return
	}
	if len([]rune(req.Body)) < 3 || len([]rune(req.Body)) > 5000 {
		writeError(w, http.StatusBadRequest, "текст: от 3 до 5000 символов")
		return
	}
	var id int64
	err := h.DB.QueryRow(r.Context(), `
		INSERT INTO news (author_id, title, body) VALUES ($1, $2, $3) RETURNING id`,
		auth.UserID(r.Context()), req.Title, req.Body).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// DELETE /api/news/{id} (только модератор)
func (h *NewsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	_, err = h.DB.Exec(r.Context(), `DELETE FROM news WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось удалить")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// PATCH /api/news/{id} (только модератор)
func (h *NewsHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Body = strings.TrimSpace(req.Body)
	if len([]rune(req.Title)) < 3 || len([]rune(req.Title)) > 200 {
		writeError(w, http.StatusBadRequest, "заголовок: от 3 до 200 символов")
		return
	}
	if len([]rune(req.Body)) < 3 || len([]rune(req.Body)) > 5000 {
		writeError(w, http.StatusBadRequest, "текст: от 3 до 5000 символов")
		return
	}
	_, err = h.DB.Exec(r.Context(), `UPDATE news SET title=$1, body=$2 WHERE id=$3`, req.Title, req.Body, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось обновить")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
