package figure_test

import (
	"reflect"
	"testing"

	"gitlab.com/distributed_lab/figure"
)

func TestWithoutHook(t *testing.T) {
	type SomeStruct struct {
		AnotherInt    int    `fig:"another_int"`
		AnotherString string `fig:"another_string"`
	}

	type Config struct {
		SomeInt    int        `fig:"some_int"`
		SomeString string     `fig:"some_string"`
		SomeStruct SomeStruct `fig:"some_struct"`
		MoreInt    int        `fig:"more_int"`
	}

	c := Config{}

	err := figure.Out(&c).From(map[string]interface{}{
		"some_int":    1,
		"some_string": "satoshi",
		"some_struct": map[string]interface{}{"another_int": 5, "another_string": "another"},
		"more_int":    7,
	}).Please()
	if err != nil {
		t.Fatalf("expected nil error got %s", err)
	}

	expectedConfig := Config{
		SomeInt:    1,
		SomeString: "satoshi",
		SomeStruct: SomeStruct{AnotherInt: 5, AnotherString: "another"},
		MoreInt:    7,
	}
	if !reflect.DeepEqual(c, expectedConfig) {
		t.Errorf("expected %#v got %#v", expectedConfig, c)
	}
}

func TestPointerStruct(t *testing.T) {
	type SomeStruct struct {
		AnotherInt    int    `fig:"another_int"`
		AnotherString string `fig:"another_string"`
	}

	type Config struct {
		SomeInt     int         `fig:"some_int"`
		SomeString  string      `fig:"some_string"`
		SomeStructP *SomeStruct `fig:"some_struct"`
		MoreInt     int         `fig:"more_int"`
	}

	c := Config{}

	err := figure.Out(&c).From(map[string]interface{}{
		"some_int":    1,
		"some_string": "satoshi",
		"some_struct": map[string]interface{}{"another_int": 5, "another_string": "another"},
		"more_int":    7,
	}).Please()
	if err != nil {
		t.Fatalf("expected nil error got %s", err)
	}

	expectedConfig := Config{
		SomeInt:     1,
		SomeString:  "satoshi",
		SomeStructP: &SomeStruct{AnotherInt: 5, AnotherString: "another"},
		MoreInt:     7,
	}
	if !reflect.DeepEqual(c, expectedConfig) {
		t.Errorf("expected %#v got %#v", expectedConfig, c)
	}
}
