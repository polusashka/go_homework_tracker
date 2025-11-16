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
	inputDataError := errors.New("invalid input data")
	zeroStepsError := errors.New("there are 0 steps in input data")
	//stepsConvError := errors.New("Steps convertation error")
	splitedData := strings.Split(datastring, ",")
	if len(splitedData) != 3 {
		return inputDataError
	}
	steps, err := strconv.Atoi(splitedData[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return zeroStepsError
	}
	t.Steps = steps
	t.TrainingType = splitedData[1]
	duration, err := time.ParseDuration(splitedData[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return inputDataError
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	invalidType := errors.New("неизвестный тип тренировки")
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	switch t.TrainingType {
	case "Ходьба":
		kcal, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, kcal), nil
	case "Бег":
		kcal, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, kcal), nil
	default:
		return "", invalidType
	}
}
