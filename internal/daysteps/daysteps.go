package daysteps

import (
	"time"
	"strings"
	"errors"
	"strconv"
	"fmt"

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
	parseString := strings.Split(datastring, ",")
	if len(parseString) != 2 {
		return errors.New("String parsing error")
	}

	ds.Steps, err = strconv.Atoi(parseString[0])
	if err != nil {
		err = fmt.Errorf("Error in conversion string to int %v", err)
		return err
	}
	if ds.Steps <= 0 {
		return errors.New("Incorrect number of steps")
	}

	ds.Duration, err = time.ParseDuration(parseString[1])
	if err != nil {
		err = fmt.Errorf("Error in conversion string to time.Duration %v", err)
		return err
	}
	if ds.Duration <= 0 {
		return errors.New("Incorrect activity time")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	if distance <= 0 {
		return "", errors.New("Error in calculating the distance")
	}

	if ds.Weight <= 0 {
		return "", errors.New("incorrect weight parameter")
	}
	if ds.Duration <= 0 {
		return "", errors.New("Incorrect activity time")
	}

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil{
		return "", nil
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
