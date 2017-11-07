package figure

import (
	"fmt"
	"reflect"

	"github.com/pkg/errors"
	"github.com/spf13/cast"
)

const (
	tag = "fig"
)

var (
	BaseHooks Hooks = Hooks{
		"string": func(value interface{}) (reflect.Value, error) {
			result, err := cast.ToStringE(value)
			if err != nil {
				return reflect.Value{}, errors.Wrap(err, "failed to parse string")
			}
			return reflect.ValueOf(result), nil
		},
		"[]string": func(value interface{}) (reflect.Value, error) {
			result, err := cast.ToStringSliceE(value)
			if err != nil {
				return reflect.Value{}, errors.Wrap(err, "failed to parse []string")
			}
			return reflect.ValueOf(result), nil
		},
		"int": func(value interface{}) (reflect.Value, error) {
			result, err := cast.ToIntE(value)
			if err != nil {
				return reflect.Value{}, errors.Wrap(err, "failed to parse int")
			}
			return reflect.ValueOf(result), nil
		},
		"bool": func(value interface{}) (reflect.Value, error) {
			result, err := cast.ToBoolE(value)
			if err != nil {
				return reflect.Value{}, errors.Wrap(err, "failed to parse bool")
			}
			return reflect.ValueOf(result), nil
		},
		"*time.Time": func(value interface{}) (reflect.Value, error) {
			result, err := cast.ToTimeE(value)
			if err != nil {
				return reflect.Value{}, errors.Wrap(err, "failed to parse time")
			}
			return reflect.ValueOf(&result), nil
		},
	}
)

type Hook func(value interface{}) (reflect.Value, error)
type Hooks map[string]Hook

func (f *Figurator) With(hooks ...Hooks) *Figurator {
	merged := Hooks{}
	for _, partial := range hooks {
		for key, hook := range partial {
			merged[key] = hook
		}
	}
	f.hooks = merged
	return f
}

type Figurator struct {
	values map[string]interface{}
	hooks  Hooks
	target interface{}
}

func Out(target interface{}) *Figurator {
	return &Figurator{
		target: target,
	}
}

func (f *Figurator) From(values map[string]interface{}) *Figurator {
	f.values = values
	return f
}

func (f *Figurator) Please() error {
	// if hooks were not explicitly set use default
	if len(f.hooks) == 0 {
		f.With(BaseHooks)
	}
	tpe := reflect.Indirect(reflect.ValueOf(f.target)).Type()
	vle := reflect.Indirect(reflect.ValueOf(f.target))
	for fi := 0; fi < tpe.NumField(); fi++ {
		fieldType := tpe.Field(fi)
		fieldValue := vle.Field(fi)
		figTag := fieldType.Tag.Get(tag)
		if figTag == "" {
			figTag = toSnakeCase(fieldType.Name)
		}
		raw, hasRaw := f.values[figTag]
		if !hasRaw {
			continue
		}
		if hook, ok := f.hooks[fieldType.Type.String()]; ok {
			value, err := hook(raw)
			if err != nil {
				return errors.Wrap(err, fmt.Sprintf("failed to figure out %s", fieldType.Name))
			}
			fieldValue.Set(value)
		}
	}

	return nil
}
