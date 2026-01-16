package spentenergy

import (
	"time"
	"log"
	"errors"
)

var (
	stepsErr    = errors.New("Incorrect number of steps")
	heightErr   = errors.New("incorrect height parameter")
	weightErr   = errors.New("incorrect weight parameter")
	durationErr = errors.New("incorrect duration parameter")
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, stepsErr
	}
	if weight <= 0.0 {
		return 0, weightErr
	}
	if height <= 0.0 {
		return 0, heightErr
	}
	if duration <= 0 {
		return 0, durationErr
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	timeMinute := duration.Minutes()

	return (weight * meanSpeed * timeMinute) / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, stepsErr
	}
	if weight <= 0.0 {
		return 0, weightErr
	}
	if height <= 0.0 {
		return 0, heightErr
	}
	if duration <= 0 {
		return 0, durationErr
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	timeMinute := duration.Minutes()

	return (weight * meanSpeed * timeMinute) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		log.Println(durationErr)
		return 0.0
	}
	if steps <= 0 {
		log.Println(stepsErr)
		return 0.0
	}
	if height <= 0.0 {
		log.Println(heightErr)
		return 0.0
	}

	distance := Distance(steps, height)

	durHour := duration.Hours()

	return distance / durHour
}


func Distance(steps int, height float64) float64 {
	if steps <= 0.0 {
		log.Println(stepsErr)
		return 0.0
	}
	if height <= 0.0 {
		log.Println(heightErr)
		return 0.0
	}

	return stepLengthCoefficient * height * float64(steps) / mInKm	
}
