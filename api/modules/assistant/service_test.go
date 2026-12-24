package assistant

import "testing"

func TestLocalNumber(t *testing.T) {
	for in, want := range map[string]string{
		"81214937625":  "081214937625",
		"081214937625": "081214937625",
		"112":          "112",
		"8501234":      "8501234",
	} {
		if got := localNumber(in); got != want {
			t.Errorf("localNumber(%q) = %q, want %q", in, got, want)
		}
	}
}
