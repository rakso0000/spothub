package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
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

type ClipsHandler struct {
	DB       *pgxpool.Pool
	MediaDir string
}

type ClipAuthor struct {
	Nickname    string  `json:"nickname"`
	DisplayName *string `json:"display_name"`
	AvatarURL   *string `json:"avatar_url"`
}

type Clip struct {
	ID            int64      `json:"id"`
	VideoURL      string     `json:"video_url"`
	Title         *string    `json:"title"`
	SpotID        *int64     `json:"spot_id"`
	SpotTitle     *string    `json:"spot_title"`
	ShotDate      *string    `json:"shot_date"`
	CreatedAt     string     `json:"created_at"`
	Author        ClipAuthor `json:"author"`
	LikesCount    int        `json:"likes_count"`
	CommentsCount int        `json:"comments_count"`
	LikedByMe     bool       `json:"liked_by_me"`
}

// GET /api/clips
func (h *ClipsHandler) List(w http.ResponseWriter, r *http.Request) {
	// uid может быть 0, если не авторизован
	uid := auth.UserID(r.Context())

	rows, err := h.DB.Query(r.Context(), `
		SELECT c.id, c.video_url, c.title, c.spot_id, s.title, c.shot_date::text, c.created_at::text,
		       u.nickname, u.display_name, u.avatar_url,
		       (SELECT COUNT(*) FROM clip_likes WHERE clip_id = c.id),
		       (SELECT COUNT(*) FROM clip_comments WHERE clip_id = c.id),
		       EXISTS(SELECT 1 FROM clip_likes WHERE clip_id = c.id AND user_id = $1)
		FROM clips c
		JOIN users u ON u.id = c.user_id
		LEFT JOIN spots s ON s.id = c.spot_id
		WHERE c.status = 'approved'
		ORDER BY (
			(SELECT count(*) FROM clip_likes WHERE clip_id = c.id) * 3
			+ (SELECT count(*) FROM clip_comments WHERE clip_id = c.id) * 2
		) DESC, c.created_at DESC
		LIMIT 100`, uid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка запроса")
		return
	}
	defer rows.Close()

	clips := []Clip{}
	for rows.Next() {
		var c Clip
		if err := rows.Scan(
			&c.ID, &c.VideoURL, &c.Title, &c.SpotID, &c.SpotTitle, &c.ShotDate, &c.CreatedAt,
			&c.Author.Nickname, &c.Author.DisplayName, &c.Author.AvatarURL,
			&c.LikesCount, &c.CommentsCount, &c.LikedByMe,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "ошибка чтения")
			return
		}
		clips = append(clips, c)
	}
	writeJSON(w, http.StatusOK, clips)
}

// POST /api/clips/upload
func (h *ClipsHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 200<<20)
	if err := r.ParseMultipartForm(200 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "файл слишком большой или неверная форма")
		return
	}
	file, header, err := r.FormFile("video")
	if err != nil {
		writeError(w, http.StatusBadRequest, "поле video обязательно")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".mp4" && ext != ".webm" && ext != ".mov" {
		writeError(w, http.StatusBadRequest, "разрешены только mp4, webm, mov")
		return
	}

	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	mime := http.DetectContentType(head[:n])
	if !strings.HasPrefix(mime, "video/") && mime != "application/octet-stream" {
		writeError(w, http.StatusBadRequest, "файл не является видео")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка чтения файла")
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
		writeError(w, http.StatusInternalServerError, "ошибка записи файла")
		return
	}

	videoURL := "/media/videos/" + name

	title := strings.TrimSpace(r.FormValue("title"))
	if len([]rune(title)) > 100 {
		writeError(w, http.StatusBadRequest, "описание: до 100 символов")
		return
	}
	var titlePtr *string
	if title != "" {
		titlePtr = &title
	}

	var spotID *int64
	if s := r.FormValue("spot_id"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err == nil {
			spotID = &id
		}
	}

	var id int64
	err = h.DB.QueryRow(r.Context(), `
		INSERT INTO clips (video_url, user_id, status, title, spot_id, shot_date)
		VALUES ($1, $2, 'approved', $3, $4, CURRENT_DATE)
		RETURNING id`,
		videoURL, auth.UserID(r.Context()), titlePtr, spotID).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить клип")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":        id,
		"video_url": videoURL,
	})
}

