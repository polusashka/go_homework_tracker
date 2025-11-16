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
	dataError := errors.New("invalid data input")
	converIntError := errors.New("steps covertation error")
	zeroStepsError := errors.New("there are 0 steps in input data")
	durParseError := errors.New("duration convertation error")
	splitedData := strings.Split(datastring, ",")
	if len(splitedData) != 2 {
		return dataError
	}
	steps, err := strconv.Atoi(splitedData[0])
	if err != nil {
		return converIntError
	}
	if steps <= 0 {
		return zeroStepsError
	}
	duration, err := time.ParseDuration(splitedData[1])
	if err != nil {
		return durParseError
	}
	if duration <= 0 {
		return dataError
	}
	ds.Steps = steps
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	kcal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, kcal), nil
}
