package cli_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/cli"
	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/inventory"
	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/item"
)

// fakeStorage — минимальная реализация cli.Storage для тестов.
// loadErr и saveErr позволяют проверять ветки ошибок по отдельности.
type fakeStorage struct {
	inv     *inventory.Inventory
	loadErr error
	saveErr error
}

func (f *fakeStorage) Load() (*inventory.Inventory, error) {
	if f.loadErr != nil {
		return nil, f.loadErr
	}
	if f.inv == nil {
		f.inv = inventory.New()
	}
	return f.inv, nil
}

func (f *fakeStorage) Save(inv *inventory.Inventory) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.inv = inv
	return nil
}

// run собирает App с фабрикой, которая запоминает флаги хранилища.
func run(t *testing.T, args ...string) (code int, stdout, stderr, path string, memory bool) {
	t.Helper()
	var out, errB bytes.Buffer
	app := cli.New(func(p string, m bool) cli.Storage {
		path, memory = p, m
		return &fakeStorage{}
	}, &out, &errB)
	code = app.Run(args)
	return code, out.String(), errB.String(), path, memory
}

// runApp собирает App вокруг готового хранилища и возвращает код и вывод.
func runApp(store *fakeStorage, args ...string) (int, string, string) {
	var out, errB bytes.Buffer
	app := cli.New(func(string, bool) cli.Storage { return store }, &out, &errB)
	code := app.Run(args)
	return code, out.String(), errB.String()
}

// TestList_FileFlagAfterCommand — регрессия: -file должен работать
// ПОСЛЕ имени команды, как в ДЗ5.
func TestList_FileFlagAfterCommand(t *testing.T) {
	code, stdout, _, path, memory := run(t, "list", "-file", "data.txt")
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if path != "data.txt" {
		t.Fatalf("path = %q, want %q", path, "data.txt")
	}
	if memory {
		t.Fatal("memory не должен быть установлен")
	}
	if !strings.Contains(stdout, "инвентарь пуст") {
		t.Fatalf("stdout = %q, ожидался «инвентарь пуст»", stdout)
	}
}

// TestList_MemoryFlag — -memory передаётся в фабрику.
func TestList_MemoryFlag(t *testing.T) {
	_, _, _, _, memory := run(t, "list", "-memory")
	if !memory {
		t.Fatal("-memory не распознан")
	}
}

// TestFileFlagBeforeCommandIsUnknown — как в ДЗ5: флаг до команды —
// неизвестная команда, код 2.
func TestFileFlagBeforeCommandIsUnknown(t *testing.T) {
	code, _, stderr, _, _ := run(t, "-file", "data.txt", "list")
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "неизвестная команда") {
		t.Fatalf("stderr = %q, ожидалось «неизвестная команда»", stderr)
	}
}

// TestExitCodes — коды 0/1/2 для разных ситуаций.
func TestExitCodes(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"нет аргументов", nil, 2},
		{"неизвестная команда", []string{"foo"}, 2},
		{"неверный флаг", []string{"list", "-unknown"}, 2},
		{"лишние аргументы", []string{"list", "extra"}, 2},
		{"пустой list", []string{"list"}, 0},
		{"use без id", []string{"use"}, 2},
		{"delete без id", []string{"delete"}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, _, _, _ := run(t, tc.args...)
			if code != tc.want {
				t.Fatalf("code = %d, want %d", code, tc.want)
			}
		})
	}
}

// TestUse_PanicRecovered — «Проклятый клинок» превращает панику в ошибку.
func TestUse_PanicRecovered(t *testing.T) {
	inv := inventory.New()
	inv.AddItem(item.NewWeapon("Проклятый клинок", 1, 99, 5)) // ID=1

	var out, errB bytes.Buffer
	app := cli.New(func(string, bool) cli.Storage {
		return &fakeStorage{inv: inv}
	}, &out, &errB)

	code := app.Run([]string{"use", "-id", "1"})
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(errB.String(), "паника при использовании") {
		t.Fatalf("stderr = %q, ожидалось сообщение о панике", errB.String())
	}
}

