package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parseDuration(s string) (time.Duration, error) {

	if d, err := time.ParseDuration(s); err == nil {
		return d, nil
	}

	if strings.HasSuffix(s, "h") {
		f, err := strconv.ParseFloat(strings.TrimSuffix(s, "h"), 64)
		if err != nil {
			return 0, err
		}
		return time.Duration(f * float64(time.Hour)), nil
	}

	if strings.HasSuffix(s, "m") {
		f, err := strconv.ParseFloat(strings.TrimSuffix(s, "m"), 64)
		if err != nil {
			return 0, err
		}
		return time.Duration(f * float64(time.Minute)), nil
	}
	return 0, fmt.Errorf("неизвестный формат продолжительности")
}

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных: ожидается две части")
	}
	stepsStr := parts[0]

	if strings.ContainsAny(stepsStr, " \t") {
		return 0, 0, fmt.Errorf("неверный формат данных: пробелы в количестве шагов")
	}
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {

		if strings.HasPrefix(stepsStr, "+") {
			steps, err = strconv.Atoi(stepsStr[1:])
		}
		if err != nil {
			return 0, 0, fmt.Errorf("некорректное значение шагов: %w", err)
		}
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть положительным")
	}

	durStr := parts[1]
	if strings.ContainsAny(durStr, " \t") {
		return 0, 0, fmt.Errorf("неверный формат данных: пробелы в продолжительности")
	}
	duration, err := parseDuration(durStr)
	if err != nil {
		return 0, 0, fmt.Errorf("некорректное значение времени: %w", err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть положительной")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	if steps <= 0 || duration <= 0 {
		log.Printf("некорректные данные: шаги=%d, продолжительность=%v", steps, duration)
		return ""
	}

	distance := float64(steps) * stepLength / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distance, calories)
}
