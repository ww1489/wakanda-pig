package appearance

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// Preferences is what a Store saves: the theme and the wallpaper path,
// which copied themes leave out.
type Preferences struct {
	Config    Config `json:"config"`
	Wallpaper string `json:"wallpaper,omitempty"`
}

// Store holds the preferences and, when it has a directory, saves them to
// appearance.json there beside the wallpaper copies it owns. Each change
// rewrites only the field it owns, from the state held under one lock, so
// concurrent changes never undo each other. Only one process may use a
// directory at a time.
type Store struct {
	dir string // empty keeps the preferences for this run only

	mu    sync.Mutex
	prefs Preferences
}

// NewMemoryStore returns a store that keeps the preferences for this run.
func NewMemoryStore() *Store { return &Store{prefs: Preferences{Config: Default()}} }

// Open returns the store for dir. If the saved preferences cannot be read,
// the store starts from the defaults and reports why. The unreadable file is
// left as it is until the next change replaces it.
func Open(dir string) (s *Store, loadErr error) {
	s = &Store{dir: dir, prefs: Preferences{Config: Default()}}
	prefs, err := readPreferences(s.path())
	if err == nil {
		s.prefs = prefs
	}
	return s, err
}

func (s *Store) path() string { return filepath.Join(s.dir, "appearance.json") }

// Persistent reports whether changes outlast this run.
func (s *Store) Persistent() bool { return s.dir != "" }

// Preferences returns the committed preferences.
func (s *Store) Preferences() Preferences {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prefs
}

// SaveConfig commits c and keeps the wallpaper. An invalid config or a
// failed write changes nothing.
func (s *Store) SaveConfig(c Config) error {
	c, err := c.normalized()
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.commit(Preferences{Config: c, Wallpaper: s.prefs.Wallpaper})
}

// commit saves p and then makes it current. The caller holds s.mu.
func (s *Store) commit(p Preferences) error {
	if s.dir != "" {
		b, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if err := writeFile(s.path(), b); err != nil {
			return err
		}
	}
	s.prefs = p
	return nil
}

func readPreferences(path string) (Preferences, error) {
	b, err := readFile(path, maxBytes)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return Preferences{Config: Default()}, nil
	case errors.Is(err, errTooLarge):
		return Preferences{}, errors.New("appearance preferences exceed 64 KiB")
	case err != nil:
		return Preferences{}, err
	}
	var saved struct {
		Config    jsontext.Value `json:"config"`
		Wallpaper string         `json:"wallpaper"`
	}
	if err := decodeStrict(b, &saved); err != nil {
		return Preferences{}, err
	}
	c, err := Parse(string(saved.Config))
	if err != nil {
		return Preferences{}, err
	}
	return Preferences{Config: c, Wallpaper: saved.Wallpaper}, nil
}

var (
	errTooLarge   = errors.New("file too large")
	errNotRegular = errors.New("not a regular file")
)

// readFile reads the regular file at path if it holds at most limit bytes.
func readFile(path string, limit int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errNotRegular
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err == nil && len(data) > limit {
		err = errTooLarge
	}
	return data, err
}

// writeFile replaces path with data through a synced temporary file in the
// same directory, so an interrupted write never leaves a partial file under
// the final name. Windows does not promise that the final rename is atomic.
func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