// TestAdd_SuccessToStdoutAndSaved — add печатает успех в stdout и вызывает Save.
func TestAdd_SuccessToStdoutAndSaved(t *testing.T) {
	store := &fakeStorage{inv: inventory.New()}
	var out, errB bytes.Buffer
	app := cli.New(func(string, bool) cli.Storage { return store }, &out, &errB)

	code := app.Run([]string{"add", "-name", "Меч", "-weight", "2.5", "-damage", "10"})
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "добавлено: ID=1 Меч") {
		t.Fatalf("stdout = %q", out.String())
	}
	if store.inv.Len() != 1 {
		t.Fatalf("сохранено предметов %d, want 1", store.inv.Len())
	}
}

// TestList_ShowsItems проверяет вывод непустого инвентаря.
func TestList_ShowsItems(t *testing.T) {
	inv := inventory.New()
	inv.AddItem(item.NewWeapon("Меч", 2.5, 10, 3))

	code, stdout, _ := runApp(&fakeStorage{inv: inv}, "list")
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "ID=1 | Weapon | Меч (вес: 2.50)") {
		t.Fatalf("stdout = %q", stdout)
	}
}

// TestAdd_ValidationErrors проверяет все ветки валидации команды add.
func TestAdd_ValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"нет имени", []string{"add", "-weight", "1"}, "флаг -name обязателен"},
		{"нулевой вес", []string{"add", "-name", "Меч", "-weight", "0"}, "флаг -weight должен быть > 0"},
		{"имя с разделителем", []string{"add", "-name", "a|b", "-weight", "1"}, "имя не должно содержать"},
		{"имя с переносом строки", []string{"add", "-name", "a\nb", "-weight", "1"}, "имя не должно содержать"},
		{"эффект с разделителем", []string{"add", "-type", "potion", "-name", "Зелье", "-weight", "1", "-effect", "a|b"}, "эффект не должен содержать"},
		{"неизвестный тип", []string{"add", "-type", "bogus", "-name", "X", "-weight", "1"}, "неизвестный тип"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := runApp(&fakeStorage{}, tc.args...)
			if code != 2 {
				t.Fatalf("code = %d, want 2", code)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Fatalf("stderr = %q, ожидалось вхождение %q", stderr, tc.want)
			}
		})
	}
}

// TestAdd_Armor проверяет создание брони и сохранение её полей.
func TestAdd_Armor(t *testing.T) {
	store := &fakeStorage{inv: inventory.New()}
	code, _, _ := runApp(store, "add", "-type", "armor", "-name", "Щит", "-weight", "4", "-defense", "8", "-durability", "2")
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	a, ok := store.inv.Items()[0].(*item.Armor)
	if !ok {
		t.Fatalf("тип = %T, ожидался *item.Armor", store.inv.Items()[0])
	}
	if a.Defense != 8 || a.Durability != 2 {
		t.Fatalf("броня = %+v, ожидались Defense=8 Durability=2", a)
	}
}

// TestAdd_Potion проверяет создание зелья и сохранение его полей.
func TestAdd_Potion(t *testing.T) {
	store := &fakeStorage{inv: inventory.New()}
	code, _, _ := runApp(store, "add", "-type", "potion", "-name", "Зелье", "-weight", "0.5", "-effect", "heal", "-charges", "2")
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	p, ok := store.inv.Items()[0].(*item.Potion)
	if !ok {
		t.Fatalf("тип = %T, ожидался *item.Potion", store.inv.Items()[0])
	}
	if p.Effect != "heal" || p.Charges != 2 {
		t.Fatalf("зелье = %+v, ожидались Effect=heal Charges=2", p)
	}
}

