package task

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var (
	rfc1123Regex = regexp.MustCompile("^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$")
	sizeRegex    = regexp.MustCompile("^[0-9]+([KMGTP][ib]?)?$")
	cpuRegex     = regexp.MustCompile("^[0-9]+m?$")
	validate     = validator.New()
)

func init() {
	validate.RegisterValidation("rfc1123", func(fl validator.FieldLevel) bool {
		return rfc1123Regex.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("size", func(fl validator.FieldLevel) bool {
		return sizeRegex.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("cpu", func(fl validator.FieldLevel) bool {
		return cpuRegex.MatchString(fl.Field().String())
	})
}
