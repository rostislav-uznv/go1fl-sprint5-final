package spentenergy

import (
	"errors"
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
		return 0, errors.New("the number of steps should be greater than 0")
	}
	if weight <= 0 {
		return 0, errors.New("weight should be greater than 0")
	}
	if height <= 0 {
		return 0, errors.New("height should be greater than 0")
	}
	if duration <= time.Duration(0) {
		return 0, errors.New("duration should be greater than 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	spentCalories := ((weight * meanSpeed * durationInMinutes) / minInH) * walkingCaloriesCoefficient
	return spentCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("the number of steps should be greater than 0")
	}
	if weight <= 0 {
		return 0, errors.New("weight should be greater than 0")
	}
	if height <= 0 {
		return 0, errors.New("height should be greater than 0")
	}
	if duration <= time.Duration(0) {
		return 0, errors.New("duration should be greater than 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * meanSpeed * durationInMinutes) / minInH, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Seconds() <= 0 {
		return 0
	}
	if steps < 0 {
		return 0
	}
	dist := Distance(steps, height)
	speed := dist / duration.Hours()
	return speed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLen := height * stepLengthCoefficient
	dist := (float64(steps) * stepLen) / mInKm
	return dist
}
