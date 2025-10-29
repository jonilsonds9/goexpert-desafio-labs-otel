package utils

import (
	"regexp"
)

var cepRegex = regexp.MustCompile(`^\d{8}$`)

func IsValidCEP(cep string) bool {
	return cepRegex.MatchString(cep)
}
