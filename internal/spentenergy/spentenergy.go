package spentenergy

import (
	"fmt"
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
	if steps <= 0 {
		return 0, fmt.Errorf("некорректное количество шагов (получено %d)", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("некорректный вес (получено %.1f кг)", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("некорректный рост (получено %.2f м)", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("некорректная продолжительность тренировки")
	}

	meanS := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	caloriesIfRunning := (weight * meanS * durationInMinutes) / minInH

	return caloriesIfRunning * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("некорректное количество шагов (получено %d)", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("некорректный вес (получено %.1f кг)", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("некорректный рост (получено %.2f м)", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("некорректная продолжительность тренировки")
	}

	meanS := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanS * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}

	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distance := (float64(steps) * stepLength) / float64(mInKm)
	return distance
}
