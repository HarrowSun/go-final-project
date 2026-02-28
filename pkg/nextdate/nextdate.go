package nextdate

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "20060102"
const maxDays = 400

var (
	ErrEmptyRepeat   = errors.New("repeat rule is empty")
	ErrInvalidDate   = errors.New("invalid date")
	ErrInvalidFormat = errors.New("invalid repeat format")
)

// true, если date позже now.
func AfterNow(date, now time.Time) bool {
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return d.After(n)
}

func afterNow(date, now time.Time) bool { return AfterNow(date, now) }

// Возвращает следующую дату по правилу repeat.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", ErrEmptyRepeat
	}

	date, err := time.Parse(dateLayout, dstart)
	if err != nil {
		return "", ErrInvalidDate
	}

	// Нормализуем до начала дня для сравнения дат
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())

	switch {
	case strings.HasPrefix(repeat, "y"):
		if strings.TrimSpace(repeat) != "y" {
			return "", ErrInvalidFormat
		}
		return nextYearly(now, date)
	case strings.HasPrefix(repeat, "d "):
		return nextDaily(now, date, repeat)
	case strings.HasPrefix(repeat, "w "):
		return nextWeekly(now, date, repeat)
	case strings.HasPrefix(repeat, "m "):
		return nextMonthly(now, date, repeat)
	default:
		return "", ErrInvalidFormat
	}
}

func nextYearly(now, date time.Time) (string, error) {
	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(dateLayout), nil
		}
	}
}

func nextDaily(now, date time.Time, repeat string) (string, error) {
	parts := strings.Fields(strings.TrimSpace(repeat))
	if len(parts) != 2 {
		return "", ErrInvalidFormat
	}
	interval, err := strconv.Atoi(parts[1])
	if err != nil || interval < 1 || interval > maxDays {
		return "", ErrInvalidFormat
	}
	// Следующая дата — минимум один интервал от dstart
	date = date.AddDate(0, 0, interval)
	for {
		if afterNow(date, now) {
			break
		}
		date = date.AddDate(0, 0, interval)
	}
	return date.Format(dateLayout), nil
}

// 1=Mon..7=Sun → Go Sun=0, 7→0
func weekdayToGo(w int) int {
	if w == 7 {
		return 0
	}
	return w
}

func nextWeekly(now, date time.Time, repeat string) (string, error) {
	rest := strings.TrimPrefix(repeat, "w ")
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return "", ErrInvalidFormat
	}
	var weekday [7]bool // 0=Вс, 1=Пн, ..., 6=Сб; правило: 1=Пн..7=Вс
	for _, s := range strings.Split(rest, ",") {
		s = strings.TrimSpace(s)
		w, err := strconv.Atoi(s)
		if err != nil || w < 1 || w > 7 {
			return "", ErrInvalidFormat
		}
		weekday[weekdayToGo(w)] = true
	}
	// Перебор по дням начиная со следующего после now
	d := now.AddDate(0, 0, 1)
	for i := 0; i < 400; i++ {
		if weekday[d.Weekday()] {
			return d.Format(dateLayout), nil
		}
		d = d.AddDate(0, 0, 1)
	}
	return "", ErrInvalidFormat
}

func nextMonthly(now, date time.Time, repeat string) (string, error) {
	rest := strings.TrimPrefix(repeat, "m ")
	rest = strings.TrimSpace(rest)
	parts := strings.Fields(rest)
	if len(parts) < 1 {
		return "", ErrInvalidFormat
	}
	// day[1..31] — допустимые числа месяца; -1 и -2 проверяем отдельно по месяцу
	var day [32]bool
	hasLast, hasPrelast := false, false
	for _, s := range strings.Split(parts[0], ",") {
		s = strings.TrimSpace(s)
		d, err := strconv.Atoi(s)
		if err != nil {
			return "", ErrInvalidFormat
		}
		if d == -1 {
			hasLast = true
		} else if d == -2 {
			hasPrelast = true
		} else if d >= 1 && d <= 31 {
			day[d] = true
		} else {
			return "", ErrInvalidFormat
		}
	}
	var month [13]bool // 1..12; если ни один не задан — все месяцы
	if len(parts) >= 2 {
		for _, s := range strings.Split(parts[1], ",") {
			s = strings.TrimSpace(s)
			m, err := strconv.Atoi(s)
			if err != nil || m < 1 || m > 12 {
				return "", ErrInvalidFormat
			}
			month[m] = true
		}
	} else {
		for i := 1; i <= 12; i++ {
			month[i] = true
		}
	}
	// Начинаем со следующего дня после now; если dstart позже — с dstart
	d := now.AddDate(0, 0, 1)
	if date.After(d) {
		d = date
	}
	// Перебор день за днём
	for i := 0; i < 800; i++ { // до ~2 лет
		m := int(d.Month())
		if !month[m] {
			d = d.AddDate(0, 0, 1)
			continue
		}
		dom := d.Day()
		lastDay := lastDayOfMonth(d.Year(), m)
		ok := day[dom] ||
			(hasLast && dom == lastDay) ||
			(hasPrelast && dom == lastDay-1 && lastDay >= 2)
		if ok && afterNow(d, now) {
			return d.Format(dateLayout), nil
		}
		d = d.AddDate(0, 0, 1)
	}
	return "", ErrInvalidFormat
}

func lastDayOfMonth(year, month int) int {
	return time.Date(year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC).Day()
}
