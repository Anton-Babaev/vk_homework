package item

import (
	"errors"
	"strings"
	"testing"
)

func TestSerializeDeserializeRoundTrip(t *testing.T) {
	t.Run("weapon", func(t *testing.T) {
		src := NewWeapon("Меч", 2.5, 10, 3)
		var buf strings.Builder
		if err := src.Serialize(&buf); err != nil {
			t.Fatalf("Serialize: %v", err)
		}
		dst := &Weapon{}
		if err := dst.Deserialize(strings.NewReader(buf.String())); err != nil {
			t.Fatalf("Deserialize: %v", err)
		}
		if dst.Name() != src.Name() || dst.Weight() != src.Weight() ||
			dst.Damage != src.Damage || dst.Durability != src.Durability {
			t.Fatalf("round-trip не совпал:\n got  %+v\n want %+v", dst, src)
		}
	})

	t.Run("armor", func(t *testing.T) {
		src := NewArmor("Щит", 5, 8, 2)
		var buf strings.Builder
		if err := src.Serialize(&buf); err != nil {
			t.Fatalf("Serialize: %v", err)
		}
		dst := &Armor{}
		if err := dst.Deserialize(strings.NewReader(buf.String())); err != nil {
			t.Fatalf("Deserialize: %v", err)
		}
		if dst.Name() != src.Name() || dst.Weight() != src.Weight() ||
			dst.Defense != src.Defense || dst.Durability != src.Durability {
			t.Fatalf("round-trip не совпал:\n got  %+v\n want %+v", dst, src)
		}
	})

	t.Run("potion", func(t *testing.T) {
		src := NewPotion("Зелье", 0.5, "heal", 2)
		var buf strings.Builder
		if err := src.Serialize(&buf); err != nil {
			t.Fatalf("Serialize: %v", err)
		}
		dst := &Potion{}
		if err := dst.Deserialize(strings.NewReader(buf.String())); err != nil {
			t.Fatalf("Deserialize: %v", err)
		}
		if dst.Name() != src.Name() || dst.Weight() != src.Weight() ||
			dst.Effect != src.Effect || dst.Charges != src.Charges {
			t.Fatalf("round-trip не совпал:\n got  %+v\n want %+v", dst, src)
		}
	})
}

func TestDeserialize_LastLineWithoutNewline(t *testing.T) {
	w := &Weapon{}
	if err := w.Deserialize(strings.NewReader("Weapon|1|Меч|10|3|2.5")); err != nil {
		t.Fatalf("Deserialize без \\n: %v", err)
	}
	if w.Name() != "Меч" {
		t.Fatalf("имя = %q, ожидалось %q", w.Name(), "Меч")
	}
}

func TestDeserialize_BrokenLine(t *testing.T) {
	w := &Weapon{}
	if err := w.Deserialize(strings.NewReader("Weapon|1|Меч\n")); err == nil {
		t.Fatal("ожидалась ошибка о неверном числе полей")
	}
}

func TestUse_WeaponBreaks(t *testing.T) {
	w := NewWeapon("Меч", 2.5, 10, 1)
	if _, err := w.Use(); err != nil {
		t.Fatalf("первое использование: %v", err)
	}
	_, err := w.Use()
	if !errors.Is(err, ErrBroken) {
		t.Fatalf("ожидалась ErrBroken, получено %v", err)
	}
}

func TestUse_PotionExhausted(t *testing.T) {
	p := NewPotion("Зелье", 0.5, "heal", 1)
	if _, err := p.Use(); err != nil {
		t.Fatalf("первое использование: %v", err)
	}
	_, err := p.Use()
	if !errors.Is(err, ErrExhausted) {
		t.Fatalf("ожидалась ErrExhausted, получено %v", err)
	}
}

// TestDescribeItem проверяет обработку nil и typed nil.
func TestDescribeItem(t *testing.T) {
	if got := DescribeItem(nil); got != "Предмет отсутствует" {
		t.Fatalf("nil: got %q, want «Предмет отсутствует»", got)
	}
	var w *Weapon
	if got := DescribeItem(w); got != "Предмет отсутствует" {
		t.Fatalf("typed nil: got %q, want «Предмет отсутствует»", got)
	}
	if got := DescribeItem(NewWeapon("Меч", 2.5, 10, 3)); got != "Меч (вес: 2.50)" {
		t.Fatalf("weapon: got %q, want «Меч (вес: 2.50)»", got)
	}
}

