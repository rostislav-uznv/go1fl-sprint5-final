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

//import "personaldata"

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	dataSplit := strings.Split(datastring, ",")
	if len(dataSplit) != 3 {
		return errors.New("the number of data elements should be equal to three")
	}
	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("the number of steps should be greater than 0")
	}
	activity := dataSplit[1]
	duration, err := time.ParseDuration(dataSplit[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("duration should be greater than 0")
	}
	t.Steps = steps
	t.TrainingType = activity
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	steps := t.Steps
	weight := t.Weight
	height := t.Height
	duration := t.Duration
	activity := t.TrainingType

	distance := spentenergy.Distance(steps, height)
	meanSpeed := spentenergy.MeanSpeed(steps, height, duration)

	var spentCalories float64
	var result string
	var err error

	switch t.TrainingType {
	case "Бег":
		spentCalories, err = spentenergy.RunningSpentCalories(steps, weight, height, duration)

		if err != nil {
			//log.Println(err)
			return "", err
		}

	case "Ходьба":
		spentCalories, err = spentenergy.WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			//log.Println(err)
			return "", err
		}
	default:
		err := errors.New("неизвестный тип тренировки")
		//log.Println(err)
		return "", err
	}

	result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), distance, meanSpeed, spentCalories)
	return result, nil
}
