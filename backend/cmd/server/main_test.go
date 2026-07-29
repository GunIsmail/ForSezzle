package main

import "testing"

func TestEnvOrDefault(t *testing.T) {
	t.Run("returns the value when the variable is set", func(t *testing.T) {
		// t.Setenv puts the variable back the way it was when the test ends.
		t.Setenv("TEST_PORT", "9090")

		if got := envOrDefault("TEST_PORT", "8080"); got != "9090" {
			t.Errorf("envOrDefault = %q, want %q", got, "9090")
		}
	})

	t.Run("returns the fallback when the variable is empty", func(t *testing.T) {
		t.Setenv("TEST_PORT", "")

		if got := envOrDefault("TEST_PORT", "8080"); got != "8080" {
			t.Errorf("envOrDefault = %q, want %q", got, "8080")
		}
	})

	t.Run("returns the fallback when the variable is missing", func(t *testing.T) {
		if got := envOrDefault("TEST_VARIABLE_THAT_DOES_NOT_EXIST", "fallback"); got != "fallback" {
			t.Errorf("envOrDefault = %q, want %q", got, "fallback")
		}
	})
}

// ai helped section
func TestSplitOrigins(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{"one origin", "http://localhost:5173", []string{"http://localhost:5173"}},
		{"several origins", "http://a.test,http://b.test", []string{"http://a.test", "http://b.test"}},
		{"spaces are trimmed", " http://a.test , http://b.test ", []string{"http://a.test", "http://b.test"}},
		{"empty entries are dropped", "http://a.test,,", []string{"http://a.test"}},
		{"star", "*", []string{"*"}},
		{"empty value", "", []string{}},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			got := splitOrigins(test.value)

			if len(got) != len(test.want) {
				t.Fatalf("splitOrigins(%q) = %v, want %v", test.value, got, test.want)
			}
			for j := 0; j < len(got); j++ {
				if got[j] != test.want[j] {
					t.Errorf("splitOrigins(%q)[%d] = %q, want %q", test.value, j, got[j], test.want[j])
				}
			}
		})
	}
}
