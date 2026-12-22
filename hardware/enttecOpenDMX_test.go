package hardware

import "testing"

func TestFindSerial(t *testing.T) {
	tests := []struct {
		name  string
		list  []string
		given string
		want  int
	}{
		{"exact", []string{"A5069FNKA"}, "A5069FNKA", 0},
		{"given on Windows, listed on macOS or Linux", []string{"A5069FNKA"}, "A5069FNK", 0},
		{"given on macOS or Linux, listed on Windows", []string{"A5069FNK"}, "A5069FNKA", 0},
		{"interface B is not A", []string{"FT1234A"}, "FT1234B", -1},
		{"second interface", []string{"FT1234A", "FT1234B"}, "FT1234B", 1},
		{"another chip", []string{"A5069FNKA"}, "A5069FNLA", -1},
		{"exact wins", []string{"FT12A", "FT12AA"}, "FT12AA", 1},
		{"nothing listed", nil, "A5069FNKA", -1},
	}
	for _, tt := range tests {
		if got := findSerial(tt.list, tt.given); got != tt.want {
			t.Errorf("%s: findSerial(%q, %q) = %d, want %d", tt.name, tt.list, tt.given, got, tt.want)
		}
	}
}
