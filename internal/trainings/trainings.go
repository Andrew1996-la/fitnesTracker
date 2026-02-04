package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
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
		return errors.New("invalid data")
	}

	t.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return errors.New("invalid steps")
	}
	if t.Steps <= 0 {
		return errors.New("invalid steps")
	}

	t.TrainingType = parts[1]

	t.Duration, err = time.ParseDuration(parts[2])
	if err != nil {
		return errors.New("invalid duration")
	}
	if t.Duration <= 0 {
		return errors.New("invalid duration")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	totalDistanceKm := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		spentCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", errors.New("invalid running spent calories")
		}
		return fmt.Sprintf(
				"Тип тренировки: %s\n"+
					"Длительность: %.2f ч.\n"+
					"Дистанция: %.2f км.\n"+
					"Скорость: %.2f км/ч\n"+
					"Сожгли калорий: %.2f\n",
				t.TrainingType,
				t.Duration.Hours(),
				totalDistanceKm,
				speed,
				spentCalories),
			nil
	case "Ходьба":
		spentCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", errors.New("invalid walking spent calories")
		}

		return fmt.Sprintf(
				"Тип тренировки: %s\n"+
					"Длительность: %.2f ч.\n"+
					"Дистанция: %.2f км.\n"+
					"Скорость: %.2f км/ч\n"+
					"Сожгли калорий: %.2f\n",
				t.TrainingType,
				t.Duration.Hours(),
				totalDistanceKm,
				speed,
				spentCalories),
			nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")

	}
}
