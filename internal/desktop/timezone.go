package desktop

import (
	"errors"
	"os"
	"time"
)

// TimeZone returns the IANA name of the computer's time zone, such as "America/Sao_Paulo".
func TimeZone() (string, error) {
	name := os.Getenv("TZ")
	if name == "" {
		name = systemTimeZone()
	}
	if _, err := time.LoadLocation(name); err != nil || name == "" || name == "Local" {
		return "", errors.New("could not find the time zone of this computer")
	}
	return name, nil
}
