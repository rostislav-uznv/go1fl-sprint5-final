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
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	dataSplit := strings.Split(datastring, ",")
	if len(dataSplit) != 2 {
		return errors.New("the number of data elements should be equal to two")
	}
	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("the number of steps should be greater than 0")
	}
	duration, err := time.ParseDuration(dataSplit[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("duration should be greater than 0")
	}
	ds.Steps = steps
	ds.Duration = duration
	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	steps, duration := ds.Steps, ds.Duration
	weight := ds.Weight
	height := ds.Height

	// distInKm := (float64(steps) * stepLength) / mInKm
	distInKm := spentenergy.Distance(steps, height)
	spentCalories, err := spentenergy.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		//fmt.Println(err.Error())
		//log.Println(err.Error())
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distInKm, spentCalories), nil
}
