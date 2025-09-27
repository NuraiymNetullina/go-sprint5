package trainings

import (
	"errors"
	"fmt"
	"go-sprint5/internal/personaldata"
	"go-sprint5/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("некорректный формат данных")
	}

	if strings.Contains(parts[0], " ") {
		return errors.New("некорректное количество шагов")
	}
	steps64, convErr := parseIntStrict(parts[0])
	if convErr != nil || steps64 <= 0 {
		return errors.New("некорректное количество шагов")
	}
	t.Steps = steps64

	t.TrainingType = strings.TrimSpace(parts[1])

	durStr := strings.TrimSpace(parts[2])
	dur, derr := time.ParseDuration(durStr)
	if derr != nil || dur <= 0 || strings.Contains(durStr, "-") {
		return errors.New("некорректная длительность")
	}
	t.Duration = dur
	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch strings.ToLower(t.TrainingType) {
	case "бег", "run", "running":
		kcal, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			"Бег", t.Duration.Hours(), dist, speed, kcal,
		), nil
	case "ходьба", "walk", "walking":
		kcal, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			"Ходьба", t.Duration.Hours(), dist, speed, kcal,
		), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func parseIntStrict(s string) (int, error) {
	if strings.Contains(s, " ") {
		return 0, fmt.Errorf("invalid int: spaces not allowed")
	}
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("invalid int: empty")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid int: non-digit")
		}
	}
	return strconv.Atoi(s)
}
