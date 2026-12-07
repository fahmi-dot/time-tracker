package handler

import (
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"os"
	"strings"
	"time"
	"time-tracker/backend/internal/service"
)

type H struct{ S *service.Service }

func respond(w http.ResponseWriter, c int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(c)
	_ = json.NewEncoder(w).Encode(v)
}
func body(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v)
}
func (h *H) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}) })
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", h.login)
		r.Group(func(a chi.Router) {
			a.Use(h.auth)
			a.Get("/auth/session", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]bool{"authenticated": true}) })
			a.Post("/auth/logout", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
			a.Get("/projects", h.projects)
			a.Post("/projects", h.createProject)
			a.Patch("/projects/{id}", h.updateProject)
			a.Post("/projects/{id}/archive", h.archiveProject)
			a.Get("/timer", h.timer)
			a.Post("/timer/start", h.start)
			a.Post("/timer/stop", h.stop)
			a.Get("/entries", h.entries)
			a.Post("/entries", h.createEntry)
			a.Get("/entries/export.csv", h.csv)
			a.Get("/reports/weekly", h.weekly)
		})
	})
	return r
}
func (h *H) login(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Password string `json:"password"`
	}
	if body(r, &v) != nil || v.Password == "" || bcrypt.CompareHashAndPassword([]byte(os.Getenv("LOGIN_PASSWORD_HASH")), []byte(v.Password)) != nil {
		respond(w, 401, map[string]any{"error": map[string]string{"code": "UNAUTHENTICATED"}})
		return
	}
	raw := make([]byte, 32)
	if _, e := rand.Read(raw); e != nil {
		respond(w, 500, nil)
		return
	}
	token := hex.EncodeToString(raw)
	if _, e := h.S.R.DB.Exec(r.Context(), `INSERT INTO sessions(token_hash,expires_at) VALUES(digest($1,'sha256'),now()+interval '24 hours')`, token); e != nil {
		respond(w, 503, nil)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "__Host-tt_session", Value: token, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: 86400})
	respond(w, 200, map[string]bool{"authenticated": true})
}
func (h *H) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, e := r.Cookie("__Host-tt_session")
		if e != nil || c.Value == "" {
			respond(w, 401, map[string]any{"error": map[string]string{"code": "UNAUTHENTICATED", "message": "Sesi tidak valid."}})
			return
		}
		var ok bool
		e = h.S.R.DB.QueryRow(r.Context(), `SELECT true FROM sessions WHERE token_hash=sha256($1::bytea) AND expires_at>now()`, []byte(c.Value)).Scan(&ok)
		if e != nil {
			respond(w, 401, map[string]any{"error": map[string]string{"code": "UNAUTHENTICATED", "message": "Sesi tidak valid."}})
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (h *H) projects(w http.ResponseWriter, r *http.Request) {
	x, e := h.S.R.Projects(r.Context(), r.URL.Query().Get("includeArchived") == "true")
	if e != nil {
		respond(w, 503, nil)
		return
	}
	respond(w, 200, map[string]any{"items": x})
}
func (h *H) createProject(w http.ResponseWriter, r *http.Request) {
	var x struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if body(r, &x) != nil {
		respond(w, 400, nil)
		return
	}
	p, e := h.S.CreateProject(r.Context(), x.Name, x.Description)
	if e != nil {
		respond(w, 422, nil)
		return
	}
	respond(w, 201, p)
}
func (h *H) updateProject(w http.ResponseWriter, r *http.Request) {
	var x struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if body(r, &x) != nil || x.Name == nil && x.Description == nil {
		respond(w, 400, nil)
		return
	}
	p, e := h.S.R.FindProject(r.Context(), chi.URLParam(r, "id"))
	if e != nil {
		respond(w, 404, nil)
		return
	}
	n, d := p.Name, p.Description
	if x.Name != nil {
		n = strings.TrimSpace(*x.Name)
	}
	if x.Description != nil {
		d = *x.Description
	}
	if len([]rune(n)) < 1 || len([]rune(n)) > 120 || len([]rune(d)) > 2000 {
		respond(w, 422, nil)
		return
	}
	e = h.S.R.DB.QueryRow(r.Context(), `UPDATE projects SET name=$2,description=$3,updated_at=now() WHERE id=$1 RETURNING id::text,name,coalesce(description,''),archived_at,created_at,updated_at`, p.ID, n, d).Scan(&p.ID, &p.Name, &p.Description, &p.ArchivedAt, &p.CreatedAt, &p.UpdatedAt)
	if e != nil {
		respond(w, 503, nil)
		return
	}
	respond(w, 200, p)
}
func (h *H) archiveProject(w http.ResponseWriter, r *http.Request) {
	p, e := h.S.R.ArchiveProject(r.Context(), chi.URLParam(r, "id"))
	if e != nil {
		respond(w, 404, nil)
		return
	}
	respond(w, 200, p)
}
func (h *H) timer(w http.ResponseWriter, r *http.Request) {
	t, e := h.S.R.Active(r.Context())
	if errors.Is(e, pgx.ErrNoRows) {
		respond(w, 200, map[string]any{"active": nil})
		return
	}
	if e != nil {
		respond(w, 503, nil)
		return
	}
	respond(w, 200, map[string]any{"active": map[string]any{"id": t.ID, "projectId": t.ProjectID, "startedAt": t.StartedAt, "serverNow": time.Now().UTC()}})
}
func (h *H) start(w http.ResponseWriter, r *http.Request) {
	var x struct {
		ProjectID string `json:"projectId"`
	}
	if body(r, &x) != nil {
		respond(w, 400, nil)
		return
	}
	t, e := h.S.Start(r.Context(), x.ProjectID)
	if e != nil {
		status := 409
		if errors.Is(e, service.ErrNotFound) {
			status = 404
		}
		if errors.Is(e, service.ErrArchived) {
			status = 409
		}
		respond(w, status, map[string]string{"error": e.Error()})
		return
	}
	respond(w, 201, t)
}
func (h *H) stop(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key != "" && !uuid(key) {
		respond(w, 400, nil)
		return
	}
	x, e := h.S.Stop(r.Context(), key)
	if e != nil {
		status := 409
		if e.Error() == "short" {
			status = 422
		}
		if e.Error() == "conflict" {
			status = 409
		}
		respond(w, status, map[string]string{"error": e.Error()})
		return
	}
	respond(w, 201, x)
}
func uuid(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if s[i] != '-' {
				return false
			}
			continue
		}
		if !strings.ContainsRune("0123456789abcdefABCDEF", rune(s[i])) {
			return false
		}
	}
	return true
}
func (h *H) entries(w http.ResponseWriter, r *http.Request) {
	x, e := h.S.R.Entries(r.Context())
	if e != nil {
		respond(w, 503, nil)
		return
	}
	respond(w, 200, map[string]any{"items": x, "nextCursor": nil})
}
func (h *H) createEntry(w http.ResponseWriter, r *http.Request) {
	var x struct {
		ProjectID string    `json:"projectId"`
		StartedAt time.Time `json:"startedAt"`
		EndedAt   time.Time `json:"endedAt"`
		Note      string    `json:"note"`
	}
	if body(r, &x) != nil {
		respond(w, 400, nil)
		return
	}
	e, err := h.S.CreateEntry(r.Context(), x.ProjectID, x.StartedAt, x.EndedAt, x.Note)
	if err != nil {
		respond(w, 422, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 201, e)
}
func (h *H) csv(w http.ResponseWriter, r *http.Request) {
	es, e := h.S.R.Entries(r.Context())
	if e != nil {
		respond(w, 503, nil)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="timetracker-export-`+time.Now().UTC().Format("2006-01-02")+`.csv"`)
	c := csv.NewWriter(w)
	c.UseCRLF = true
	_ = c.Write([]string{"Tanggal", "Proyek", "Durasi", "Tag/Catatan"})
	for _, x := range es {
		note := x.Note
		if len(note) > 0 && strings.ContainsRune("=+-@\t\r", rune(note[0])) {
			note = "'" + note
		}
		_ = c.Write([]string{x.StartedAt.Format("2006-01-02"), x.ProjectName, format(x.DurationSeconds), note})
	}
	c.Flush()
}
func format(s int) string {
	if s < 0 {
		return "00:00:00"
	}
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s/60)%60, s%60)
}
func (h *H) weekly(w http.ResponseWriter, r *http.Request) {
	x, e := h.S.R.Weekly(r.Context(), r.URL.Query().Get("weekStart"), r.URL.Query().Get("timezone"))
	if e != nil {
		respond(w, 400, map[string]string{"error": "invalid week"})
		return
	}
	respond(w, 200, x)
}
