package util

import (
	"os"
	"testing"
)

func TestIntToString(t *testing.T) {
	cases := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{42, "42"},
		{-1, "-1"},
		{1000000, "1000000"},
	}
	for _, c := range cases {
		if got := IntToString(c.input); got != c.want {
			t.Errorf("IntToString(%d) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestGetEnvAsInt_FromEnv(t *testing.T) {
	os.Setenv("TEST_INT_VAR", "42")
	defer os.Unsetenv("TEST_INT_VAR")

	if got := GetEnvAsInt("TEST_INT_VAR", 0); got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestGetEnvAsInt_Default(t *testing.T) {
	os.Unsetenv("TEST_MISSING_VAR")

	if got := GetEnvAsInt("TEST_MISSING_VAR", 99); got != 99 {
		t.Errorf("got %d, want 99 (default)", got)
	}
}

func TestGetEnvAsInt_InvalidValue(t *testing.T) {
	os.Setenv("TEST_INVALID_INT", "notanumber")
	defer os.Unsetenv("TEST_INVALID_INT")

	if got := GetEnvAsInt("TEST_INVALID_INT", 5); got != 5 {
		t.Errorf("got %d, want 5 (default on parse error)", got)
	}
}
