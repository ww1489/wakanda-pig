package appearance

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"

	// The formats ReadWallpaper accepts.
	_ "image/jpeg"
	_ "image/png"
)

const maxWallpaperBytes = 20 << 20

// ReadWallpaper reads an image the app accepts as a wallpaper: a PNG or
// JPEG of at most 20 MB, at least 1024×576, at most 8192 on its longest side
// and 32 million pixels. Its errors are messages for the user.
func ReadWallpaper(path string) ([]byte, error) {
	data, err := readFile(path, maxWallpaperBytes)
	if errors.Is(err, errTooLarge) || errors.Is(err, errNotRegular) {
		return nil, errors.New("请选择不超过 20 MB 的图片文件")
	}
	if err != nil {
		return nil, err
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") {
		return nil, errors.New("请选择 PNG 或 JPEG 图片")
	}
	if config.Width < 1024 || config.Height < 576 || config.Width > 8192 || config.Height > 8192 || config.Width*config.Height > 32_000_000 {
		return nil, errors.New("图片至少为 1024×576，最长边不超过 8192，总像素不超过 3200 万")
	}
	return data, nil
}

// A wallpaper copy is named by the digest of its contents, so selecting the
// same image again reuses the copy, and a file whose contents do not match
// its name is not one the store wrote.
var copyName = regexp.MustCompile(`^wallpaper-[0-9a-f]{24}\.img$`)

func wallpaperCopyName(data []byte) string {
	digest := sha256.Sum256(data)
	return fmt.Sprintf("wallpaper-%x.img", digest[:12])
}

// SetWallpaper makes data, read from source, the wallpaper and returns the
// previous wallpaper path for DiscardWallpaper. A persistent store saves its
// own copy, so the source may later move or change. A failed save keeps the
// previous wallpaper and removes the copy it made.
func (s *Store) SetWallpaper(source string, data []byte) (previous string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path, created := source, false
	if s.dir != "" {
		path = filepath.Join(s.dir, wallpaperCopyName(data))
		if created, err = saveCopy(path, data); err != nil {
			return "", err
		}
	}
	previous = s.prefs.Wallpaper
	if err := s.commit(Preferences{Config: s.prefs.Config, Wallpaper: path}); err != nil {
		if created {
			err = errors.Join(err, os.Remove(path))
		}
		return "", err
	}
	return previous, nil
}

// RemoveWallpaper clears the wallpaper and returns the previous path for
// DiscardWallpaper.
func (s *Store) RemoveWallpaper() (previous string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	previous = s.prefs.Wallpaper
	if err := s.commit(Preferences{Config: s.prefs.Config}); err != nil {
		return "", err
	}
	return previous, nil
}

// DiscardWallpaper deletes path if it is a copy this store wrote that the
// preferences no longer use. Every other file, including the user's
// original images, stays.
func (s *Store) DiscardWallpaper(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := filepath.Base(path)
	if s.dir == "" || path == s.prefs.Wallpaper || path != filepath.Join(s.dir, name) || !copyName.MatchString(name) {
		return nil
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	data, err := readFile(path, maxWallpaperBytes)
	if errors.Is(err, errTooLarge) {
		return nil
	}
	if err != nil {
		return err
	}
	if wallpaperCopyName(data) != name {
		return nil
	}
	return os.Remove(path)
}

// saveCopy writes data to path unless an identical copy is already there.
// It reports whether path did not exist before. A damaged copy, one whose
// contents do not match its name, is replaced.
func saveCopy(path string, data []byte) (created bool, err error) {
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return true, writeFile(path, data)
	case err != nil:
		return false, err
	case !info.Mode().IsRegular():
		return false, errors.New("壁纸存储路径被占用")
	}
	if existing, err := readFile(path, maxWallpaperBytes); err == nil && bytes.Equal(existing, data) {
		return false, nil
	}
	return false, writeFile(path, data)
}
