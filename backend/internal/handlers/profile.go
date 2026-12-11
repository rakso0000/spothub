package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rakso0000/spothub/backend/internal/auth"
)

type ProfileHandler struct {
	DB *pgxpool.Pool
}

type UserProfile struct {
	ID          int64    `json:"id"`
	Nickname    string   `json:"nickname"`
	DisplayName *string  `json:"display_name"`
	AvatarURL   *string  `json:"avatar_url"`
	Bio         *string  `json:"bio"`
	City        *string  `json:"city"`
	Sports      []string `json:"sports"`
	SkillLevel  *string  `json:"skill_level"`
	ClipsCount  int      `json:"clips_count"`
	SpotsCount  int      `json:"spots_count"`
}

type updateProfileReq struct {
	DisplayName *string  `json:"display_name"`
	Bio         *string  `json:"bio"`
	City        *string  `json:"city"`
	Sports      []string `json:"sports"`
	SkillLevel  *string  `json:"skill_level"`
}

// GET /api/me
func (h *ProfileHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	uid := auth.UserID(r.Context())
	var p UserProfile
	err := h.DB.QueryRow(r.Context(), `
		SELECT id, nickname, display_name, avatar_url, bio, city, sports, skill_level,
		       (SELECT COUNT(*) FROM clips WHERE user_id = users.id AND status = 'approved'),
		       (SELECT COUNT(*) FROM spots WHERE author_id = users.id AND status = 'approved')
		FROM users WHERE id = $1`, uid).
		Scan(&p.ID, &p.Nickname, &p.DisplayName, &p.AvatarURL, &p.Bio, &p.City, &p.Sports, &p.SkillLevel, &p.ClipsCount, &p.SpotsCount)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить профиль")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// PATCH /api/me
func (h *ProfileHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	uid := auth.UserID(r.Context())
	var req updateProfileReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	// Обновляем только те поля, которые пришли (PATCH-семантика)
	if req.DisplayName != nil {
		name := strings.TrimSpace(*req.DisplayName)
		if len([]rune(name)) > 50 {
			writeError(w, http.StatusBadRequest, "имя: до 50 символов")
			return
		}
		_, _ = h.DB.Exec(r.Context(), `UPDATE users SET display_name=$1 WHERE id=$2`, name, uid)
	}
	if req.Bio != nil {
		bio := strings.TrimSpace(*req.Bio)
		if len([]rune(bio)) > 160 {
			writeError(w, http.StatusBadRequest, "био: до 160 символов")
			return
		}
		_, _ = h.DB.Exec(r.Context(), `UPDATE users SET bio=$1 WHERE id=$2`, bio, uid)
	}
	if req.City != nil {
		city := strings.TrimSpace(*req.City)
		_, _ = h.DB.Exec(r.Context(), `UPDATE users SET city=$1 WHERE id=$2`, city, uid)
	}
	if req.Sports != nil {
		_, _ = h.DB.Exec(r.Context(), `UPDATE users SET sports=$1 WHERE id=$2`, req.Sports, uid)
	}
	if req.SkillLevel != nil {
		lvl := strings.TrimSpace(*req.SkillLevel)
		if lvl != "" && lvl != "beginner" && lvl != "intermediate" && lvl != "pro" {
			writeError(w, http.StatusBadRequest, "неизвестный уровень")
			return
		}
		_, _ = h.DB.Exec(r.Context(), `UPDATE users SET skill_level=$1 WHERE id=$2`, lvl, uid)
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GET /api/users/{nickname}
func (h *ProfileHandler) GetByNickname(w http.ResponseWriter, r *http.Request) {
	nick := chi.URLParam(r, "nickname")
	var p UserProfile
	err := h.DB.QueryRow(r.Context(), `
		SELECT id, nickname, display_name, avatar_url, bio, city, sports, skill_level,
		       (SELECT COUNT(*) FROM clips WHERE user_id = users.id AND status = 'approved'),
		       (SELECT COUNT(*) FROM spots WHERE author_id = users.id AND status = 'approved')
		FROM users WHERE nickname = $1`, nick).
		Scan(&p.ID, &p.Nickname, &p.DisplayName, &p.AvatarURL, &p.Bio, &p.City, &p.Sports, &p.SkillLevel, &p.ClipsCount, &p.SpotsCount)
	if err != nil {
		writeError(w, http.StatusNotFound, "пользователь не найден")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// GET /api/users/{nickname}/clips
func (h *ProfileHandler) UserClips(w http.ResponseWriter, r *http.Request) {
	nick := chi.URLParam(r, "nickname")
	rows, err := h.DB.Query(r.Context(), `
		SELECT c.id, c.video_url, c.title, c.spot_id, c.shot_date::text, c.created_at::text
		FROM clips c
		JOIN users u ON u.id = c.user_id
		WHERE u.nickname = $1 AND c.status = 'approved'
		ORDER BY c.created_at DESC
		LIMIT 100`, nick)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка запроса")
		return
	}
	defer rows.Close()

	clips := []Clip{}
	for rows.Next() {
		var c Clip
		if err := rows.Scan(&c.ID, &c.VideoURL, &c.Title, &c.SpotID, &c.ShotDate, &c.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "ошибка чтения")
			return
		}
		clips = append(clips, c)
	}
	writeJSON(w, http.StatusOK, clips)
}

// GET /api/users/{nickname}/spots
func (h *ProfileHandler) UserSpots(w http.ResponseWriter, r *http.Request) {
	nick := chi.URLParam(r, "nickname")
	rows, err := h.DB.Query(r.Context(), `
		SELECT s.id, s.title, s.description,
		       ST_Y(s.location::geometry), ST_X(s.location::geometry), s.sports
		FROM spots s
		JOIN users u ON u.id = s.author_id
		WHERE u.nickname = $1 AND s.status = 'approved'
		ORDER BY s.id DESC
		LIMIT 100`, nick)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка запроса")
		return
	}
	defer rows.Close()

	spots := []Spot{}
	for rows.Next() {
		var s Spot
		if err := rows.Scan(&s.ID, &s.Title, &s.Description, &s.Lat, &s.Lon, &s.Sports); err != nil {
			writeError(w, http.StatusInternalServerError, "ошибка чтения")
			return
		}
		spots = append(spots, s)
	}
	writeJSON(w, http.StatusOK, spots)
}
