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
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("должно быть две части")
	}
	stepsInt, err := strconv.Atoi(parts[0])
	if err != nil {
		return errors.New("количество шагов должно быть больше")
	}
	if stepsInt <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}
	ds.Steps = stepsInt
	ds.Duration, err = time.ParseDuration(strings.TrimSpace(parts[1]))
	if err != nil {
		return errors.New("ошибка парсинга продолжительности:" + err.Error())
	}
	if ds.Duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", errors.New("некорректные данные")
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
