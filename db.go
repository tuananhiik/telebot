package main

import (
	"database/sql"
	"time"
)

type Series struct {
	ID                  int64
	ChatID              int64
	Link                string
	Provider            string
	Title               string
	CurrentEpisode      int
	TotalEpisodes       int
	LastNotifiedEpisode int
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type SeriesRepository struct {
	db *sql.DB
}

func newSeriesRepository(db *sql.DB) *SeriesRepository {
	return &SeriesRepository{db: db}
}

func initDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	schema := `
CREATE TABLE IF NOT EXISTS series (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	chat_id INTEGER NOT NULL,
	link TEXT NOT NULL,
	provider TEXT NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	current_episode INTEGER NOT NULL DEFAULT 0,
	total_episodes INTEGER NOT NULL DEFAULT 0,
	last_notified_episode INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_series_chat_link ON series(chat_id, link);
CREATE INDEX IF NOT EXISTS idx_series_chat ON series(chat_id);
`

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func (r *SeriesRepository) GetByChatAndLink(chatID int64, link string) (*Series, error) {
	const q = `SELECT id, chat_id, link, provider, title, current_episode, total_episodes, last_notified_episode, created_at, updated_at
FROM series WHERE chat_id = ? AND link = ?`

	row := r.db.QueryRow(q, chatID, link)
	var s Series
	if err := row.Scan(
		&s.ID,
		&s.ChatID,
		&s.Link,
		&s.Provider,
		&s.Title,
		&s.CurrentEpisode,
		&s.TotalEpisodes,
		&s.LastNotifiedEpisode,
		&s.CreatedAt,
		&s.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *SeriesRepository) GetByID(id int64) (*Series, error) {
	const q = `SELECT id, chat_id, link, provider, title, current_episode, total_episodes, last_notified_episode, created_at, updated_at
FROM series WHERE id = ?`

	row := r.db.QueryRow(q, id)
	var s Series
	if err := row.Scan(
		&s.ID,
		&s.ChatID,
		&s.Link,
		&s.Provider,
		&s.Title,
		&s.CurrentEpisode,
		&s.TotalEpisodes,
		&s.LastNotifiedEpisode,
		&s.CreatedAt,
		&s.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *SeriesRepository) ListByChat(chatID int64) ([]Series, error) {
	const q = `SELECT id, chat_id, link, provider, title, current_episode, total_episodes, last_notified_episode, created_at, updated_at
FROM series WHERE chat_id = ? ORDER BY created_at ASC`

	rows, err := r.db.Query(q, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Series
	for rows.Next() {
		var s Series
		if err := rows.Scan(
			&s.ID,
			&s.ChatID,
			&s.Link,
			&s.Provider,
			&s.Title,
			&s.CurrentEpisode,
			&s.TotalEpisodes,
			&s.LastNotifiedEpisode,
			&s.CreatedAt,
			&s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}

func (r *SeriesRepository) ListAll() ([]Series, error) {
	const q = `SELECT id, chat_id, link, provider, title, current_episode, total_episodes, last_notified_episode, created_at, updated_at
FROM series ORDER BY chat_id, created_at ASC`

	rows, err := r.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Series
	for rows.Next() {
		var s Series
		if err := rows.Scan(
			&s.ID,
			&s.ChatID,
			&s.Link,
			&s.Provider,
			&s.Title,
			&s.CurrentEpisode,
			&s.TotalEpisodes,
			&s.LastNotifiedEpisode,
			&s.CreatedAt,
			&s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}

func (r *SeriesRepository) Insert(s *Series) error {
	now := time.Now().UTC()
	s.CreatedAt = now
	s.UpdatedAt = now

	const q = `INSERT INTO series (chat_id, link, provider, title, current_episode, total_episodes, last_notified_episode, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := r.db.Exec(q,
		s.ChatID,
		s.Link,
		s.Provider,
		s.Title,
		s.CurrentEpisode,
		s.TotalEpisodes,
		s.LastNotifiedEpisode,
		s.CreatedAt,
		s.UpdatedAt,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		s.ID = id
	}
	return nil
}

func (r *SeriesRepository) Update(s *Series) error {
	s.UpdatedAt = time.Now().UTC()

	const q = `UPDATE series
SET provider = ?, title = ?, current_episode = ?, total_episodes = ?, last_notified_episode = ?, updated_at = ?
WHERE id = ?`

	_, err := r.db.Exec(q,
		s.Provider,
		s.Title,
		s.CurrentEpisode,
		s.TotalEpisodes,
		s.LastNotifiedEpisode,
		s.UpdatedAt,
		s.ID,
	)
	return err
}

func (r *SeriesRepository) Delete(id int64) error {
	const q = `DELETE FROM series WHERE id = ?`
	_, err := r.db.Exec(q, id)
	return err
}
