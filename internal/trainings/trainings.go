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
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	dataParts := strings.Split(datastring, ",")
	if len(dataParts) != 3 {
		return fmt.Errorf("incorrect data")
	}

	steps, err := strconv.Atoi(dataParts[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("incorrect steps: %d", steps)
	}

	duration, err := time.ParseDuration(dataParts[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("incorrect duration: %v", duration)
	}

	t.Steps, t.TrainingType, t.Duration = steps, dataParts[1], duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	if distance <= 0 {
		return "", fmt.Errorf("incorrect distance: %.2f", distance)
	}

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if meanSpeed <= 0 {
		return "", fmt.Errorf("incorrect meanSpeed: %.2f", meanSpeed)
	}

	var spentCalories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		spentCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	case "Бег":
		spentCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, spentCalories), nil
}
