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
	if datastring == "" {
		return errors.New("empty string in the input")
	}

	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 2 {
		return errors.New("invalid input string format")
	}

	numSteps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}

	if numSteps <= 0 {
		return errors.New("incorrect number of steps")
	}
	duration, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("incorrect duration")
	}

	ds.Duration = duration
	ds.Steps = numSteps

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Steps <= 0 || ds.Height <= 0 || ds.Weight <= 0 || ds.Duration <= 0 {
		return "", errors.New("data is negative or equal to zero")
	}

	dist := spentenergy.Distance(ds.Steps, ds.Height)

	training, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	str := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, training)

	return str, nil
}
