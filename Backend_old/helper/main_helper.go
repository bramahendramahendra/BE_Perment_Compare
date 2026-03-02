package helper

import (
	"fmt"
	"strconv"
	"time"
)

func Contains(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func ValidateYear(yearStr string) error {
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		return fmt.Errorf("tahun harus berupa angka")
	}

	currentYear := time.Now().Year()

	if year < 1900 || year > (currentYear + 1) {
		return fmt.Errorf("tahun harus antara 1900 dan %d", currentYear)
	}

	return nil
}