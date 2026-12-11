package main

import "testing"

func TestCategoryCutoffs(t *testing.T) {
	tests := []struct {
		name  string
		value float64
		want  string
	}{
		{name: "just below underweight cutoff", value: 18.49, want: CategoryUnderweight},
		{name: "underweight cutoff", value: 18.5, want: CategoryNormal},
		{name: "just below overweight cutoff", value: 24.99, want: CategoryNormal},
		{name: "overweight cutoff", value: 25, want: CategoryOverweight},
		{name: "just below obese cutoff", value: 29.99, want: CategoryOverweight},
		{name: "obese cutoff", value: 30, want: CategoryObese},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Categorize(tt.value); got != tt.want {
				t.Fatalf("Categorize(%.2f) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}
