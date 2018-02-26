package figure

import (
	"strings"

	"github.com/pkg/errors"
)

var errTooManyAttributes = errors.New("too many attributes in one field")

func ParseFieldTag(fieldTag string) (string, string, error) {

	splitedTag := strings.Split(fieldTag, ",")

	switch len(splitedTag) {
	case 1:
		mainAttribute := splitedTag[0]
		return mainAttribute, "", nil
	case 2:
		mainAttribute, additionAttribute := splitedTag[0], splitedTag[1]
		return mainAttribute, additionAttribute, nil
	default:
		return "", "", errTooManyAttributes
	}
}
