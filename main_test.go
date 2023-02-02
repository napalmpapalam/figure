package figure

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/distributed_lab/logan/v3/errors"
)

func TestFigurator_Please(t *testing.T) {
	os.Setenv("TEST_VAR_1", "1")
	os.Setenv("TEST_VAR_2", "1")
	os.Setenv("TEST_VAR_3", "1")

	type Config struct {
		SomeField       int `fig:"foo"`
		AnotherField    int `fig:"-"`
		RequiredField   int `fig:"bar,required"`
		SomeAndEnvField int `fig:"too,env" envfig:"TEST_VAR_1"`
		EnvField        int `fig:"kha,env" envfig:"TEST_VAR_2"`
		EnvOnlyField    int `fig:",env_only" envfig:"TEST_VAR_3"`
	}

	cases := []struct {
		name       string
		configData map[string]interface{}
		expected   Config
		err        error
	}{
		{
			name: "check field with tag ignore is not set",
			configData: map[string]interface{}{
				"foo":         123,
				"another_var": 321,
				"bar":         666,
				"too":         312,
			},
			expected: Config{
				SomeField:       123,
				AnotherField:    0,
				RequiredField:   666,
				SomeAndEnvField: 312,
				EnvField:        1,
				EnvOnlyField:    1,
			},
			err: nil,
		},
		{
			name: "check err if not enough data for tag required",
			configData: map[string]interface{}{
				"foo":         123,
				"another_var": 321,
			},
			expected: Config{},
			err:      ErrRequiredValue,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			config := Config{}
			err := Out(&config).From(c.configData).Please()
			if c.err == nil {
				assert.EqualValues(t, c.expected, config)
			}

			assert.Equal(t, c.err, errors.Cause(err))
		})
	}
}

func TestInt64Slice(t *testing.T) {
	type TestStruct struct {
		SomeSlice []int64 `fig:"some_slice"`
	}

	testValue := []int64{17, 42}
	testData := TestStruct{}

	err := Out(&testData).From(map[string]interface{}{"some_slice": testValue}).Please()
	assert.NoError(t, err)
	assert.EqualValues(t, testValue, testData.SomeSlice)
}

func TestSliceConfigSource(t *testing.T) {
	var someSlice []int64
	testValue := []int64{17, 42}

	err := Out(&someSlice).FromInterface(testValue).Please()
	assert.NoError(t, err)
	assert.EqualValues(t, testValue, someSlice)
}

func TestPrimitiveConfigSource(t *testing.T) {
	var someInt int64
	testValue := int64(42)

	err := Out(&someInt).FromInterface(testValue).Please()
	assert.NoError(t, err)
	assert.EqualValues(t, testValue, someInt)
}
