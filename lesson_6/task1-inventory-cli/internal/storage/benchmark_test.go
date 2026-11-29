package storage

import (
	"path/filepath"
	"testing"

	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/inventory"
	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/item"
)

// benchInventory — одинаковый набор данных для обеих реализаций,
// чтобы сравнение было честным.
func benchInventory() *inventory.Inventory {
	inv := inventory.New()
	inv.AddItem(item.NewWeapon("Меч", 2.5, 10, 3))
	inv.AddItem(item.NewArmor("Щит", 5, 8, 2))
	inv.AddItem(item.NewPotion("Зелье", 0.5, "heal", 2))
	return inv
}

func BenchmarkFileStorage_Save(b *testing.B) {
	s := NewFileStorage(filepath.Join(b.TempDir(), "inv.txt"))
	inv := benchInventory()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := s.Save(inv); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMemoryStorage_Save(b *testing.B) {
	s := NewMemoryStorage()
	inv := benchInventory()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := s.Save(inv); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFileStorage_Load(b *testing.B) {
	s := NewFileStorage(filepath.Join(b.TempDir(), "inv.txt"))
	if err := s.Save(benchInventory()); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Load(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMemoryStorage_Load(b *testing.B) {
	s := NewMemoryStorage()
	if err := s.Save(benchInventory()); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Load(); err != nil {
			b.Fatal(err)
		}
	}
}
