package main

import (
	"errors"
	"math"
	"testing"
)

func TestCalculateBMI(t *testing.T) {
	tests := []struct {
		name         string
		kilograms    float64
		meters       float64
		wantValue    float64
		wantCategory string
		wantErr      error
	}{
		{name: "metric sample", kilograms: 70, meters: 1.75, wantValue: 22.9, wantCategory: CategoryNormal},
		{name: "underweight sample", kilograms: 50, meters: 1.75, wantValue: 16.3, wantCategory: CategoryUnderweight},
		{name: "overweight sample", kilograms: 76.6, meters: 1.75, wantValue: 25.0, wantCategory: CategoryOverweight},
		{name: "obese sample", kilograms: 95, meters: 1.75, wantValue: 31.0, wantCategory: CategoryObese},
		{name: "zero weight", kilograms: 0, meters: 1.75, wantErr: ErrInvalidWeight},
		{name: "negative height", kilograms: 70, meters: -1, wantErr: ErrInvalidHeight},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateBMI(tt.kilograms, tt.meters)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CalculateBMI() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Value != tt.wantValue {
				t.Errorf("CalculateBMI() value = %.1f, want %.1f", got.Value, tt.wantValue)
			}
			if got.Category != tt.wantCategory {
				t.Errorf("CalculateBMI() category = %q, want %q", got.Category, tt.wantCategory)
			}
		})
	}
}

func TestCategorizeBoundaries(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{value: 18.4, want: CategoryUnderweight},
		{value: 18.5, want: CategoryNormal},
		{value: 24.9, want: CategoryNormal},
		{value: 25, want: CategoryOverweight},
		{value: 29.9, want: CategoryOverweight},
		{value: 30, want: CategoryObese},
	}
	for _, tt := range tests {
		if got := Categorize(tt.value); got != tt.want {
			t.Errorf("Categorize(%.1f) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestConversions(t *testing.T) {
	kilograms, err := PoundsToKilograms(154)
	if err != nil {
		t.Fatalf("PoundsToKilograms() error = %v", err)
	}
	if math.Abs(kilograms-69.85322498) > 0.0001 {
		t.Errorf("PoundsToKilograms() = %.8f, want 69.85322498", kilograms)
	}

	meters, err := InchesToMeters(69)
	if err != nil {
		t.Fatalf("InchesToMeters() error = %v", err)
	}
	if math.Abs(meters-1.7526) > 0.0001 {
		t.Errorf("InchesToMeters() = %.4f, want 1.7526", meters)
	}

	if _, err := PoundsToKilograms(0); !errors.Is(err, ErrInvalidWeight) {
		t.Errorf("PoundsToKilograms(0) error = %v, want %v", err, ErrInvalidWeight)
	}
	if _, err := InchesToMeters(-1); !errors.Is(err, ErrInvalidHeight) {
		t.Errorf("InchesToMeters(-1) error = %v, want %v", err, ErrInvalidHeight)
	}
}
