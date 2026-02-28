package nextdate

import (
	"testing"
	"time"
)

func parse(s string) time.Time {
	t, _ := time.Parse(dateLayout, s)
	return t
}

func TestNextDate_Basic(t *testing.T) {
	now := parse("20240126")

	tests := []struct {
		dstart, repeat string
		want           string
		wantErr        bool
	}{
		{"20240126", "", "", true},
		{"20240126", "k 34", "", true},
		{"20240126", "ooops", "", true},
		{"15000156", "y", "", true},
		{"ooops", "y", "", true},
		{"16890220", "y", "20240220", false},
		{"20250701", "y", "20260701", false},
		{"20240101", "y", "20250101", false},
		{"20231231", "y", "20241231", false},
		{"20240229", "y", "20250301", false},
		{"20240301", "y", "20250301", false},
		{"20240113", "d", "", true},
		{"20240113", "d 7", "20240127", false},
		{"20240120", "d 20", "20240209", false},
		{"20240202", "d 30", "20240303", false},
		{"20240320", "d 401", "", true},
		{"20231225", "d 12", "20240130", false},
		{"20240228", "d 1", "20240229", false},
	}
	for _, tt := range tests {
		got, err := NextDate(now, tt.dstart, tt.repeat)
		if tt.wantErr {
			if err == nil {
				t.Errorf("NextDate(now, %q, %q) want error, got %q", tt.dstart, tt.repeat, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("NextDate(now, %q, %q) err: %v", tt.dstart, tt.repeat, err)
			continue
		}
		if got != tt.want {
			t.Errorf("NextDate(now, %q, %q) = %q, want %q", tt.dstart, tt.repeat, got, tt.want)
		}
	}
}

func TestNextDate_Full(t *testing.T) {
	now := parse("20240126")

	tests := []struct {
		dstart, repeat string
		want          string
		wantErr       bool
	}{
		{"20231106", "m 13", "20240213", false},
		{"20240120", "m 40,11,19", "", true},
		{"20240116", "m 16,5", "20240205", false},
		{"20240126", "m 25,26,7", "20240207", false},
		{"20240409", "m 31", "20240531", false},
		{"20240329", "m 10,17 12,8,1", "20240810", false},
		{"20230311", "m 07,19 05,6", "20240507", false},
		{"20230311", "m 1 1,2", "20240201", false},
		{"20240127", "m -1", "20240131", false},
		{"20240222", "m -2", "20240228", false},
		{"20240222", "m -2,-3", "", true},
		{"20240326", "m -1,-2", "20240330", false},
		{"20240201", "m -1,18", "20240218", false},
		{"20240125", "w 1,2,3", "20240129", false},
		{"20240126", "w 7", "20240128", false},
		{"20230126", "w 4,5", "20240201", false},
		{"20230226", "w 8,4,5", "", true},
	}
	for _, tt := range tests {
		got, err := NextDate(now, tt.dstart, tt.repeat)
		if tt.wantErr {
			if err == nil {
				t.Errorf("NextDate(now, %q, %q) want error, got %q", tt.dstart, tt.repeat, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("NextDate(now, %q, %q) err: %v", tt.dstart, tt.repeat, err)
			continue
		}
		if got != tt.want {
			t.Errorf("NextDate(now, %q, %q) = %q, want %q", tt.dstart, tt.repeat, got, tt.want)
		}
	}
}
