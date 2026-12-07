package service

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"strings"
	"time"
	"time-tracker/backend/internal/domain"
	"time-tracker/backend/internal/repository/postgres"
)

var (
	ErrNotFound = errors.New("not found")
	ErrArchived = errors.New("archived")
	ErrActive   = errors.New("timer active")
	ErrNone     = errors.New("no timer")
)

type Service struct{ R *postgres.Repo }

func (s *Service) CreateProject(c context.Context, n, d string) (domain.Project, error) {
	n = strings.TrimSpace(n)
	if len([]rune(n)) < 1 || len([]rune(n)) > 120 || len([]rune(d)) > 2000 {
		return domain.Project{}, errors.New("invalid project")
	}
	return s.R.CreateProject(c, n, d)
}
func (s *Service) Start(c context.Context, id string) (domain.Timer, error) {
	p, e := s.R.FindProject(c, id)
	if e != nil {
		return domain.Timer{}, ErrNotFound
	}
	if p.ArchivedAt != nil {
		return domain.Timer{}, ErrArchived
	}
	t, e := s.R.Start(c, id)
	return t, e
}
func (s *Service) Stop(c context.Context, key string) (domain.Entry, error) {
	x, e := s.R.Stop(c, key)
	if errors.Is(e, pgx.ErrNoRows) {
		return x, ErrNone
	}
	if e == nil && x.DurationSeconds < 1 {
		return x, errors.New("short")
	}
	return x, e
}
func (s *Service) CreateEntry(c context.Context, pid string, a, b time.Time, note string) (domain.Entry, error) {
	if !b.After(a) || len([]rune(note)) > 2000 {
		return domain.Entry{}, errors.New("invalid entry")
	}
	p, e := s.R.FindProject(c, pid)
	if e != nil {
		return domain.Entry{}, ErrNotFound
	}
	if p.ArchivedAt != nil {
		return domain.Entry{}, ErrArchived
	}
	var x domain.Entry
	e = s.R.DB.QueryRow(c, `INSERT INTO time_entries(project_id,started_at,ended_at,duration_seconds,note,source) VALUES($1,$2,$3,floor(extract(epoch FROM $3-$2))::int,$4,'manual') RETURNING id::text,project_id::text,$2,$3,duration_seconds,source,coalesce(note,''),created_at,updated_at`, pid, a, b, note).Scan(&x.ID, &x.ProjectID, &x.StartedAt, &x.EndedAt, &x.DurationSeconds, &x.Source, &x.Note, &x.CreatedAt, &x.UpdatedAt)
	x.ProjectName = p.Name
	return x, e
}
