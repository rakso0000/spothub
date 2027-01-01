package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rakso0000/spothub/backend/internal/auth"
)

type PhotoHandler struct {
	DB       *pgxpool.Pool
	MediaDir string
}

func randomPhotoName(ext string) (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf) + ext, nil
}

// POST /api/spots/{id}/photos
func (h *PhotoHandler) Upload(w http.ResponseWriter, r *http.Request) {
	spotID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id спота")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "файл слишком большой")
		return
	}
	file, header, err := r.FormFile("photo")
	if err != nil {
		writeError(w, http.StatusBadRequest, "поле photo обязательно")
		return
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		writeError(w, http.StatusBadRequest, "разрешены jpg, png, webp")
		return
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	mime := http.DetectContentType(head[:n])
	if !strings.HasPrefix(mime, "image/") {
		writeError(w, http.StatusBadRequest, "файл не является изображением")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка чтения")
		return
	}
	name, err := randomPhotoName(ext)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка генерации имени")
		return
	}
	if err := os.MkdirAll(h.MediaDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать папку")
		return
	}
	dst, err := os.Create(filepath.Join(h.MediaDir, name))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить файл")
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, file); err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка записи")
		return
	}
	url := "/media/spots/" + name
	uid := auth.UserID(r.Context())
	var id int64
	err = h.DB.QueryRow(r.Context(),
		`INSERT INTO spot_photos(spot_id, author_id, url, status) VALUES($1,$2,$3,'pending') RETURNING id`,
		spotID, uid, url).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить фото")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "url": url, "status": "pending"})
}

// GET /api/spots/{id}/photos — approved
func (h *PhotoHandler) List(w http.ResponseWriter, r *http.Request) {
	spotID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id спота")
		return
	}
	rows, err := h.DB.Query(r.Context(),
		`SELECT id, url FROM spot_photos WHERE spot_id=$1 AND status='approved' ORDER BY id DESC`, spotID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка запроса")
		return
	}
	defer rows.Close()
	type photo struct {
		ID  int64  `json:"id"`
		URL string `json:"url"`
	}
	list := []photo{}
	for rows.Next() {
		var p photo
		if err := rows.Scan(&p.ID, &p.URL); err == nil {
			list = append(list, p)
		}
	}
	writeJSON(w, http.StatusOK, list)
}

// GET /api/admin/photos/pending
func (h *PhotoHandler) Pending(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(),
		`SELECT id, spot_id, url FROM spot_photos WHERE status='pending' ORDER BY id DESC LIMIT 200`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка запроса")
		return
	}
	defer rows.Close()
	type photo struct {
		ID     int64  `json:"id"`
		SpotID int64  `json:"spot_id"`
		URL    string `json:"url"`
	}
	list := []photo{}
	for rows.Next() {
		var p photo
		if err := rows.Scan(&p.ID, &p.SpotID, &p.URL); err == nil {
			list = append(list, p)
		}
	}
	writeJSON(w, http.StatusOK, list)
}

// POST /api/admin/photos/{id}/approve
func (h *PhotoHandler) Approve(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	_, err = h.DB.Exec(r.Context(), `UPDATE spot_photos SET status='approved' WHERE id=$1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка обновления")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "approved"})
}

// POST /api/admin/photos/{id}/reject
func (h *PhotoHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	_, err = h.DB.Exec(r.Context(), `UPDATE spot_photos SET status='rejected' WHERE id=$1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка обновления")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}

// DELETE /api/admin/photos/{id}
func (h *PhotoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	var url string
	err = h.DB.QueryRow(r.Context(), `SELECT url FROM spot_photos WHERE id=$1`, id).Scan(&url)
	if err != nil {
		writeError(w, http.StatusNotFound, "фото не найдено")
		return
	}
	_, err = h.DB.Exec(r.Context(), `DELETE FROM spot_photos WHERE id=$1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка удаления")
		return
	}
	// удаляем файл, если он в /media/spots/
	if strings.HasPrefix(url, "/media/spots/") {
		name := strings.TrimPrefix(url, "/media/spots/")
		_ = os.Remove(filepath.Join(h.MediaDir, name))
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
