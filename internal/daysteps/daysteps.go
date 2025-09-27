package daysteps

import (
	"errors"
	"fmt"
	"go-sprint5/internal/personaldata"
	"go-sprint5/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("некорректный формат данных")
	}

	if strings.Contains(parts[0], " ") {
		return errors.New("некорректное количество шагов")
	}
	steps64, convErr := parseIntStrict(parts[0])
	if convErr != nil || steps64 <= 0 {
		return errors.New("некорректное количество шагов")
	}
	ds.Steps = steps64

	durStr := strings.TrimSpace(parts[1])
	dur, derr := time.ParseDuration(durStr)
	if derr != nil || dur <= 0 || strings.Contains(durStr, "-") {
		return errors.New("некорректная длительность")
	}
	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distKm := spentenergy.Distance(ds.Steps, ds.Height)
	kcal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distKm, kcal,
	), nil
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
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return n, nil
}
