package appearance

import (
	"bytes"
	"encoding/json/v2"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// writeImage writes a uniform gray PNG of the given size and returns its bytes.
func writeImage(t *testing.T, path string, width, height int, shade uint8) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, width, height), color.Palette{color.Gray{Y: shade}})
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func writeWallpaper(t *testing.T, path string, shade uint8) []byte {
	t.Helper()
	return writeImage(t, path, 1024, 576, shade)
}

func requireFile(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if want == nil && os.IsNotExist(err) {
		return
	}
	if err != nil || want == nil || !bytes.Equal(got, want) {
		t.Fatalf("unexpected contents at %s (read error: %v)", path, err)
	}
}

func open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// setWallpaper reads source and makes it the wallpaper, deleting the
// previous copy as the app does.
func setWallpaper(t *testing.T, s *Store, source string) {
	t.Helper()
	data, err := ReadWallpaper(source)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := s.SetWallpaper(source, data)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DiscardWallpaper(previous); err != nil {
		t.Fatal(err)
	}
}

func TestPreferencesPersistence(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested")
	s := open(t, dir)
	if s.Preferences() != (Preferences{Config: Default()}) || !s.Persistent() {
		t.Fatalf("missing preferences: %+v", s.Preferences())
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("opening created the directory")
	}
	c := Default()
	c.Theme = ModeDark
	if err := s.SaveConfig(c); err != nil {
		t.Fatal(err)
	}
	c.ThemePackID = "codex-graphite"
	if err := s.SaveConfig(c); err != nil {
		t.Fatal("replace:", err)
	}
	if got := open(t, dir).Preferences(); got.Config != c {
		t.Fatalf("restart: %+v", got)
	}
	if runtime.GOOS != "windows" {
		for file, perm := range map[string]os.FileMode{dir: 0o700, s.path(): 0o600} {
			info, err := os.Stat(file)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm()&^perm != 0 {
				t.Errorf("%s permissions: %v", file, info.Mode().Perm())
			}
		}
	}
	saved, err := os.ReadFile(s.path())
	if err != nil {
		t.Fatal(err)
	}
	bad := c
	bad.Theme = "no"
	if err := s.SaveConfig(bad); err == nil {
		t.Fatal("saved an invalid theme")
	}
	if now, err := os.ReadFile(s.path()); err != nil || !bytes.Equal(now, saved) || s.Preferences().Config != c {
		t.Fatal("a rejected save changed the preferences", err)
	}
}

func TestCorruptPreferencesStayUntouched(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "appearance.json")
	for _, raw := range []string{`{`, `{}`, `{"config":null}`, `{"config":{"version":5}}`, `{"config":{}} trailing`, `{"config":{},"wallpaper":null}`, strings.Repeat(" ", 65536) + `{"config":{}}`} {
		if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		s, err := Open(dir)
		if err == nil || s.Preferences() != (Preferences{Config: Default()}) {
			t.Fatalf("corrupt preferences %.40q: %+v, %v", raw, s.Preferences(), err)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != raw {
			t.Fatal("opening changed the corrupt file", err)
		}
	}
}

func TestFailedSaveLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "appearance.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	s, _ := Open(dir)
	if err := s.SaveConfig(Default()); err == nil {
		t.Fatal("replaced a directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || !entries[0].IsDir() {
		t.Fatal("a temporary file leaked or the directory changed", entries, err)
	}
}

