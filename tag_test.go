package figure

import (
	"reflect"
	"testing"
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

	err :=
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
		field                     reflect.StructField
		expectedMainAttribute     string
		expectedAdditionAttribute string
	}{
		{
			field: reflect.StructField{Name: `Foo`, Tag: ``},
			expectedMainAttribute:     `foo`,
			expectedAdditionAttribute: ``,
		},
		{
			field: reflect.StructField{Name: `Foo`, Tag: `fig:"bar,required"`},
			expectedMainAttribute:     `bar`,
			expectedAdditionAttribute: `required`,
		},
		{
			field: reflect.StructField{Name: `Foo`, Tag: `fig:"bar,-"`},
			expectedMainAttribute:     `bar`,
			expectedAdditionAttribute: `-`,
		},
	}

	for _, c := range cases {
		mainAttribute, additionAttribute, _ := parseFieldTag(c.field)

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
	field := reflect.StructField{Name: `Foo`, Tag: `fig:"foo,bar,required,-,42,etc"`}

	_, _, err := parseFieldTag(field)

	if err == nil {
		t.Fatal()
	}
}
