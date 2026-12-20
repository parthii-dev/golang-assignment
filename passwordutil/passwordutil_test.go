package passwordutil

import (
	"errors"
	"testing"
)

func TestGeneratePasswordHash(t *testing.T) {
	const want = "ZEHhWB65gUlzdVwtDQArEyx+KVLzp/aTaRaPlBzYRIFj6vjFdqEb0Q5B8zVKCZ0vKbZPZklJz0Fd7su2A+gf7Q=="
	got, err := GeneratePasswordHash("angryMonkey")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("hash = %s, want %s", got, want)
	}
}

func TestGeneratePasswordHashEmpty(t *testing.T) {
	if _, err := GeneratePasswordHash(""); !errors.Is(err, ErrEmptyPassword) {
		t.Errorf("err = %v, want ErrEmptyPassword", err)
	}
}

func TestGeneratePasswordHashWhitespaceIsSignificant(t *testing.T) {
	a, _ := GeneratePasswordHash("angryMonkey")
	b, err := GeneratePasswordHash(" angryMonkey ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a == b {
		t.Error("passwords differing only in whitespace produced the same hash")
	}
}
