package shorterer

import (
	"strings"
	"testing"
)

func TestValidateURL(t *testing.T) {
	t.Parallel()

	valids := []string{
		"https://example.com",
		"https://youtube.com",
		"https://yandex.ru",
	}
	invalids := []string{
		"example.com",
		"ftp://example.com",
		"http:///nohost",
		"",
	}

	for _, u := range valids {
		if err := ValidateURL(u); err != nil {
			t.Fatalf("ожидался правильный url, получена ошибка для %q: %v", u, err)
		}
	}
	for _, u := range invalids {
		if err := ValidateURL(u); err == nil {
			t.Fatalf("ожидалась ошибка для неверного url %q", u)
		}
	}
}

func TestValidateAlphabet(t *testing.T) {
	t.Parallel()

	if err := ValidateAlphabet("abcXYZ0_-"); err != nil {
		t.Fatalf("ожидался ok алфавит, получена ошибка: %v", err)
	}

	if err := ValidateAlphabet("abc!?"); err == nil {
		t.Fatalf("ожидалась ошибка для неразрешенного символа")
	}
}

func TestGenerateCodeBasic(t *testing.T) {
	t.Parallel()

	code, err := GenerateCode(DefaultAlphabet, 8)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(code) != 8 {
		t.Fatalf("ожидалась длина 8, получена %d", len(code))
	}
	for i := 0; i < len(code); i++ {
		ch := rune(code[i])
		if !strings.ContainsRune(DefaultAlphabet, ch) {
			t.Fatalf("символ %q не из алфавита", ch)
		}
	}
}
