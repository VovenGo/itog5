package daysteps

import (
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
	dataParts := strings.Split(datastring, ",")
	if len(dataParts) != 2 {
		return fmt.Errorf("incorrect data")
	}

	steps, err := strconv.Atoi(dataParts[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("incorrect steps: %d", steps)
	}

	duration, err := time.ParseDuration(dataParts[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("incorrect duration: %v", duration)
	}

	ds.Steps, ds.Duration = steps, duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	if distance <= 0 {
		return "", fmt.Errorf("incorrect distance: %.2f", distance)
	}

	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, spentCalories), nil
}
