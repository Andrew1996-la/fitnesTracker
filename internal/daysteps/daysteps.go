package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 2 {
		return errors.New("invalid data")
	}

	ds.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return errors.New("invalid steps")
	}
	if ds.Steps <= 0 {
		return errors.New("invalid steps")
	}

	ds.Duration, err = time.ParseDuration(parts[1])
	if err != nil {
		return errors.New("invalid duration")
	}
	if ds.Duration <= 0 {
		return errors.New("invalid duration")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	totalDistanceKm := spentenergy.Distance(ds.Steps, ds.Height)
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", errors.New("error calculating spent calories")
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps, totalDistanceKm, spentCalories), nil
}
