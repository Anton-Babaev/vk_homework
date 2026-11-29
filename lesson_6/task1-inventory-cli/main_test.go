package main

import (
	"testing"

	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/storage"
)

// TestNewStorage проверяет, что фабрика выбирает правильное хранилище
// по признаку -memory.
func TestNewStorage(t *testing.T) {
	fileStore := newStorage("x.txt", false)
	if _, ok := fileStore.(*storage.FileStorage); !ok {
		t.Fatalf("newStorage(path, false) вернул %T, ожидался *storage.FileStorage", fileStore)
	}

	memStore := newStorage("x.txt", true)
	if _, ok := memStore.(*storage.MemoryStorage); !ok {
		t.Fatalf("newStorage(path, true) вернул %T, ожидался *storage.MemoryStorage", memStore)
	}
}
