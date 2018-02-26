package figure

import (
	"strings"

	"reflect"

	"github.com/pkg/errors"
)

var ErrTooManyAttributes = errors.New("too many attributes in one field")

func parseFieldTag(field reflect.StructField) (string, string, error) {
	fieldTag := field.Tag.Get(keyTag)
	if fieldTag == "" {
		fieldTag = toSnakeCase(field.Name)
	}

	splitedTag := strings.Split(fieldTag, ",")

	switch len(splitedTag) {
	case 1:
		mainAttribute := splitedTag[0]
		return mainAttribute, "", nil
	case 2:
		mainAttribute, additionAttribute := splitedTag[0], splitedTag[1]
		return mainAttribute, additionAttribute, nil
	default:
		return "", "", ErrTooManyAttributes
	}
}
