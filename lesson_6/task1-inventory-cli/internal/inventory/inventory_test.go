package inventory

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Anton-Babaev/vk_homework/lesson_6/task1-inventory-cli/internal/item"
)

// TestLoad_FileEndings проверяет границы конца файла — именно здесь
// раньше был баг: файл, заканчивающийся на '\n', ошибочно считался
// повреждённым.
func TestLoad_FileEndings(t *testing.T) {
	const weapon = "Weapon|1|Меч|10|3|2.5"

	cases := []struct {
		name  string
		input string
		want  int
	}{
		{"с завершающим \\n", weapon + "\n", 1},
		{"без завершающего \\n", weapon, 1},
		{"две строки с \\n", weapon + "\nArmor|2|Щит|8|2|5\n", 2},
		{"две строки без \\n в конце", weapon + "\nArmor|2|Щит|8|2|5", 2},
		{"пустой ввод", "", 0},
		{"только \\n", "\n", 0},
		{"пустые строки между записями", weapon + "\n\n\nArmor|2|Щит|8|2|5\n", 2},
		{"CRLF", weapon + "\r\nArmor|2|Щит|8|2|5\r\n", 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv := New()
			if err := inv.Load(strings.NewReader(tc.input)); err != nil {
				t.Fatalf("Load вернул ошибку: %v", err)
			}
			if inv.Len() != tc.want {
				t.Fatalf("загружено %d предметов, ожидалось %d", inv.Len(), tc.want)
			}
		})
	}
}

// TestLoad_BrokenLineKeepsValid проверяет политику «битая строка не
// прерывает загрузку»: валидные записи остаются, ошибка возвращается.
func TestLoad_BrokenLineKeepsValid(t *testing.T) {
	input := "Weapon|1|Меч|10|3|2.5\n" +
		"garbage line\n" +
		"Armor|2|Щит|8|2|5\n"

	inv := New()
	err := inv.Load(strings.NewReader(input))
	if err == nil {
		t.Fatal("ожидалась ошибка о битой строке")
	}
	var pie *ParseItemError
	if !errors.As(err, &pie) {
		t.Fatalf("ожидалась ParseItemError, получено %T", err)
	}
	if pie.Line != 2 {
		t.Fatalf("номер битой строки = %d, ожидалось 2", pie.Line)
	}
	if inv.Len() != 2 {
		t.Fatalf("валидных предметов %d, ожидалось 2", inv.Len())
	}
}

// TestLoad_DuplicateID проверяет, что дубликат ID — ошибка и не
// добавляется повторно.
func TestLoad_DuplicateID(t *testing.T) {
	input := "Weapon|1|Меч|10|3|2.5\n" +
		"Weapon|1|Другой меч|5|1|1.0\n"

	inv := New()
	err := inv.Load(strings.NewReader(input))
	if err == nil {
		t.Fatal("ожидалась ошибка о дубликате ID")
	}
	if inv.Len() != 1 {
		t.Fatalf("предметов %d, ожидался 1 (дубликат пропущен)", inv.Len())
	}
}

// TestLoad_RepeatedLoadNoDuplicates проверяет, что повторный Load на
// том же инвентаре не создаёт дубликаты (seen инициализируется
// уже загруженными ID).
func TestLoad_RepeatedLoadNoDuplicates(t *testing.T) {
	const input = "Weapon|1|Меч|10|3|2.5\n"

	inv := New()
	if err := inv.Load(strings.NewReader(input)); err != nil {
		t.Fatalf("первый Load: %v", err)
	}
	if err := inv.Load(strings.NewReader(input)); err == nil {
		t.Fatal("второй Load должен вернуть ошибку о дубликате")
	}
	if inv.Len() != 1 {
		t.Fatalf("предметов %d, ожидался 1", inv.Len())
	}
}

