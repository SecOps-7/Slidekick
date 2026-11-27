package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Recordings of AI-voiced presentations. The video files live under the data
// directory (internal/recording); this table holds what the Recordings page
// lists. A recording outlives its deck: deleting a deck keeps its recordings,
// with the title they were made under.

const recordingsSchema = `
CREATE TABLE IF NOT EXISTS recordings (
  id          TEXT PRIMARY KEY,
  deck_id     TEXT NOT NULL,
  deck_title  TEXT NOT NULL,
  user_id     TEXT NOT NULL DEFAULT '',
  username    TEXT NOT NULL DEFAULT '',
  voice       TEXT NOT NULL DEFAULT '',
  status      TEXT NOT NULL,
  mime        TEXT NOT NULL DEFAULT '',
  size        INTEGER NOT NULL DEFAULT 0,
  duration_ms INTEGER NOT NULL DEFAULT 0,
  note        TEXT NOT NULL DEFAULT '',
  created_at  TEXT NOT NULL,
  finished_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS recordings_deck ON recordings(deck_id);
`

// Recording statuses.
const (
	RecordingActive  = "recording" // being made now
	RecordingDone    = "done"      // the run ended and the file is complete
	RecordingPartial = "partial"   // stopped early (crash, restart, storage cap): the file holds what was recorded
	RecordingFailed  = "failed"    // nothing usable was recorded
)

type Recording struct {
	ID         string    `json:"id"`
	DeckID     string    `json:"deckId"`
	DeckTitle  string    `json:"deckTitle"`
	UserID     string    `json:"-"`
	Username   string    `json:"username,omitempty"`
	Voice      string    `json:"voice,omitempty"`
	Status     string    `json:"status"`
	MIME       string    `json:"mime"`
	Size       int64     `json:"size"`
	DurationMs int64     `json:"durationMs"`
	Note       string    `json:"note,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	FinishedAt time.Time `json:"finishedAt,omitzero"`
}

func (s *Store) ensureRecordings(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, recordingsSchema)
	return err
}

const recCols = `id,deck_id,deck_title,user_id,username,voice,status,mime,size,duration_ms,note,created_at,finished_at`

func scanRecording(sc interface{ Scan(...any) error }) (*Recording, error) {
	var r Recording
	var created, finished string
	if err := sc.Scan(&r.ID, &r.DeckID, &r.DeckTitle, &r.UserID, &r.Username, &r.Voice, &r.Status, &r.MIME, &r.Size, &r.DurationMs, &r.Note, &created, &finished); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	r.CreatedAt = parseTime(created)
	if finished != "" {
		r.FinishedAt = parseTime(finished)
	}
	return &r, nil
}

// SaveRecording inserts or updates a recording's row.
func (s *Store) SaveRecording(ctx context.Context, r *Recording) error {
	if err := s.ensureRecordings(ctx); err != nil {
		return err
	}
	finished := ""
	if !r.FinishedAt.IsZero() {
		finished = r.FinishedAt.UTC().Format(time.RFC3339Nano)
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO recordings(`+recCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET deck_title=excluded.deck_title, status=excluded.status, mime=excluded.mime, size=excluded.size,
 duration_ms=excluded.duration_ms, note=excluded.note, finished_at=excluded.finished_at`,
		r.ID, r.DeckID, r.DeckTitle, r.UserID, r.Username, r.Voice, r.Status, r.MIME, r.Size, r.DurationMs, r.Note, r.CreatedAt.UTC().Format(time.RFC3339Nano), finished)
	return err
}

func (s *Store) GetRecording(ctx context.Context, id string) (*Recording, error) {
	if err := s.ensureRecordings(ctx); err != nil {
		return nil, err
	}
	return scanRecording(s.db.QueryRowContext(ctx, `SELECT `+recCols+` FROM recordings WHERE id=?`, id))
}

// Recordings lists every recording, newest first.
func (s *Store) Recordings(ctx context.Context) ([]*Recording, error) {
	if err := s.ensureRecordings(ctx); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+recCols+` FROM recordings ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Recording{}
	for rows.Next() {
		r, err := scanRecording(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteRecording(ctx context.Context, id string) error {
	if err := s.ensureRecordings(ctx); err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM recordings WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrNotFound
	}
	return nil
}