// errWriter — io.Writer, который всегда возвращает ошибку. Нужен, чтобы
// проверить ветку обработки ошибки записи в Serialize.
type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// errReader — io.Reader, который всегда возвращает ошибку, отличную от EOF.
// Нужен, чтобы проверить ветку ошибки чтения в Deserialize.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

// TestID_SetID проверяет, что ID по умолчанию 0 и SetID его меняет.
func TestID_SetID(t *testing.T) {
	cases := []struct {
		name string
		it   Item
	}{
		{"weapon", NewWeapon("Меч", 2.5, 10, 3)},
		{"armor", NewArmor("Щит", 5, 8, 2)},
		{"potion", NewPotion("Зелье", 0.5, "heal", 2)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.it.ID(); got != 0 {
				t.Fatalf("ID по умолчанию = %d, want 0", got)
			}
			tc.it.SetID(42)
			if got := tc.it.ID(); got != 42 {
				t.Fatalf("после SetID(42) ID = %d, want 42", got)
			}
		})
	}
}

// TestUse_Success проверяет успешное использование и уменьшение ресурса.
func TestUse_Success(t *testing.T) {
	t.Run("weapon", func(t *testing.T) {
		w := NewWeapon("Меч", 2.5, 10, 3)
		msg, err := w.Use()
		if err != nil {
			t.Fatalf("Use: %v", err)
		}
		if w.Durability != 2 {
			t.Fatalf("Durability = %d, want 2", w.Durability)
		}
		if !strings.Contains(msg, "Взял Меч") {
			t.Fatalf("msg = %q", msg)
		}
	})
	t.Run("armor", func(t *testing.T) {
		a := NewArmor("Щит", 5, 8, 2)
		msg, err := a.Use()
		if err != nil {
			t.Fatalf("Use: %v", err)
		}
		if a.Durability != 1 {
			t.Fatalf("Durability = %d, want 1", a.Durability)
		}
		if !strings.Contains(msg, "Надел Щит") {
			t.Fatalf("msg = %q", msg)
		}
	})
	t.Run("potion", func(t *testing.T) {
		p := NewPotion("Зелье", 0.5, "heal", 2)
		msg, err := p.Use()
		if err != nil {
			t.Fatalf("Use: %v", err)
		}
		if p.Charges != 1 {
			t.Fatalf("Charges = %d, want 1", p.Charges)
		}
		if !strings.Contains(msg, "Выпил Зелье") {
			t.Fatalf("msg = %q", msg)
		}
	})
}

// TestUse_ArmorBreaks проверяет, что сломанная броня возвращает ErrBroken.
func TestUse_ArmorBreaks(t *testing.T) {
	a := NewArmor("Щит", 5, 8, 0)
	_, err := a.Use()
	if !errors.Is(err, ErrBroken) {
		t.Fatalf("ожидалась ErrBroken, получено %v", err)
	}
}

// TestSerialize_WriteError проверяет, что ошибка writer оборачивается.
func TestSerialize_WriteError(t *testing.T) {
	cases := []struct {
		name string
		it   Storable
	}{
		{"weapon", NewWeapon("Меч", 2.5, 10, 3)},
		{"armor", NewArmor("Щит", 5, 8, 2)},
		{"potion", NewPotion("Зелье", 0.5, "heal", 2)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.it.Serialize(errWriter{}); err == nil {
				t.Fatal("ожидалась ошибка записи")
			}
		})
	}
}

// TestDeserialize_ReadError проверяет ветку ошибки чтения (не EOF).
func TestDeserialize_ReadError(t *testing.T) {
	cases := []struct {
		name string
		it   Storable
	}{
		{"weapon", &Weapon{}},
		{"armor", &Armor{}},
		{"potion", &Potion{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.it.Deserialize(errReader{}); err == nil {
				t.Fatal("ожидалась ошибка чтения")
			}
		})
	}
}

