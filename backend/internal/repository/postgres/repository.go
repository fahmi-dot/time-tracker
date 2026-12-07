package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
	"time-tracker/backend/internal/domain"
)

type Repo struct{ DB *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repo { return &Repo{DB: db} }
func (r *Repo) Projects(ctx context.Context, archived bool) ([]domain.Project, error) {
	q := `SELECT id::text,name,coalesce(description,''),archived_at,created_at,updated_at FROM projects WHERE ($1 OR archived_at IS NULL) ORDER BY name,id`
	rows, e := r.DB.Query(ctx, q, archived)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []domain.Project
	for rows.Next() {
		var p domain.Project
		if e = rows.Scan(&p.ID, &p.Name, &p.Description, &p.ArchivedAt, &p.CreatedAt, &p.UpdatedAt); e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func (r *Repo) CreateProject(ctx context.Context, name, desc string) (domain.Project, error) {
	var p domain.Project
	e := r.DB.QueryRow(ctx, `INSERT INTO projects(name,description) VALUES($1,$2) RETURNING id::text,name,coalesce(description,''),archived_at,created_at,updated_at`, name, desc).Scan(&p.ID, &p.Name, &p.Description, &p.ArchivedAt, &p.CreatedAt, &p.UpdatedAt)
	return p, e
}
func (r *Repo) FindProject(ctx context.Context, id string) (domain.Project, error) {
	var p domain.Project
	e := r.DB.QueryRow(ctx, `SELECT id::text,name,coalesce(description,''),archived_at,created_at,updated_at FROM projects WHERE id=$1`, id).Scan(&p.ID, &p.Name, &p.Description, &p.ArchivedAt, &p.CreatedAt, &p.UpdatedAt)
	return p, e
}
func (r *Repo) ArchiveProject(ctx context.Context, id string) (domain.Project, error) {
	var p domain.Project
	e := r.DB.QueryRow(ctx, `UPDATE projects SET archived_at=coalesce(archived_at,now()),updated_at=now() WHERE id=$1 RETURNING id::text,name,coalesce(description,''),archived_at,created_at,updated_at`, id).Scan(&p.ID, &p.Name, &p.Description, &p.ArchivedAt, &p.CreatedAt, &p.UpdatedAt)
	return p, e
}
func (r *Repo) Entries(ctx context.Context) ([]domain.Entry, error) {
	rows, e := r.DB.Query(ctx, `SELECT e.id::text,e.project_id::text,p.name,e.started_at,e.ended_at,e.duration_seconds,e.source,coalesce(e.note,''),e.created_at,e.updated_at FROM time_entries e JOIN projects p ON p.id=e.project_id ORDER BY e.started_at ASC,e.id`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []domain.Entry
	for rows.Next() {
		var x domain.Entry
		if e = rows.Scan(&x.ID, &x.ProjectID, &x.ProjectName, &x.StartedAt, &x.EndedAt, &x.DurationSeconds, &x.Source, &x.Note, &x.CreatedAt, &x.UpdatedAt); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r *Repo) Start(ctx context.Context, pid string) (domain.Timer, error) {
	var t domain.Timer
	e := r.DB.QueryRow(ctx, `INSERT INTO active_timers(project_id,started_at) VALUES($1,clock_timestamp()) RETURNING id::text,project_id::text,started_at`, pid).Scan(&t.ID, &t.ProjectID, &t.StartedAt)
	return t, e
}
func (r *Repo) Active(ctx context.Context) (*domain.Timer, error) {
	var t domain.Timer
	e := r.DB.QueryRow(ctx, `SELECT id::text,project_id::text,started_at FROM active_timers WHERE singleton`).Scan(&t.ID, &t.ProjectID, &t.StartedAt)
	if e != nil {
		return nil, e
	}
	return &t, nil
}
func (r *Repo) Stop(ctx context.Context, key string) (domain.Entry, error) {
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		return domain.Entry{}, e
	}
	defer tx.Rollback(ctx)
	var entryID string
	if key != "" {
		e = tx.QueryRow(ctx, `SELECT entry_id::text FROM timer_stop_idempotency WHERE key=$1`, key).Scan(&entryID)
		if e == nil {
			return r.entry(ctx, tx, entryID)
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return domain.Entry{}, e
		}
	}
	var t domain.Timer
	if e = tx.QueryRow(ctx, `SELECT id::text,project_id::text,started_at FROM active_timers WHERE singleton FOR UPDATE`).Scan(&t.ID, &t.ProjectID, &t.StartedAt); e != nil {
		if key != "" {
			e2 := tx.QueryRow(ctx, `SELECT entry_id::text FROM timer_stop_idempotency WHERE key=$1`, key).Scan(&entryID)
			if e2 == nil {
				return r.entry(ctx, tx, entryID)
			}
		}
		return domain.Entry{}, e
	}
	if key != "" {
		e = tx.QueryRow(ctx, `SELECT entry_id::text FROM timer_stop_idempotency WHERE key=$1`, key).Scan(&entryID)
		if e == nil {
			return r.entry(ctx, tx, entryID)
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return domain.Entry{}, e
		}
	}
	var x domain.Entry
	e = tx.QueryRow(ctx, `INSERT INTO time_entries(project_id,started_at,ended_at,duration_seconds,source) SELECT project_id,started_at,clock_timestamp(),floor(extract(epoch FROM clock_timestamp()-started_at))::int,'timer' FROM active_timers WHERE id=$1 RETURNING id::text,project_id::text,started_at,ended_at,duration_seconds,source,created_at,updated_at`, t.ID).Scan(&x.ID, &x.ProjectID, &x.StartedAt, &x.EndedAt, &x.DurationSeconds, &x.Source, &x.CreatedAt, &x.UpdatedAt)
	if e != nil {
		return x, e
	}
	if key != "" {
		if _, e = tx.Exec(ctx, `INSERT INTO timer_stop_idempotency(key,entry_id) VALUES($1,$2)`, key, x.ID); e != nil {
			return x, e
		}
	}
	if _, e = tx.Exec(ctx, `DELETE FROM active_timers WHERE id=$1`, t.ID); e != nil {
		return x, e
	}
	e = tx.Commit(ctx)
	return x, e
}

func (r *Repo) entry(ctx context.Context, tx pgx.Tx, id string) (domain.Entry, error) {
	var x domain.Entry
	e := tx.QueryRow(ctx, `SELECT id::text,project_id::text,started_at,ended_at,duration_seconds,source,created_at,updated_at FROM time_entries WHERE id=$1`, id).Scan(&x.ID, &x.ProjectID, &x.StartedAt, &x.EndedAt, &x.DurationSeconds, &x.Source, &x.CreatedAt, &x.UpdatedAt)
	return x, e
}

var _ = time.UTC

func (r *Repo) Weekly(ctx context.Context, start, zone string) (domain.WeeklyReport, error) {
	d, e := time.Parse("2006-01-02", start)
	if e != nil {
		return domain.WeeklyReport{}, e
	}
	loc, e := time.LoadLocation(zone)
	if e != nil {
		return domain.WeeklyReport{}, e
	}
	if d.Weekday() != time.Monday {
		return domain.WeeklyReport{}, fmt.Errorf("not monday")
	}
	out := domain.WeeklyReport{WeekStart: start, Timezone: zone, Weeks: make([]domain.WeeklyDay, 7)}
	for i := range out.Weeks {
		out.Weeks[i].Date = d.AddDate(0, 0, i).Format("2006-01-02")
	}
	rows, e := r.DB.Query(ctx, `SELECT e.project_id::text,p.name,e.started_at,e.ended_at FROM time_entries e JOIN projects p ON p.id=e.project_id WHERE e.started_at < $2 AND e.ended_at > $1 ORDER BY e.started_at`, d.In(loc), d.AddDate(0, 0, 7).In(loc))
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		var a, b time.Time
		if e = rows.Scan(&id, &name, &a, &b); e != nil {
			return out, e
		}
		for t := a; t.Before(b); {
			day := t.In(loc)
			idx := int(day.Sub(d).Hours() / 24)
			if idx < 0 || idx >= 7 {
				break
			}
			end := b
			if x := day.AddDate(0, 0, 1); end.After(x) {
				end = x
			}
			sec := int(end.Sub(t).Seconds())
			out.Weeks[idx].TotalSeconds += sec
			found := false
			for j := range out.Weeks[idx].Projects {
				if out.Weeks[idx].Projects[j].ProjectID == id {
					out.Weeks[idx].Projects[j].TotalSeconds += sec
					found = true
				}
			}
			if !found {
				out.Weeks[idx].Projects = append(out.Weeks[idx].Projects, domain.WeeklyProject{ProjectID: id, ProjectName: name, TotalSeconds: sec})
			}
			t = end
		}
	}
	return out, rows.Err()
}
