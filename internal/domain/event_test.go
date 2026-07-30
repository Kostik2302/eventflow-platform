package domain

import "testing"

func TestEventInputValidate(t *testing.T) {
	tests := []struct {
		name  string
		input EventInput
		valid bool
	}{
		{name: "valid", input: EventInput{UserID: "user-1", Type: "page_view"}, valid: true},
		{name: "missing user", input: EventInput{Type: "page_view"}, valid: false},
		{name: "missing type", input: EventInput{UserID: "user-1"}, valid: false},
		{name: "long type", input: EventInput{UserID: "user-1", Type: string(make([]byte, 81))}, valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.input.Validate()
			if test.valid && err != nil {
				t.Fatalf("expected valid input, got %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
