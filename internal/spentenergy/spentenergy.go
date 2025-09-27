package spentenergy

import (
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrInvalidInput
	}
	speed := MeanSpeed(steps, height, duration)
	kcal := (weight * speed * duration.Minutes()) / float64(minInH)
	kcal *= walkingCaloriesCoefficient
	if kcal < 0 {
		kcal = 0
	}
	return kcal, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrInvalidInput
	}
	speed := MeanSpeed(steps, height, duration)
	kcal := (weight * speed * duration.Minutes()) / float64(minInH)
	if kcal < 0 {
		kcal = 0
	}
	return kcal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps <= 0 || height <= 0 {
		return 0
	}
	distKm := Distance(steps, height)
	hours := duration.Hours()
	if hours <= 0 {
		return 0
	}
	return distKm / hours
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	stepLen := height * stepLengthCoefficient
	return float64(steps) * stepLen / float64(mInKm)
}

type invalidInputError string

func (e invalidInputError) Error() string { return string(e) }

var ErrInvalidInput = invalidInputError("входные параметры должны быть > 0")
