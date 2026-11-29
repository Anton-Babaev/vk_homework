package storage

import (
	"errors"
	"strings"
	"testing"

	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/inventory"
)

// TestWrapLoadError_ParseItemError проверяет обёртку типизированной ошибки:
// в сообщении есть номер строки, содержимое и причина.
func TestWrapLoadError_ParseItemError(t *testing.T) {
	cause := errors.New("причина")
	pie := &inventory.ParseItemError{Line: 7, Value: "bad|line", Err: cause}

	err := wrapLoadError("ignored.txt", pie)
	msg := err.Error()
	for _, want := range []string{"битая строка 7", "bad|line", "причина"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("сообщение %q не содержит %q", msg, want)
		}
	}
	// Оригинальная ошибка должна оставаться доступной через errors.As.
	var got *inventory.ParseItemError
	if !errors.As(err, &got) {
		t.Fatal("обёрнутая ошибка должна сохранять ParseItemError")
	}
}

// TestWrapLoadError_WithPath проверяет ветку с непустым путём.
func TestWrapLoadError_WithPath(t *testing.T) {
	cause := errors.New("boom")
	err := wrapLoadError("data.txt", cause)
	if !strings.Contains(err.Error(), "data.txt") {
		t.Fatalf("сообщение %q не содержит путь", err.Error())
	}
	if !errors.Is(err, cause) {
		t.Fatal("обёрнутая ошибка должна сохранять причину")
	}
}

// TestWrapLoadError_EmptyPath проверяет ветку с пустым путём: ошибка
// возвращается без дополнительной обёртки.
func TestWrapLoadError_EmptyPath(t *testing.T) {
	cause := errors.New("boom")
	err := wrapLoadError("", cause)
	if err != cause {
		t.Fatalf("при пустом пути ожидалась исходная ошибка, получено %v", err)
	}
}
