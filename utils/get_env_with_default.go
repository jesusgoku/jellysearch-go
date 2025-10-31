package utils

import "os"

func GetenvWithDefault(name string, defaultValue string) string {
	value, isValid := os.LookupEnv(name)

	if isValid {
		return value
	}

	return defaultValue
}
