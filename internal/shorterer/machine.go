package shorterer

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"
)

const (
	DefaultAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_"
	DefaultLength   = 6
	MaxLength       = 64
	MinLength       = 4
)

func hasDuplicates(s string) bool {
	dict := make(map[rune]bool)
	for _, ch := range s {
		if dict[ch] {
			return true
		}
		dict[ch] = true
	}
	return false
}

func ValidateURL(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return errors.New("некорректный URL")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return nil
	default:
		return errors.New("поддерживаются только http/https")
	}
}

func ValidateAlphabet(alphabet string) error {
	if len(alphabet) < 2 {
		return errors.New("алфавит должен содержать как минимум 2 символа")
	}
	if hasDuplicates(alphabet) {
		return errors.New("алфавит содержит повторяющиеся символы")
	}
	for _, ch := range alphabet {
		if !strings.ContainsRune(DefaultAlphabet, ch) {
			return fmt.Errorf("алфавит содержит недопустимый символ: %q", ch)
		}
	}
	return nil
}

func GenerateCode(alphabet string, length int) (string, error) {
	if length < MinLength || length > MaxLength {
		return "", errors.New("длина кода вне допустимого диапазона")
	}
	var result []byte
	alphLen := big.NewInt(int64(len(alphabet)))
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, alphLen)
		if err != nil {
			return "", err
		}
		result = append(result, alphabet[n.Int64()])
	}
	return string(result), nil
}
