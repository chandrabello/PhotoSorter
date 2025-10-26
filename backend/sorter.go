package backend

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Sorter struct {
	ctx context.Context
}

func NewSorter() *Sorter {
	return &Sorter{}
}

func (s *Sorter) Startup(ctx context.Context) {
	s.ctx = ctx
	fmt.Println("✅ Backend Sorter инициализирован")
}

// Методы для GUI
// SortPhotos — основной метод
func (s *Sorter) SortPhotos(srcDir, dstDir string, move bool) string {
	logs := []string{}
	addLog := func(msg string) {
		log.Println(msg)
		logs = append(logs, msg)
	}

	addLog(fmt.Sprintf("📁 Исходная папка: %s", srcDir))
	addLog(fmt.Sprintf("📁 Папка назначения: %s", dstDir))
	addLog(fmt.Sprintf("Режим: %s", ternary(move, "перемещение", "копирование")))

	if srcDir == "" || dstDir == "" {
		return "❌ Не выбраны папки."
	}

	logFile, err := os.OpenFile(filepath.Join(dstDir, "photosort.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		addLog(fmt.Sprintf("❌ Не удалось создать лог: %v", err))
	}
	defer logFile.Close()

	total := 0
	copied := 0
	skipped := 0
	errorsCount := 0

	err = filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			addLog(fmt.Sprintf("⚠️ Ошибка при обходе %s: %v", path, err))
			errorsCount++
			return nil
		}
		if d.IsDir() {
			return nil
		}

		total++

		// Пропускаем файлы, не являющиеся изображениями
		if !isImageFile(path) {
			skipped++
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			addLog(fmt.Sprintf("Ошибка открытия: %s", path))
			errorsCount++
			return nil
		}
		defer f.Close()

		// Определяем год и дату файла
		year := extractYear(f, path)
		fileDate := extractDateTime(f, path) // новая функция для точного времени

		targetDir := filepath.Join(dstDir, strconv.Itoa(year))
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			addLog(fmt.Sprintf("Ошибка создания папки: %v", err))
			errorsCount++
			return nil
		}

		dstFile := safeName(targetDir, filepath.Base(path))

		if move {
			err = os.Rename(path, dstFile)
			if err != nil {
				err = copyFile(path, dstFile)
				if err == nil {
					_ = os.Remove(path)
				}
			}
		} else {
			err = copyFile(path, dstFile)
		}

		if err != nil {
			addLog(fmt.Sprintf("❌ Ошибка копирования: %s → %s (%v)", path, dstFile, err))
			errorsCount++
			return nil
		}

		// Запись в лог-файл
		logLine := fmt.Sprintf("%s | %s | %s | %s\n",
			time.Now().Format("2006-01-02 15:04:05"),
			path,
			fileDate.Format("2006-01-02 15:04:05"),
			filepath.Base(dstFile),
		)
		_, _ = logFile.WriteString(logLine)

		addLog(fmt.Sprintf("✅ %s → %s", filepath.Base(path), strconv.Itoa(year)))
		copied++
		return nil
	})

	if err != nil {
		addLog(fmt.Sprintf("⚠️ Ошибка обхода: %v", err))
	}

	addLog("---- РЕЗУЛЬТАТ ----")
	addLog(fmt.Sprintf("Всего файлов: %d", total))
	addLog(fmt.Sprintf("Скопировано/перемещено: %d", copied))
	addLog(fmt.Sprintf("Пропущено: %d", skipped))
	addLog(fmt.Sprintf("Ошибок: %d", errorsCount))

	return strings.Join(logs, "\n")
}

// SelectSourceDir — открывает диалог выбора исходной папки
func (s *Sorter) SelectSourceDir() (string, error) {
	if s.ctx == nil {
		return "", fmt.Errorf("контекст не инициализирован")
	}
	dir, err := runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{
		Title: "Выберите исходную папку",
	})
	if err != nil {
		return "", fmt.Errorf("ошибка выбора папки: %v", err)
	}
	fmt.Printf("Выбрана исходная папка: %s\n", dir)
	return dir, nil
}

// SelectDestDir — открывает диалог выбора папки назначения
func (s *Sorter) SelectDestDir() (string, error) {
	if s.ctx == nil {
		return "", fmt.Errorf("контекст не инициализирован")
	}

	fmt.Println("Открытие диалога выбора целевой папки...")
	dir, err := runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{
		Title: "Выберите целевую папку для сортировки",
	})
	if err != nil {
		return "", fmt.Errorf("ошибка выбора папки: %v", err)
	}

	fmt.Printf("Выбрана целевая папка: %s\n", dir)
	return dir, nil
}

// ---------- ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ----------

func isImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".tif", ".tiff", ".bmp", ".gif", ".heic":
		return true
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	ct := http.DetectContentType(head[:n])
	return strings.HasPrefix(ct, "image/")
}

func extractYear(f *os.File, path string) int {
	defer f.Seek(0, io.SeekStart)
	if x, err := exif.Decode(f); err == nil {
		if t, err := x.DateTime(); err == nil {
			return t.Year()
		}
		if tag, err := x.Get(exif.DateTimeOriginal); err == nil && tag != nil {
			if s, err := tag.StringVal(); err == nil {
				if t, err := time.Parse("2006:01:02 15:04:05", s); err == nil {
					return t.Year()
				}
			}
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		return time.Now().Year()
	}
	return info.ModTime().Year()
}

// Возвращает полную дату и время создания файла
func extractDateTime(f *os.File, path string) time.Time {
	defer f.Seek(0, io.SeekStart)
	if x, err := exif.Decode(f); err == nil {
		if t, err := x.DateTime(); err == nil {
			return t
		}
		if tag, err := x.Get(exif.DateTimeOriginal); err == nil && tag != nil {
			if s, err := tag.StringVal(); err == nil {
				if t, err := time.Parse("2006:01:02 15:04:05", s); err == nil {
					return t
				}
			}
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		return time.Now()
	}
	return info.ModTime()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}

	info, _ := os.Stat(src)
	_ = os.Chtimes(dst, info.ModTime(), info.ModTime())
	return nil
}

func safeName(dir, base string) string {
	dst := filepath.Join(dir, base)
	if _, err := os.Stat(dst); os.IsNotExist(err) {
		return dst
	}
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	for i := 1; i < 10000; i++ {
		newName := fmt.Sprintf("%s_%d%s", name, i, ext)
		newPath := filepath.Join(dir, newName)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s_%d%s", name, time.Now().UnixNano(), ext))
}

func ternary(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
