package jmap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// FileSessionCache stores JMAP session responses on disk, keyed by token hash.
type FileSessionCache struct {
	Dir string
}

// DefaultSessionCache returns the default on-disk session cache.
func DefaultSessionCache() (*FileSessionCache, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory for session cache: %w", err)
	}
	return &FileSessionCache{Dir: filepath.Join(home, ".fastmail", "session-cache")}, nil
}

func (c *FileSessionCache) filePath(token string) string {
	sum := sha256.Sum256([]byte(token))
	return filepath.Join(c.Dir, hex.EncodeToString(sum[:])+".json")
}

// Load returns a cached session for the token.
func (c *FileSessionCache) Load(token string) (*Session, error) {
	data, err := os.ReadFile(c.filePath(token))
	if err != nil {
		return nil, err
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}
	return &session, nil
}

// Save persists a session for the token.
func (c *FileSessionCache) Save(token string, session *Session) error {
	if err := os.MkdirAll(c.Dir, 0700); err != nil {
		return fmt.Errorf("failed to create session cache directory: %w", err)
	}

	f, err := os.OpenFile(c.filePath(token), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to open session cache for writing: %w", err)
	}
	defer f.Close()

	if err := json.NewEncoder(f).Encode(session); err != nil {
		return fmt.Errorf("failed to write session cache: %w", err)
	}
	return nil
}

// Delete removes the cached session for the token.
func (c *FileSessionCache) Delete(token string) error {
	err := os.Remove(c.filePath(token))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// CachedSessionFetcher wraps a session fetcher with an on-disk cache.
type CachedSessionFetcher struct {
	Cache   *FileSessionCache
	Fetcher SessionFetcher
}

// FetchSession loads a session from cache when available, otherwise fetches
// and caches a fresh session response.
func (f *CachedSessionFetcher) FetchSession(token string) (*Session, error) {
	if f.Cache != nil {
		session, err := f.Cache.Load(token)
		if err == nil {
			return session, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			_ = f.Cache.Delete(token)
		}
	}

	fetcher := f.Fetcher
	if fetcher == nil {
		fetcher = &HTTPSessionFetcher{}
	}

	session, err := fetcher.FetchSession(token)
	if err != nil {
		if f.Cache != nil && isAuthFailureError(err) {
			_ = f.Cache.Delete(token)
		}
		return nil, err
	}

	if f.Cache != nil {
		_ = f.Cache.Save(token, session)
	}
	return session, nil
}
