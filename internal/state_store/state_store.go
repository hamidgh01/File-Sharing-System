package state_store

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type status string

const (
	StatusDownloading status = "Downloading"
	StatusPaused      status = "Paused"
	StatusCompleted   status = "Completed"
)

type DownloadState struct {
	ID           int64
	FileName     string
	HostAddr     string
	TotalSize    uint64
	Downloaded   uint64
	Status       status
	LastModified time.Time
}

type StateStore struct {
	db *sql.DB
	mu sync.Mutex
}

func OpenStateStore(path string) (*StateStore, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("error while making directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("error while opening: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error while pinging: %w", err)
	}

	s := &StateStore{db: db}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS download_states (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			file_name TEXT NOT NULL,
			host_addr TEXT NOT NULL,
			total_size INTEGER NOT NULL,
			downloaded INTEGER NOT NULL,
			status TEXT NOT NULL,
			last_modified INTEGER NOT NULL,

			UNIQUE(file_name, host_addr)
		)`,
	)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("error while creating table: %w", err)
	}

	log.Printf("state store opened successfully (path: '%s')\n", path)
	return s, nil
}

func (s *StateStore) Close() {
	_ = s.db.Close()
}

func (s *StateStore) Upsert(state DownloadState) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	result, err := s.db.Exec(
		`INSERT INTO download_states (file_name, host_addr, total_size, downloaded, status, last_modified)
		VALUES(?, ?, ?, ?, ?, ?)
		ON CONFLICT(file_name, host_addr) DO UPDATE SET
			total_size=excluded.total_size,
			downloaded=excluded.downloaded,
			status=excluded.status,
			last_modified=excluded.last_modified`,
		state.FileName,
		state.HostAddr,
		state.TotalSize,
		state.Downloaded,
		state.Status,
		time.Now().Unix(),
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (s *StateStore) Get(id int64) (DownloadState, error) {
	var dlState DownloadState
	var unixTime int64

	err := s.db.QueryRow(
		`SELECT id, file_name, host_addr, total_size, downloaded, status, last_modified
		FROM download_states
		WHERE id=?`,
		id,
	).Scan(
		&dlState.ID,
		&dlState.FileName,
		&dlState.HostAddr,
		&dlState.TotalSize,
		&dlState.Downloaded,
		&dlState.Status,
		&unixTime,
	)

	dlState.LastModified = time.Unix(unixTime, 0)

	return dlState, err
}

func (s *StateStore) GetIfExist(fileName, hostAddr string) (bool, DownloadState, error) {
	var dlState DownloadState
	var unixTime int64

	err := s.db.QueryRow(
		`SELECT id, file_name, host_addr, total_size, downloaded, status, last_modified
		FROM download_states
		WHERE file_name=? AND host_addr=?`,
		fileName, hostAddr,
	).Scan(
		&dlState.ID,
		&dlState.FileName,
		&dlState.HostAddr,
		&dlState.TotalSize,
		&dlState.Downloaded,
		&dlState.Status,
		&unixTime,
	)

	if err == nil {
		dlState.LastModified = time.Unix(unixTime, 0)
		return true, dlState, nil
	} else if IsNotFound(err) {
		return false, dlState, nil
	}
	// else: there's an unknown error
	return false, dlState, err
}

func (s *StateStore) GetList(status ...status) ([]DownloadState, error) {
	var err error
	var rows *sql.Rows

	if len(status) == 0 {
		rows, err = s.db.Query(
			`SELECT id, file_name, host_addr, total_size, downloaded, status, last_modified
			FROM download_states
			ORDER BY last_modified`,
		)
	} else {
		rows, err = s.db.Query(
			`SELECT id, file_name, host_addr, total_size, downloaded, status, last_modified
			FROM download_states
			WHERE status = ?
			ORDER BY last_modified`,
			status[0],
		)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dlStateList []DownloadState
	for rows.Next() {
		var st DownloadState
		var unixTime int64

		err := rows.Scan(
			&st.ID,
			&st.FileName,
			&st.HostAddr,
			&st.TotalSize,
			&st.Downloaded,
			&st.Status,
			&unixTime,
		)
		if err != nil {
			return nil, err
		}

		st.LastModified = time.Unix(unixTime, 0)
		dlStateList = append(dlStateList, st)
	}

	return dlStateList, rows.Err()
}

func (s *StateStore) Delete(id int64) error {
	s.mu.Lock()
	result, err := s.db.Exec("DELETE FROM download_states WHERE id=?", id)
	s.mu.Unlock()

	if err != nil {
		return err
	}

	n, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if n == 0 {
		return fmt.Errorf("there is not any file with id=%d (nothing changed)", id)
	}

	return nil
}

func (s *StateStore) DeleteGroup(status ...status) error {
	query := "DELETE FROM download_states"
	var err error

	s.mu.Lock()
	if len(status) == 0 {
		_, err = s.db.Exec(query) // -a , --all : delete everything
	} else {
		query = fmt.Sprint(query, " WHERE status = ?")
		_, err = s.db.Exec(query, status[0])
	}
	s.mu.Unlock()

	return err
}

func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
