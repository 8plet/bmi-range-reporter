package main

import (
	"errors"
	"fmt"
	"math"
)

const CategoryUnderweight = "underweight"
const CategoryNormal = "normal"
const CategoryOverweight = "overweight"
const CategoryObese = "obese"

var ErrInvalidWeight = errors.New("weight must be positive")
var ErrInvalidHeight = errors.New("height must be positive")

type BMIResult struct {
	Value    float64
	Category string
}

func CalculateBMI(kilograms, meters float64) (BMIResult, error) {
	if kilograms <= 0 {
		return BMIResult{}, ErrInvalidWeight
	}
	if meters <= 0 {
		return BMIResult{}, ErrInvalidHeight
	}
	raw := kilograms / (meters * meters)
	return BMIResult{Value: roundToOne(raw), Category: Categorize(raw)}, nil
}

func Categorize(value float64) string {
	switch {
	case value < 18.5:
		return CategoryUnderweight
	case value < 25:
		return CategoryNormal
	case value < 30:
		return CategoryOverweight
	default:
		return CategoryObese
	}
}

func PoundsToKilograms(pounds float64) (float64, error) {
	if pounds <= 0 {
		return 0, ErrInvalidWeight
	}
	return pounds * 0.45359237, nil
}

func InchesToMeters(inches float64) (float64, error) {
	if inches <= 0 {
		return 0, ErrInvalidHeight
	}
	return inches * 0.0254, nil
}

func roundToOne(value float64) float64 {
	return math.Round(value*10) / 10
}

func (r BMIResult) String() string {
	return fmt.Sprintf("BMI %.1f (%s)", r.Value, r.Category)
}