// GET /api/spots/my
func (h *ClipsHandler) MySpots(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT id, title FROM spots
		WHERE author_id = $1
		ORDER BY title`, auth.UserID(r.Context()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка запроса")
		return
	}
	defer rows.Close()

	type spotItem struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}
	spots := []spotItem{}
	for rows.Next() {
		var s spotItem
		if err := rows.Scan(&s.ID, &s.Title); err != nil {
			continue
		}
		spots = append(spots, s)
	}
	writeJSON(w, http.StatusOK, spots)
}

// POST /api/clips/{id}/like
func (h *ClipsHandler) Like(w http.ResponseWriter, r *http.Request) {
	clipID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	uid := auth.UserID(r.Context())
	_, err = h.DB.Exec(r.Context(), `
		INSERT INTO clip_likes (user_id, clip_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING`, uid, clipID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось поставить лайк")
		return
	}
	var count int
	_ = h.DB.QueryRow(r.Context(), `SELECT COUNT(*) FROM clip_likes WHERE clip_id = $1`, clipID).Scan(&count)
	writeJSON(w, http.StatusOK, map[string]int{"likes_count": count})
}

// DELETE /api/clips/{id}/like
func (h *ClipsHandler) Unlike(w http.ResponseWriter, r *http.Request) {
	clipID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	uid := auth.UserID(r.Context())
	_, _ = h.DB.Exec(r.Context(), `DELETE FROM clip_likes WHERE user_id = $1 AND clip_id = $2`, uid, clipID)
	var count int
	_ = h.DB.QueryRow(r.Context(), `SELECT COUNT(*) FROM clip_likes WHERE clip_id = $1`, clipID).Scan(&count)
	writeJSON(w, http.StatusOK, map[string]int{"likes_count": count})
}

// GET /api/clips/{id}/comments
func (h *ClipsHandler) Comments(w http.ResponseWriter, r *http.Request) {
	clipID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	rows, err := h.DB.Query(r.Context(), `
		SELECT c.id, c.text, c.created_at::text, u.nickname, u.display_name, u.avatar_url
		FROM clip_comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.clip_id = $1
		ORDER BY c.created_at DESC
		LIMIT 200`, clipID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка запроса")
		return
	}
	defer rows.Close()

	type Comment struct {
		ID          int64   `json:"id"`
		Text        string  `json:"text"`
		CreatedAt   string  `json:"created_at"`
		Nickname    string  `json:"nickname"`
		DisplayName *string `json:"display_name"`
		AvatarURL   *string `json:"avatar_url"`
	}
	comments := []Comment{}
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.Text, &c.CreatedAt, &c.Nickname, &c.DisplayName, &c.AvatarURL); err != nil {
			continue
		}
		comments = append(comments, c)
	}
	writeJSON(w, http.StatusOK, comments)
}

// POST /api/clips/{id}/comments
func (h *ClipsHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	clipID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" || len([]rune(req.Text)) > 500 {
		writeError(w, http.StatusBadRequest, "комментарий: от 1 до 500 символов")
		return
	}
	var id int64
	err = h.DB.QueryRow(r.Context(), `
		INSERT INTO clip_comments (clip_id, user_id, text)
		VALUES ($1, $2, $3) RETURNING id`,
		clipID, auth.UserID(r.Context()), req.Text).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// DELETE /api/clips/{id}
func (h *ClipsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный id")
		return
	}
	var ownerID int64
	var videoURL string
	err = h.DB.QueryRow(r.Context(), `SELECT user_id, video_url FROM clips WHERE id=$1`, id).Scan(&ownerID, &videoURL)
	if err != nil {
		writeError(w, http.StatusNotFound, "клип не найден")
		return
	}
	uid := auth.UserID(r.Context())
	if ownerID != uid {
		// проверяем модератора
		var isMod bool
		_ = h.DB.QueryRow(r.Context(), `SELECT is_moderator FROM users WHERE id=$1`, uid).Scan(&isMod)
		if !isMod {
			writeError(w, http.StatusForbidden, "нет доступа")
			return
		}
	}
	_, err = h.DB.Exec(r.Context(), `DELETE FROM clips WHERE id=$1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка удаления")
		return
	}
	// удаляем файл, если он в /media/videos/
	if len(videoURL) > len("/media/videos/") && videoURL[:len("/media/videos/")] == "/media/videos/" {
		name := videoURL[len("/media/videos/"):]
		_ = os.Remove(filepath.Join(h.MediaDir, name))
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
