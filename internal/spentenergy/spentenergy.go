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
	inputDataError := errors.New("Invalid input data")
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, inputDataError
	}
	speed := MeanSpeed(steps, height, duration)
	kcal := (weight * speed * duration.Minutes()) / minInH
	return kcal * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	inputDataError := errors.New("Invalid input data")
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, inputDataError
	}
	speed := MeanSpeed(steps, height, duration)
	kcal := (weight * speed * duration.Minutes()) / minInH
	return kcal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	meanSpeed := dist / duration.Hours()
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	meters := stepLength * float64(steps)
	distance := meters / mInKm
	return distance
}