// TestSaveLoadRoundTrip проверяет, что Save→Load сохраняет данные.
func TestSaveLoadRoundTrip(t *testing.T) {
	src := New()
	src.AddItem(item.NewWeapon("Меч", 2.5, 10, 3))
	src.AddItem(item.NewArmor("Щит", 5, 8, 2))
	src.AddItem(item.NewPotion("Зелье", 0.5, "heal", 2))

	var buf strings.Builder
	if err := src.Save(&buf); err != nil {
		t.Fatalf("Save: %v", err)
	}

	dst := New()
	if err := dst.Load(strings.NewReader(buf.String())); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if dst.Len() != src.Len() {
		t.Fatalf("после round-trip %d предметов, ожидалось %d", dst.Len(), src.Len())
	}
	for i, it := range src.Items() {
		assertItemEqual(t, it, dst.Items()[i])
	}
}

// assertItemEqual проверяет, что после Save→Load совпали и базовые поля
// (ID/Name/Weight), и специфичные (Damage/Durability/Defense/Effect/Charges).
// Без последних регрессия в разборе field3/field4 осталась бы незамеченной.
func assertItemEqual(t *testing.T, want, got item.Item) {
	t.Helper()
	if got.ID() != want.ID() || got.Name() != want.Name() || got.Weight() != want.Weight() {
		t.Fatalf("базовые поля не совпали: got %+v, want %+v", got, want)
	}
	switch w := want.(type) {
	case *item.Weapon:
		g, ok := got.(*item.Weapon)
		if !ok {
			t.Fatalf("тип не совпал: got %T, want %T", got, want)
		}
		if g.Damage != w.Damage || g.Durability != w.Durability {
			t.Fatalf("поля Weapon не совпали: got %+v, want %+v", g, w)
		}
	case *item.Armor:
		g, ok := got.(*item.Armor)
		if !ok {
			t.Fatalf("тип не совпал: got %T, want %T", got, want)
		}
		if g.Defense != w.Defense || g.Durability != w.Durability {
			t.Fatalf("поля Armor не совпали: got %+v, want %+v", g, w)
		}
	case *item.Potion:
		g, ok := got.(*item.Potion)
		if !ok {
			t.Fatalf("тип не совпал: got %T, want %T", got, want)
		}
		if g.Effect != w.Effect || g.Charges != w.Charges {
			t.Fatalf("поля Potion не совпали: got %+v, want %+v", g, w)
		}
	}
}

// TestAddItem_NextIDAfterLoad проверяет, что после загрузки новые ID
// продолжают нумерацию, а не начинаются с 1.
func TestAddItem_NextIDAfterLoad(t *testing.T) {
	inv := New()
	if err := inv.Load(strings.NewReader("Weapon|5|Меч|10|3|2.5\n")); err != nil {
		t.Fatalf("Load: %v", err)
	}
	id := inv.AddItem(item.NewArmor("Щит", 5, 8, 2))
	if id != 6 {
		t.Fatalf("новый ID = %d, ожидался 6", id)
	}
}

// TestInventoryQueries проверяет методы-запросы, перенесённые из ДЗ5:
// Weapons, BrokenItems, ItemNames, FindItemByName.
func TestInventoryQueries(t *testing.T) {
	inv := New()
	inv.AddItem(item.NewWeapon("Меч", 2.5, 10, 3))        // ID 1
	inv.AddItem(item.NewArmor("Щит", 5, 8, 2))            // ID 2
	inv.AddItem(item.NewPotion("Зелье", 0.5, "heal", 2))  // ID 3
	inv.AddItem(item.NewWeapon("Сломанный лук", 1, 5, 0)) // ID 4, сломан

	if got := inv.Weapons(); len(got) != 2 {
		t.Fatalf("Weapons = %d, want 2", len(got))
	}
	if got := inv.BrokenItems(); len(got) != 1 {
		t.Fatalf("BrokenItems = %d, want 1 (сломанный лук)", len(got))
	}
	if got := inv.ItemNames(); len(got) != 4 {
		t.Fatalf("ItemNames = %d, want 4", len(got))
	}
	if _, ok := inv.FindItemByName("Щит"); !ok {
		t.Fatal("FindItemByName(\"Щит\") не нашёл предмет")
	}
	if _, ok := inv.FindItemByName("Нет такого"); ok {
		t.Fatal("FindItemByName(\"Нет такого\") не должен находить")
	}
}

