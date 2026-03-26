package spentcalories

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	lenStep                    = 0.65
	mInKm                      = 1000
	minInH                     = 60
	stepLengthCoefficient      = 0.45
	walkingCaloriesCoefficient = 0.5
)

var (
	ErrInvalidDataFormat = fmt.Errorf("неверный формат данных")
	ErrNoStepsOrDuration = fmt.Errorf("нет шагов или времени")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, ErrInvalidDataFormat
	}

	stepsStr := strings.TrimSpace(parts[0])
	if stepsStr == "" {
		return 0, "", 0, ErrNoStepsOrDuration
	}
	steps, err := strconv.Atoi(stepsStr)
	if err != nil || steps <= 0 {
		return 0, "", 0, fmt.Errorf("некорректное значение шагов: %w", err)
	}

	activity := strings.TrimSpace(parts[1])
	if activity == "" {
		return 0, "", 0, fmt.Errorf("нет типа активности")
	}

	durStr := strings.TrimSpace(parts[2])
	if durStr == "" {
		return 0, "", 0, ErrNoStepsOrDuration
	}
	duration, err := time.ParseDuration(durStr)
	if err != nil || duration <= 0 {
		return 0, "", 0, fmt.Errorf("некорректное значение времени")
	}

	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := lenStep
	if height > 0 {
		stepLength = height * stepLengthCoefficient
	}
	return float64(steps) * stepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / (duration.Minutes() / minInH)
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		return "", fmt.Errorf("не удалось обработать данные: %w", err)
	}

	var calories float64
	switch activity {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
	}
	if err != nil {
		return "", fmt.Errorf("не удалось рассчитать потраченные калории: %w", err)
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	hours := duration.Hours()

	return fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n",
		activity, hours, dist, speed, calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, ErrNoStepsOrDuration
	}
	return weight * distance(steps, height), nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, ErrNoStepsOrDuration
	}
	return walkingCaloriesCoefficient * weight * distance(steps, height), nil
}
