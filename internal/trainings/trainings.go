package trainings

import (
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
	dataInSlice := strings.Split(datastring, ",")
	if len(dataInSlice) != 3 {
		return fmt.Errorf("требуется 3 элемента данных (получено %d)", len(dataInSlice))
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

	duration, err := time.ParseDuration(dataInSlice[2])
	if err != nil {
		return fmt.Errorf("некорректный формат данных о продолжительности тренировки: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("некорректная продолжительность тренировки")
	}

	t.Steps = steps
	t.TrainingType = dataInSlice[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64

	switch t.TrainingType {
	case "Бег":
		caloriesIfRunning, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("Ошибка в подсчете сожженых калорий при беге. %w", err)
		}
		calories = caloriesIfRunning
	case "Ходьба":
		caloriesIfWalking, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("Ошибка в подсчете сожженых калорий при ходьбе. %w", err)
		}
		calories = caloriesIfWalking
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км."+
		"\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories,
	), nil
}
