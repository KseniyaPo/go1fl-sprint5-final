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
	if datastring == "" {
		return errors.New("empty string in the input")
	}

	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 3 {
		return errors.New("invalid input string format")
	}

	numSteps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}

	if numSteps <= 0 {
		return errors.New("incorrect number of steps")
	}
	duration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("incorrect duration")
	}

	if dataSlice[1] == "" {
		return errors.New("training type is missing")
	}

	t.Duration = duration
	t.Steps = numSteps
	t.TrainingType = dataSlice[1]
	return nil
}

func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 || t.Height <= 0 || t.Weight <= 0 || t.Duration <= 0 {
		return "", errors.New("data is negative or equal to zero")
	}
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var training float64
	var err error
	switch t.TrainingType {
	case "Ходьба":
		training, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		training, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	str := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, float64(t.Duration.Hours()), dist, speed, training)
	return str, nil
}