// failAfterReader отдаёт данные, а затем возвращает не-EOF ошибку.
// Нужен, чтобы проверить ветку «чтение файла» в Load.
type failAfterReader struct {
	data []byte
	done bool
}

func (r *failAfterReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, errors.New("read failed")
	}
	r.done = true
	n := copy(p, r.data)
	return n, nil
}

// TestLoad_ReadError проверяет, что ошибка чтения (не EOF) попадает в
// объединённую ошибку, а уже прочитанные строки сохраняются.
func TestLoad_ReadError(t *testing.T) {
	r := &failAfterReader{data: []byte("Weapon|1|Меч|10|3|2.5\n")}
	inv := New()
	err := inv.Load(r)
	if err == nil {
		t.Fatal("ожидалась ошибка чтения")
	}
	if !strings.Contains(err.Error(), "чтение файла") {
		t.Fatalf("ошибка = %q, ожидалось «чтение файла»", err)
	}
	if inv.Len() != 1 {
		t.Fatalf("предметов %d, want 1", inv.Len())
	}
}

// TestParseItemError проверяет Error и Unwrap типизированной ошибки.
func TestParseItemError(t *testing.T) {
	cause := errors.New("причина")
	pie := &ParseItemError{Line: 3, Value: "bad", Err: cause}

	if !errors.Is(pie, cause) {
		t.Fatal("Unwrap должен возвращать исходную ошибку")
	}
	msg := pie.Error()
	for _, want := range []string{"строка 3", "bad", "причина"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("Error() = %q, ожидалось вхождение %q", msg, want)
		}
	}
}

// TestFindByID проверяет поиск по ID: найден и не найден.
func TestFindByID(t *testing.T) {
	inv := New()
	id := inv.AddItem(item.NewWeapon("Меч", 2.5, 10, 3))

	got, ok := inv.FindByID(id)
	if !ok {
		t.Fatalf("FindByID(%d) не нашёл предмет", id)
	}
	if got.Name() != "Меч" {
		t.Fatalf("найден %q, ожидался «Меч»", got.Name())
	}
	if _, ok := inv.FindByID(999); ok {
		t.Fatal("FindByID(999) не должен находить")
	}
}

// TestDeleteByID проверяет удаление: успех, повторное удаление, состояние.
func TestDeleteByID(t *testing.T) {
	inv := New()
	id1 := inv.AddItem(item.NewWeapon("Меч", 2.5, 10, 3))
	id2 := inv.AddItem(item.NewArmor("Щит", 5, 8, 2))

	if !inv.DeleteByID(id1) {
		t.Fatal("DeleteByID существующего предмета вернул false")
	}
	if inv.Len() != 1 {
		t.Fatalf("после удаления предметов %d, want 1", inv.Len())
	}
	if _, ok := inv.FindByID(id1); ok {
		t.Fatal("удалённый предмет всё ещё находится")
	}
	if _, ok := inv.FindByID(id2); !ok {
		t.Fatal("второй предмет должен остаться")
	}
	if inv.DeleteByID(id1) {
		t.Fatal("повторное удаление должно вернуть false")
	}
}

