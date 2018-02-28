package figure

import (
	"reflect"
	"testing"
)

func TestParseFieldTag(t *testing.T) {
	cases := []struct {
		name        string
		field       reflect.StructField
		expectedTag *Tag
	}{
		{
			name:        `FooBar`,
			field:       reflect.StructField{Name: `FooBar`, Tag: ``},
			expectedTag: &Tag{Key: `foo_bar`, IsRequired: false},
		},
		{
			name:        `foo`,
			field:       reflect.StructField{Name: ``, Tag: `fig:"foo"`},
			expectedTag: &Tag{Key: `foo`, IsRequired: false},
		},
		{
			name:        `fig:"-"`,
			field:       reflect.StructField{Name: ``, Tag: `fig:"-"`},
			expectedTag: nil,
		},
		{
			name:        `fig:"foo,required"`,
			field:       reflect.StructField{Name: ``, Tag: `fig:"foo,required"`},
			expectedTag: &Tag{Key: `foo`, IsRequired: true},
		},
		{
			name:        `fig:"foo,required,trash"`,
			field:       reflect.StructField{Name: ``, Tag: `fig:"foo,required,trash"`}, //tag with multiple attributes
			expectedTag: &Tag{Key: `foo`, IsRequired: true},
		},
	}

	for _, c := range cases {
		actualTag, _ := parseFieldTag(c.field)
		t.Run(c.name, func(t *testing.T) {
			if !reflect.DeepEqual(actualTag, c.expectedTag) {
				t.Errorf("expected %v got %v", c.expectedTag, actualTag)
			}
		})
	}
}

func TestParseFieldTagErr(t *testing.T) {
	cases := []struct {
		name  string
		field reflect.StructField
		err   error
	}{
		{
			name:  `Conflicting attribute`,
			field: reflect.StructField{Name: ``, Tag: `fig:"-,required"`},
			err:   ErrConflictingAttributes,
		},
		{
			name:  `Unknown attribute`,
			field: reflect.StructField{Name: ``, Tag: `fig:"foo,yoba"`},
			err:   ErrUnknownAttribute,
		},
	}

	for _, c := range cases {
		_, err := parseFieldTag(c.field)

		t.Run(c.name, func(t *testing.T) {
			if err.Error() != c.err.Error() {
				t.Errorf("expected %v got %v", c.err, err)
			}
		})
	}
}
