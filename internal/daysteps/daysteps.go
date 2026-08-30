package daysteps

import (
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
	dataInSlice := strings.Split(datastring, ",")
	if len(dataInSlice) != 2 {
		return fmt.Errorf("требуется 2 элемента данных (получено %d)", len(dataInSlice))
	}
	//Cделал раздельно по две проверки для каждой переменной,
	//чтобы в случае нулевых значений не возвращалсь нули с "nil" ошибкой.
	steps, err := strconv.Atoi(dataInSlice[0])
	if err != nil {
		return fmt.Errorf("некорректный формат данных о количестве шагов: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("некорректное количество шагов (получено %d)", steps)
	}

	duration, err := time.ParseDuration(dataInSlice[1])
	if err != nil {
		return fmt.Errorf("некорректный формат данных о продолжительности прогулки: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("некорректная продолжительность прогулки")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("Ошибка в подсчете сожженых калорий при ходьбе. %w", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км."+
		"\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	), nil
}
