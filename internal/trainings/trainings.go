package trainings

import (
	"time"
	"strings"
	"errors"
	"strconv"
	"fmt"
	
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	if len(datastring) == 0 {
		return errors.New("Incorrect data: an empty string")
	}

	dataSplit := strings.Split(datastring, ",")
	if len(dataSplit) != 3 {
		return errors.New("String parsing error")
	}

	t.Steps, err = strconv.Atoi(dataSplit[0])
	if err != nil {
		return fmt.Errorf("Error in conversion string to int %v", err)
	}
	if t.Steps <= 0 {
		return errors.New("Incorrect number of steps")
	}

	t.TrainingType = dataSplit[1]

	t.Duration, err = time.ParseDuration(dataSplit[2])
	if err != nil {
		return fmt.Errorf("Error in conversion string to time.Duration %v", err)
	}
	if t.Duration <= 0 {
		return errors.New("Incorrect data: incorrect training time")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	if distance <= 0.0 {
		return "", errors.New("Error in calculating the distance")
	}

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if meanSpeed <= 0.0 {
		return "", errors.New("Error in speed calculation")
	}

	duration := t.Duration.Hours()

	calories := 0.0
	
	switch t.TrainingType {
	case "Бег":
		cal, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		calories = cal
	case "Ходьба":
		cal, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		calories = cal
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	result := fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, duration, distance, meanSpeed, calories)

	return result, nil
}