// TestDeserialize_InvalidFields — таблица ошибок разбора для каждого типа.
func TestDeserialize_InvalidFields(t *testing.T) {
	cases := []struct {
		name  string
		it    Storable
		input string
	}{
		{"weapon: мало полей", &Weapon{}, "Weapon|1|Меч\n"},
		{"weapon: битый id", &Weapon{}, "Weapon|x|Меч|10|3|2.5\n"},
		{"weapon: битый weight", &Weapon{}, "Weapon|1|Меч|10|3|abc\n"},
		{"weapon: битый Damage", &Weapon{}, "Weapon|1|Меч|x|3|2.5\n"},
		{"weapon: битая Durability", &Weapon{}, "Weapon|1|Меч|10|x|2.5\n"},
		{"armor: мало полей", &Armor{}, "Armor|1|Щит\n"},
		{"armor: битый id", &Armor{}, "Armor|x|Щит|8|2|5\n"},
		{"armor: битый weight", &Armor{}, "Armor|1|Щит|8|2|abc\n"},
		{"armor: битый Defense", &Armor{}, "Armor|1|Щит|x|2|5\n"},
		{"armor: битая Durability", &Armor{}, "Armor|1|Щит|8|x|5\n"},
		{"potion: мало полей", &Potion{}, "Potion|1|Зелье\n"},
		{"potion: битый id", &Potion{}, "Potion|x|Зелье|heal|2|0.5\n"},
		{"potion: битый weight", &Potion{}, "Potion|1|Зелье|heal|2|abc\n"},
		{"potion: битые Charges", &Potion{}, "Potion|1|Зелье|heal|x|0.5\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.it.Deserialize(strings.NewReader(tc.input)); err == nil {
				t.Fatal("ожидалась ошибка разбора")
			}
		})
	}
}

// TestNewByKind проверяет фабрику по типу записи.
func TestNewByKind(t *testing.T) {
	cases := []struct {
		kind string
		want Item
	}{
		{"Weapon", &Weapon{}},
		{"Armor", &Armor{}},
		{"Potion", &Potion{}},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			got, err := NewByKind(tc.kind)
			if err != nil {
				t.Fatalf("NewByKind(%q): %v", tc.kind, err)
			}
			if KindName(got) != tc.kind {
				t.Fatalf("KindName = %q, want %q", KindName(got), tc.kind)
			}
		})
	}
	if _, err := NewByKind("Unknown"); err == nil {
		t.Fatal("NewByKind(Unknown) должен вернуть ошибку")
	}
}

// TestKindName проверяет имена типов, включая fallback для неизвестного.
func TestKindName(t *testing.T) {
	if got := KindName(NewWeapon("Меч", 1, 1, 1)); got != "Weapon" {
		t.Fatalf("KindName(weapon) = %q", got)
	}
	if got := KindName(NewArmor("Щит", 1, 1, 1)); got != "Armor" {
		t.Fatalf("KindName(armor) = %q", got)
	}
	if got := KindName(NewPotion("Зелье", 1, "heal", 1)); got != "Potion" {
		t.Fatalf("KindName(potion) = %q", got)
	}
	// fallback: тип, не являющийся одним из трёх.
	if got := KindName(nil); got == "" {
		t.Fatal("KindName(nil) не должен быть пустым")
	}
}

// TestDescribeItem_AllTypes проверяет DescribeItem для всех типов и typed nil.
func TestDescribeItem_AllTypes(t *testing.T) {
	cases := []struct {
		name string
		it   Item
		want string
	}{
		{"nil", nil, "Предмет отсутствует"},
		{"typed nil weapon", (*Weapon)(nil), "Предмет отсутствует"},
		{"typed nil armor", (*Armor)(nil), "Предмет отсутствует"},
		{"typed nil potion", (*Potion)(nil), "Предмет отсутствует"},
		{"weapon", NewWeapon("Меч", 2.5, 10, 3), "Меч (вес: 2.50)"},
		{"armor", NewArmor("Щит", 5, 8, 2), "Щит (вес: 5.00)"},
		{"potion", NewPotion("Зелье", 0.5, "heal", 2), "Зелье (вес: 0.50)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DescribeItem(tc.it); got != tc.want {
				t.Fatalf("DescribeItem = %q, want %q", got, tc.want)
			}
		})
	}
}