// TestBrokenItems_AllTypes проверяет, что BrokenItems ловит сломанное
// оружие, броню и пустое зелье, но не трогает целые.
func TestBrokenItems_AllTypes(t *testing.T) {
	inv := New()
	inv.AddItem(item.NewWeapon("Целый меч", 1, 5, 3))         // целое
	inv.AddItem(item.NewWeapon("Сломанный меч", 1, 5, 0))     // сломано
	inv.AddItem(item.NewArmor("Целая броня", 1, 5, 2))        // целая
	inv.AddItem(item.NewArmor("Сломанная броня", 1, 5, 0))    // сломана
	inv.AddItem(item.NewPotion("Полное зелье", 1, "heal", 2)) // есть заряды
	inv.AddItem(item.NewPotion("Пустое зелье", 1, "heal", 0)) // исчерпано

	got := inv.BrokenItems()
	if len(got) != 3 {
		t.Fatalf("BrokenItems = %d, want 3", len(got))
	}
	names := map[string]bool{}
	for _, it := range got {
		names[it.Name()] = true
	}
	for _, want := range []string{"Сломанный меч", "Сломанная броня", "Пустое зелье"} {
		if !names[want] {
			t.Fatalf("в BrokenItems нет %q (есть %v)", want, names)
		}
	}
}

// errWriter — io.Writer, всегда возвращающий ошибку (для ветки flush).
type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// notStorable — item.Item, который НЕ реализует item.Storable.
// Нужен, чтобы проверить ветку Save с неподдерживаемым типом.
type notStorable struct{}

func (notStorable) Name() string         { return "чужой" }
func (notStorable) Weight() float64      { return 1 }
func (notStorable) ID() int              { return 0 }
func (notStorable) SetID(int)            {}
func (notStorable) Use() (string, error) { return "", nil }

// TestBrokenItems_UnknownType проверяет ветку default: предмет
// неизвестного типа не считается сломанным.
func TestBrokenItems_UnknownType(t *testing.T) {
	inv := New()
	inv.AddItem(notStorable{})

	if got := inv.BrokenItems(); len(got) != 0 {
		t.Fatalf("BrokenItems = %d, want 0 для неизвестного типа", len(got))
	}
}

// failingStorable — item.Item, чей Serialize всегда возвращает ошибку.
// Нужен, чтобы проверить ветку ошибки сериализации в Save.
type failingStorable struct{ notStorable }

func (failingStorable) Serialize(io.Writer) error   { return errors.New("serialize failed") }
func (failingStorable) Deserialize(io.Reader) error { return nil }

// TestSave_SerializeError проверяет, что ошибка Serialize всплывает из Save.
func TestSave_SerializeError(t *testing.T) {
	inv := New()
	inv.AddItem(failingStorable{})

	var buf strings.Builder
	err := inv.Save(&buf)
	if err == nil {
		t.Fatal("ожидалась ошибка сериализации")
	}
	if !strings.Contains(err.Error(), "serialize failed") {
		t.Fatalf("ошибка = %q, ожидалось «serialize failed»", err)
	}
}

// TestSave_NotStorable проверяет, что Save отвергает тип без Storable.
func TestSave_NotStorable(t *testing.T) {
	inv := New()
	inv.AddItem(notStorable{})

	var buf strings.Builder
	err := inv.Save(&buf)
	if err == nil {
		t.Fatal("ожидалась ошибка о нереализованном Storable")
	}
	if !strings.Contains(err.Error(), "Storable") {
		t.Fatalf("ошибка = %q, ожидалось упоминание Storable", err)
	}
}

// TestSave_WriteError проверяет, что ошибка writer всплывает из Save.
func TestSave_WriteError(t *testing.T) {
	inv := New()
	inv.AddItem(item.NewWeapon("Меч", 2.5, 10, 3))

	if err := inv.Save(errWriter{}); err == nil {
		t.Fatal("ожидалась ошибка записи")
	}
}

// TestParseItemLine_Errors проверяет ошибки разбора одной строки.
func TestParseItemLine_Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"меньше двух полей", "Weapon"},
		{"неизвестный тип", "Unknown|1|X|1|1|1"},
		{"битые поля", "Weapon|1|Меч|10|3|abc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseItemLine(tc.input); err == nil {
				t.Fatal("ожидалась ошибка разбора")
			}
		})
	}
}
