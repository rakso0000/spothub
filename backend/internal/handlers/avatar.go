package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rakso0000/spothub/backend/internal/auth"
)

type AvatarHandler struct {
	DB       *pgxpool.Pool
	MediaDir string // например "./uploads/avatars"
}

// POST /api/me/avatar (multipart, поле "avatar")
func (h *AvatarHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20) // 5 МБ
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "файл слишком большой")
		return
	}
	file, header, err := r.FormFile("avatar")
	if err != nil {
		writeError(w, http.StatusBadRequest, "поле avatar обязательно")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		writeError(w, http.StatusBadRequest, "разрешены jpg, png, webp")
		return
	}

	// проверка MIME по первым байтам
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

	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка генерации имени")
		return
	}
	name := hex.EncodeToString(buf) + ext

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

	avatarURL := "/media/avatars/" + name

	_, err = h.DB.Exec(r.Context(), `UPDATE users SET avatar_url = $1 WHERE id = $2`,
		avatarURL, auth.UserID(r.Context()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось обновить профиль")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"avatar_url": avatarURL})
}
