package backend

import (
	"context"
	"fmt"
	"io"
	"log"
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

	startTime := time.Now()
	total := 0
	copied := 0
	skipped := 0
	errorsCount := 0
	imagesCount := 0
	videosCount := 0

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

		// Пропускаем файлы, не являющиеся медиа
		isImg, isVid := isMediaFile(path)
		if !isImg && !isVid {
			skipped++
			return nil
		}

		if isImg {
			imagesCount++
		} else if isVid {
			videosCount++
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
		var fileDate time.Time
		if isImg {
			fileDate = extractDateTime(f, path)
		} else {
			info, _ := os.Stat(path)
			fileDate = info.ModTime()
		}
		f.Close()

		targetDir := filepath.Join(dstDir, strconv.Itoa(year))
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			addLog(fmt.Sprintf("Ошибка создания папки: %v", err))
			errorsCount++
			return nil
		}

		dstFile := safeName(targetDir, filepath.Base(path))

		operation := "cp"

		if move {
			err = os.Rename(path, dstFile) // Пытаемся переименовать вместо cp-mv
			if err != nil {
				err = copyFile(path, dstFile) // Если не получилось переименовать-  копируем
				if err == nil {
					removeErr := os.Remove(path)
					if removeErr != nil {
						addLog(fmt.Sprintf("⚠️ Не удалось удалить исходный файл: %s (%v)", path, removeErr))
					}
				}
			}
			if err == nil {
				operation = "mv"
			}
		} else {
			err = copyFile(path, dstFile)
			if err == nil {
				operation = "cp"
			}
		}

		fileType := "IMG"
		if isVid {
			fileType = "VID"
		}

		if err != nil {
			addLog(fmt.Sprintf("❌ Ошибка %s: %s → %s  %s (%v)", operation, path, fileType, dstFile, err)) // Форируем переменные в файле лога.
			errorsCount++
			return nil
		}

		// Запись в лог-файл
		logLine := fmt.Sprintf("%s | %s | %s  | %s | %s | %s\n",
			time.Now().Format("2006-01-02 15:04:05"),
			operation,
			path,
			fileDate.Format("2006-01-02 15:04:05"),
			filepath.Base(dstFile),
			fileType,
		)
		_, _ = logFile.WriteString(logLine)

		//addLog(fmt.Sprintf("✅ %s → %s", filepath.Base(path), strconv.Itoa(year)))
		copied++
		return nil
	})

	if err != nil {
		addLog(fmt.Sprintf("⚠️ Ошибка обхода: %v", err))
	}

	elapsed := time.Since(startTime)

	addLog("---- РЕЗУЛЬТАТ ----")
	addLog(fmt.Sprintf("Всего файлов: %d (Фото: %d, Видео: %d)", total, imagesCount, videosCount))
	addLog(fmt.Sprintf("Скопировано/перемещено: %d", copied))
	addLog(fmt.Sprintf("Пропущено: %d", skipped))
	addLog(fmt.Sprintf("Ошибок: %d", errorsCount))
	addLog(fmt.Sprintf("Тип операции: %s", ternary(move, "mv (перемещение)", "cp (копирование)")))
	addLog(fmt.Sprintf("Время обработки: %s", elapsed.Truncate(time.Second)))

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
func isMediaFile(path string) (isImage bool, isVideo bool) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".tif", ".tiff", ".bmp", ".gif", ".heic":
		return true, false
	case ".mp4", ".mov", ".avi", ".mkv", ".hevc", ".mts", ".3gp", ".wmv", ".MP4", ".m4v":
		return false, true
	}
	return false, false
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
		in.Close()
		return err
	}
	defer func() {
		_ = out.Close()
	}()

	// Копирование содержимого
	if _, err = io.Copy(out, in); err != nil {
		return err
	}

	// Принудительно сбрасываем буфер на дис
	if err = out.Sync(); err != nil {
		return err
	}

	// Копируем дату модификации
	if info, err := os.Stat(src); err == nil {
		_ = os.Chtimes(dst, info.ModTime(), info.ModTime())
		_ = os.Chmod(dst, info.Mode()) // 👈 также переносим права доступа
	}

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
