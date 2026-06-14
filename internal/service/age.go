package service

import "time"

const DateLayout = "2006-01-02"

func CalculateAge(dob, now time.Time) int {
	age := now.Year() - dob.Year()
	birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, now.Location())
	if now.Before(birthdayThisYear) {
		age--
	}
	return age
}

func ParseDOB(value string) (time.Time, error) {
	return time.Parse(DateLayout, value)
}

func FormatDOB(value time.Time) string {
	return value.Format(DateLayout)
}
