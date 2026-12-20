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

// WalkingSpentCalories возвращает количество калорий, потраченных при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	switch {
	case steps <= 0:
		return 0, errors.New("количество шагов должно быть больше нуля")
	case weight <= 0:
		return 0, errors.New("вес должен быть больше нуля")
	case height <= 0:
		return 0, errors.New("рост должен быть больше нуля")
	case duration <= 0:
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	speed := MeanSpeed(steps, height, duration)
	calories := weight * speed * duration.Minutes() / minInH
	return calories * walkingCaloriesCoefficient, nil
}

// RunningSpentCalories возвращает кол-во калорий потраченных при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	switch {
	case steps <= 0:
		return 0, errors.New("количество шагов должно быть больше нуля")
	case weight <= 0:
		return 0, errors.New("вес должен быть больше нуля")
	case height <= 0:
		return 0, errors.New("рост должен быть больше нуля")
	case duration <= 0:
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	speed := MeanSpeed(steps, height, duration)
	return weight * speed * duration.Minutes() / minInH, nil
}

// MeanSpeed возвращает среднюю скорость в км/ч
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// В ТЗ указанна только проверка для duration но думаю можно и за одно проверить steps & height
	if steps <= 0 || duration <= 0 || height <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	return distance / duration.Hours()
}

// Distance возвращает дистанцию в километрах
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}
