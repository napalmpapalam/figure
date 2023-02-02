package figure

import (
	"reflect"
	"regexp"

	"gitlab.com/distributed_lab/logan/v3"

	"strings"

	"gitlab.com/distributed_lab/logan/v3/errors"
)

var (
	ErrUnknownAttribute        = errors.New("Unknown syntax of tag")
	ErrConflictingAttributes   = errors.New("Conflict attributes")
	ErrInvalidEnvVarName       = errors.New("The environment variable is not valid")
	ErrRequiredOnlyEnvConflict = errors.New("The required and only env tags can not exist together")
)

var validEnvName, _ = regexp.Compile("[a-zA-Z_]{1,}[a-zA-Z0-9_]{0,}")

type Tag struct {
	Key      string
	Required bool
	NonZero  bool
	Env      string
	EnvOnly  bool
}

func parseFieldTag(field reflect.StructField, tagKey string) (*Tag, error) {
	tag := &Tag{}

	fieldTag := field.Tag.Get(tagKey)
	splitedTag := strings.Split(fieldTag, `,`)

	if len(splitedTag) == 1 && splitedTag[0] == ignore {
		return nil, nil
	}

	if len(splitedTag) == 0 {
		tag.Key = ""
	} else {
		tag.Key = splitedTag[0]
	}

	if tag.Key == "" {
		tag.Key = toSnakeCase(field.Name)
	}

	if len(splitedTag) > 1 {
		if contains(splitedTag, ignore) {
			return nil, errors.From(ErrConflictingAttributes, logan.F{
				"tag": fieldTag,
			})
		}

		for _, rule := range splitedTag[1:] {
			switch rule {
			case required:
				if tag.EnvOnly == true {
					return nil, ErrRequiredOnlyEnvConflict
				}

				tag.Required = true
			case nonZero:
				tag.NonZero = true
			case env, envOnly:
				if tag.Env != "" {
					continue
				}

				if rule == envOnly {
					if tag.Required {
						return nil, ErrRequiredOnlyEnvConflict
					}
					tag.EnvOnly = true
				}

				if err := getEnvVar(field, tag); err != nil {
					return nil, err
				}
			default:
				return nil, errors.From(ErrUnknownAttribute, logan.F{
					"tag": fieldTag,
				})
			}
		}
	}

	return tag, nil
}

func getEnvVar(field reflect.StructField, tag *Tag) error {
	envVar := field.Tag.Get(envTag)
	if envVar == "" {
		return ErrInvalidEnvVarName
	}

	match := validEnvName.FindString(envVar)
	if match == "" {
		return ErrInvalidEnvVarName
	}

	tag.Env = match

	return nil
}

func contains(slice []string, value string) bool {
	for _, item := range slice {
		if item == value {
			return true
		}
	}
	return false
}
