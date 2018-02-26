package figure_test

import (
	"reflect"
	"testing"

	"gitlab.com/distributed_lab/figure"
)

func TestFigTag(t *testing.T) {
	type Config struct {
		Bar int `fig:"foo"`
		Foo int `fig:"bar"`
	}

	config := new(Config)

	expected := &Config{
		Foo: 23,
		Bar: 42,
	}

	err := figure.
		Out(config).
		From(map[string]interface{}{
			"foo": 42,
			"bar": 23,
		}).Please()
	if err != nil {
		t.Fatalf("expected nil error got %s", err)
	}

	if !reflect.DeepEqual(expected, config) {
		t.Errorf("expected %#v got %#v", expected, config)
	}
}

func TestParseFieldTag(t *testing.T) {
	cases := []struct {
		fieldTag                  string
		expectedMainAttribute     string
		expectedAdditionAttribute string
	}{
		{
			fieldTag:                  "foo",
			expectedMainAttribute:     "foo",
			expectedAdditionAttribute: "",
		},
		{
			fieldTag:                  "foo,required",
			expectedMainAttribute:     "foo",
			expectedAdditionAttribute: "required",
		},
		{
			fieldTag:                  "foo,-",
			expectedMainAttribute:     "foo",
			expectedAdditionAttribute: "-",
		},
	}

	for _, c := range cases {
		mainAttribute, additionAttribute, _ := figure.ParseFieldTag(c.fieldTag)

		if !reflect.DeepEqual(c.expectedMainAttribute, mainAttribute) {
			t.Errorf("expected %#v got %#v", c.expectedMainAttribute, mainAttribute)
		}

		if !reflect.DeepEqual(c.expectedAdditionAttribute, additionAttribute) {
			t.Errorf("expected %#v got %#v", c.expectedAdditionAttribute, additionAttribute)
		}
	}
}

//test on to many arguments
func TestParseFieldTagErr(t *testing.T) {
	fieldTag := "foo,required,-,23,42"

	_, _, err := figure.ParseFieldTag(fieldTag)

	if err == nil {
		t.Fatal()
	}
}
