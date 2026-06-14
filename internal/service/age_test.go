package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  string
		now  string
		want int
	}{
		{name: "birthday passed", dob: "1990-05-10", now: "2025-06-01", want: 35},
		{name: "birthday today", dob: "1990-05-10", now: "2025-05-10", want: 35},
		{name: "birthday upcoming", dob: "1990-05-10", now: "2025-05-09", want: 34},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dob, err := time.Parse(DateLayout, tt.dob)
			if err != nil {
				t.Fatal(err)
			}
			now, err := time.Parse(DateLayout, tt.now)
			if err != nil {
				t.Fatal(err)
			}

			got := CalculateAge(dob, now)
			if got != tt.want {
				t.Fatalf("CalculateAge() = %d, want %d", got, tt.want)
			}
		})
	}
}
