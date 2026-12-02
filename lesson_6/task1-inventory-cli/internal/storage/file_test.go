package storage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/inventory"
	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/item"
)

// TestFileStorage_RoundTripNoTempLeftover проверяет сохранение и атомарную
// запись: после Save не должно оставаться временных файлов .inventory-*.
func TestFileStorage_RoundTripNoTempLeftover(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "inv.txt")

	s := NewFileStorage(path)
	inv := inventory.New()
	inv.AddItem(item.NewWeapon("Меч", 2.5, 10, 3))

	if err := s.Save(inv); err != nil {
		t.Fatalf("Save: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("в каталоге %d файлов, ожидался 1 (без временных)", len(entries))
	}

	got, err := s.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.Len() != 1 {
		t.Fatalf("предметов %d, want 1", got.Len())
	}
}

func TestFileStorage_MissingFileIsEmpty(t *testing.T) {
	s := NewFileStorage(filepath.Join(t.TempDir(), "nope.txt"))
	inv, err := s.Load()
	if err != nil {
		t.Fatalf("отсутствующий файл не должен быть ошибкой: %v", err)
	}
	if inv.Len() != 0 {
		t.Fatalf("предметов %d, want 0", inv.Len())
	}
}

func TestFileStorage_BrokenLineError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "inv.txt")
	if err := os.WriteFile(path, []byte("Weapon|1|Меч|10|3|2.5\ngarbage\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	s := NewFileStorage(path)
	inv, err := s.Load()
	if err == nil {
		t.Fatal("ожидалась ошибка о битой строке")
	}
	var pie *inventory.ParseItemError
	if !errors.As(err, &pie) {
		t.Fatalf("ожидалась ParseItemError, получено %T", err)
	}
	if !strings.Contains(err.Error(), "битая строка") {
		t.Fatalf("ошибка должна быть обёрнута как «битая строка»: %v", err)
	}
	if inv.Len() != 1 {
		t.Fatalf("валидных предметов %d, want 1", inv.Len())
	}
}

// TestFileStorage_LoadFromDirectoryFails проверяет, что загрузка по пути к
// каталогу (а не к файлу) завершается ошибкой. Открытие каталога может
// пройти успешно, но чтение из него как из файла падает.
func TestFileStorage_LoadFromDirectoryFails(t *testing.T) {
	dir := t.TempDir()
	s := NewFileStorage(dir) // каталог вместо файла

	if _, err := s.Load(); err == nil {
		t.Fatal("ожидалась ошибка загрузки из каталога")
	}
}

// TestFileStorage_SaveCreateTempError проверяет ошибку создания временного
// файла, когда каталог не существует.
func TestFileStorage_SaveCreateTempError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no-such-dir", "inv.txt")
	s := NewFileStorage(path)

	err := s.Save(inventory.New())
	if err == nil {
		t.Fatal("ожидалась ошибка создания временного файла")
	}
	if !strings.Contains(err.Error(), "create temp") {
		t.Fatalf("ошибка = %q, ожидалось «create temp»", err)
	}
}

// TestFileStorage_SaveWriteError проверяет, что при ошибке сериализации
// старый файл остаётся нетронутым, а временный файл удаляется.
func TestFileStorage_SaveWriteError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "inv.txt")
	// Старое сохранение, которое должно пережить ошибку записи.
	const oldContent = "Weapon|1|Меч|10|3|2.5\n"
	if err := os.WriteFile(path, []byte(oldContent), 0o644); err != nil {
		t.Fatal(err)
	}

	s := NewFileStorage(path)
	inv := inventory.New()
	inv.AddItem(failingItem{})

	if err := s.Save(inv); err == nil {
		t.Fatal("ожидалась ошибка записи")
	}

	// Старый файл цел, содержимое не изменилось.
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("старый файл должен остаться: %v", err)
	}
	if string(got) != oldContent {
		t.Fatalf("содержимое изменилось:\n got  %q\n want %q", got, oldContent)
	}

	// Временных файлов не осталось — только сам inv.txt.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("в каталоге %d файлов, ожидался 1 (только inv.txt)", len(entries))
	}
}

// failingItem — item.Item, чей Serialize всегда возвращает ошибку.
// Нужен для проверки ветки ошибки записи в хранилищах.
type failingItem struct{}

func (failingItem) Name() string         { return "сломанный" }
func (failingItem) Weight() float64      { return 1 }
func (failingItem) ID() int              { return 0 }
func (failingItem) SetID(int)            {}
func (failingItem) Use() (string, error) { return "", nil }
func (failingItem) Serialize(io.Writer) error {
	return errors.New("serialize failed")
}
func (failingItem) Deserialize(io.Reader) error { return nil }
