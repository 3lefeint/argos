package util

import (
	"log/slog"
	"os"
	"strconv"
)

func StringToFloat64(str string) (f float64) {
	// Convert the string to float64
	f, err := strconv.ParseFloat(str, 64)
	if err != nil {
		slog.Error("number not converted", "value", str, "error", err)
		return
	}

	return f
}

func IntToString(i int) (str string) {
	// convert i here

	str = strconv.Itoa(i)
	return str
}
func GetEnvAsInt(name string, defaultVal int) int {
	valueStr := os.Getenv(name)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}

	return defaultVal
}