// TestUse_NotFound — предмет с несуществующим ID.
func TestUse_NotFound(t *testing.T) {
	code, _, stderr := runApp(&fakeStorage{inv: inventory.New()}, "use", "-id", "1")
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "не найден") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestUse_Broken — сломанное оружие возвращает ErrBroken.
func TestUse_Broken(t *testing.T) {
	inv := inventory.New()
	inv.AddItem(item.NewWeapon("Меч", 1, 10, 0)) // прочность 0 = сломано

	code, _, stderr := runApp(&fakeStorage{inv: inv}, "use", "-id", "1")
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "сломан") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestUse_Exhausted — пустое зелье возвращает ErrExhausted.
func TestUse_Exhausted(t *testing.T) {
	inv := inventory.New()
	inv.AddItem(item.NewPotion("Зелье", 0.5, "heal", 0)) // 0 зарядов

	code, _, stderr := runApp(&fakeStorage{inv: inv}, "use", "-id", "1")
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "заряды кончились") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestUse_SuccessChangesState — успешное использование меняет состояние.
func TestUse_SuccessChangesState(t *testing.T) {
	inv := inventory.New()
	inv.AddItem(item.NewWeapon("Меч", 1, 10, 3)) // прочность 3

	code, stdout, _ := runApp(&fakeStorage{inv: inv}, "use", "-id", "1")
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "Взял Меч") {
		t.Fatalf("stdout = %q", stdout)
	}
	if w := inv.Items()[0].(*item.Weapon); w.Durability != 2 {
		t.Fatalf("прочность = %d, want 2 (состояние должно измениться)", w.Durability)
	}
}

// TestDelete_Success — успешное удаление меняет состояние.
func TestDelete_Success(t *testing.T) {
	inv := inventory.New()
	inv.AddItem(item.NewWeapon("Меч", 1, 10, 3)) // ID=1

	code, stdout, _ := runApp(&fakeStorage{inv: inv}, "delete", "-id", "1")
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "удалено: ID=1") {
		t.Fatalf("stdout = %q", stdout)
	}
	if inv.Len() != 0 {
		t.Fatalf("после удаления предметов %d, want 0", inv.Len())
	}
}

// TestDelete_NotFound — удаление несуществующего предмета.
func TestDelete_NotFound(t *testing.T) {
	code, _, stderr := runApp(&fakeStorage{inv: inventory.New()}, "delete", "-id", "1")
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "не найден") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestCommands_LoadError — ошибка загрузки даёт код 1 во всех командах.
func TestCommands_LoadError(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"list", []string{"list"}},
		{"add", []string{"add", "-name", "X", "-weight", "1"}},
		{"use", []string{"use", "-id", "1"}},
		{"delete", []string{"delete", "-id", "1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStorage{loadErr: errors.New("boom")}
			code, _, stderr := runApp(store, tc.args...)
			if code != 1 {
				t.Fatalf("code = %d, want 1", code)
			}
			if !strings.Contains(stderr, "загрузка") {
				t.Fatalf("stderr = %q, ожидалось «загрузка»", stderr)
			}
		})
	}
}

// TestCommands_SaveError — ошибка сохранения даёт код 1, а успех не печатается.
func TestCommands_SaveError(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"add", []string{"add", "-name", "X", "-weight", "1"}},
		{"use", []string{"use", "-id", "1"}},
		{"delete", []string{"delete", "-id", "1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv := inventory.New()
			inv.AddItem(item.NewWeapon("Меч", 1, 10, 3)) // ID=1
			store := &fakeStorage{inv: inv, saveErr: errors.New("boom")}

			code, stdout, stderr := runApp(store, tc.args...)
			if code != 1 {
				t.Fatalf("code = %d, want 1", code)
			}
			if !strings.Contains(stderr, "сохранение") {
				t.Fatalf("stderr = %q, ожидалось «сохранение»", stderr)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q, при ошибке сохранения не должно быть вывода успеха", stdout)
			}
		})
	}
}