func TestWallpaperLifecycle(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	sourceA := filepath.Join(dir, "source-a.png")
	sourceB := filepath.Join(t.TempDir(), "source-b.png")
	dataA := writeWallpaper(t, sourceA, 10)
	dataB := writeWallpaper(t, sourceB, 20)
	setWallpaper(t, s, sourceA)
	copyA := s.Preferences().Wallpaper
	stamp := time.Unix(1234567800, 0)
	if err := os.Chtimes(copyA, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	setWallpaper(t, s, sourceA)
	if info, err := os.Stat(copyA); err != nil || s.Preferences().Wallpaper != copyA || !info.ModTime().Equal(stamp) {
		t.Fatal("selecting the same image must reuse its unmodified copy", err)
	}
	setWallpaper(t, s, sourceB)
	copyB := s.Preferences().Wallpaper
	requireFile(t, copyA, nil)
	requireFile(t, copyB, dataB)

	s = open(t, dir)
	if s.Preferences().Wallpaper != copyB {
		t.Fatal("restart did not restore the replacement")
	}
	previous, err := s.RemoveWallpaper()
	if err != nil || s.DiscardWallpaper(previous) != nil {
		t.Fatal(err)
	}
	requireFile(t, copyB, nil)
	requireFile(t, sourceA, dataA)
	requireFile(t, sourceB, dataB)
	if open(t, dir).Preferences().Wallpaper != "" {
		t.Fatal("removal was not saved")
	}
}

func TestWallpaperRollback(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	first := filepath.Join(dir, "first.png")
	original := writeWallpaper(t, first, 5)
	setWallpaper(t, s, first)
	before := s.Preferences()
	source := filepath.Join(dir, "new.png")
	data := writeWallpaper(t, source, 10)
	stored := filepath.Join(dir, wallpaperCopyName(data))
	if err := os.Remove(s.path()); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(s.path(), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, preexisting := range []bool{false, true} {
		if preexisting {
			if err := os.WriteFile(stored, data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.SetWallpaper(source, data); err == nil {
			t.Fatal("expected the save to fail")
		}
		if preexisting {
			requireFile(t, stored, data)
		} else {
			requireFile(t, stored, nil)
		}
		if _, err := s.RemoveWallpaper(); err == nil {
			t.Fatal("expected the removal to fail")
		}
		if s.Preferences() != before {
			t.Fatal("a failed save changed the wallpaper")
		}
		requireFile(t, before.Wallpaper, original)
		requireFile(t, source, data)
	}
}

func TestDamagedCopyIsReplaced(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(t.TempDir(), "source.png")
	data := writeWallpaper(t, source, 30)
	stored := filepath.Join(dir, wallpaperCopyName(data))
	if err := os.WriteFile(stored, data[:len(data)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	s := open(t, dir)
	setWallpaper(t, s, source)
	if s.Preferences().Wallpaper != stored {
		t.Fatal("the wallpaper does not use its copy")
	}
	requireFile(t, stored, data)
}

func TestDiscardKeepsFilesTheStoreDidNotWrite(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "personal.png")
	data := writeWallpaper(t, source, 17)
	for _, path := range []string{source, filepath.Join(t.TempDir(), wallpaperCopyName(data)), filepath.Join(dir, "wallpaper-000000000000000000000000.img")} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		saved, err := json.Marshal(Preferences{Config: Default(), Wallpaper: path})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "appearance.json"), saved, 0o600); err != nil {
			t.Fatal(err)
		}
		s := open(t, dir)
		if s.Preferences().Wallpaper != path {
			t.Fatal("the test wallpaper was not restored")
		}
		previous, err := s.RemoveWallpaper()
		if err != nil || s.DiscardWallpaper(previous) != nil {
			t.Fatal(err)
		}
		requireFile(t, path, data)
	}
}

func TestConcurrentChangesKeepEachOther(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.png")
	data := writeWallpaper(t, source, 40)
	s := open(t, dir)
	c := Default()
	c.Theme = ModeDark
	var wg sync.WaitGroup
	wg.Go(func() {
		if _, err := s.SetWallpaper(source, data); err != nil {
			t.Error(err)
		}
	})
	if err := s.SaveConfig(c); err != nil {
		t.Error(err)
	}
	wg.Wait()
	want := Preferences{Config: c, Wallpaper: filepath.Join(dir, wallpaperCopyName(data))}
	if got := open(t, dir).Preferences(); got != want {
		t.Fatalf("one change undid the other: %+v", got)
	}
}

func TestMemoryStoreUsesTheSource(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source.png")
	data := writeWallpaper(t, source, 50)
	s := NewMemoryStore()
	previous, err := s.SetWallpaper(source, data)
	if err != nil || previous != "" || s.Persistent() || s.Preferences().Wallpaper != source {
		t.Fatalf("memory store: %+v, %v", s.Preferences(), err)
	}
	if err := s.DiscardWallpaper(source); err != nil {
		t.Fatal(err)
	}
	requireFile(t, source, data)
}

func TestReadWallpaperRejectsUnsupportedFiles(t *testing.T) {
	dir := t.TempDir()
	small := filepath.Join(dir, "small.png")
	writeImage(t, small, 1023, 576, 0)
	text := filepath.Join(dir, "text.png")
	if err := os.WriteFile(text, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{small, text, dir, filepath.Join(dir, "missing.png")} {
		if _, err := ReadWallpaper(path); err == nil {
			t.Errorf("accepted %s", filepath.Base(path))
		}
	}
}
