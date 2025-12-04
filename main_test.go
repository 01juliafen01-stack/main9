package main

import (
	"testing"
	"unicode/utf8"
)

// Тестує функцію на різних типах вхідних рядків
func TestReverseString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty string", "", ""},
		{"single char", "A", "A"},
		{"normal", "hello", "olleh"},
		{"with spaces", "hello world", "dlrow olleh"},
		{"unicode", "Привіт", "тівирП"},
	}
	//запускаємо тести
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReverseString(tt.input)
			if got != tt.expected {
				t.Errorf("ReverseString(%q) = %q; want %q", tt.input, got, tt.expected)
			}
		})
	}
}

// швидкість виконання
func BenchmarkTrivialLongFunction(b *testing.B) {
	for i := 0; i < b.N; i++ {
		TrivialLongFunction(10000)
	}
}

// генерує випадкові рядки і перевіряє чи є збої
func FuzzReverseString(f *testing.F) {
	f.Add("hello")
	f.Add("")
	f.Add("GoLang")
	f.Add("Привіт")

	// Використовуємо пакет utf8 для перевірки валідності рядка
	f.Fuzz(func(t *testing.T, orig string) {
		if !utf8.ValidString(orig) {
			t.Skip()
		}

		reversed := ReverseString(orig)
		doubleReversed := ReverseString(reversed)

		if doubleReversed != orig {
			t.Errorf("Reversing twice failed: got %q, want %q", doubleReversed, orig)
		}
	})
}
