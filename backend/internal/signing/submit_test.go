package signing

import "testing"

func TestValidateAnswers(t *testing.T) {
	checked := true
	for _, tc := range []struct {
		name   string
		field  assignment
		answer answer
		valid  bool
	}{
		{"required checkbox", assignment{Type: "checkbox", Required: true}, answer{}, false},
		{"checked", assignment{Type: "checkbox", Required: true}, answer{Checked: &checked}, true},
		{"typed signature", assignment{Type: "signature", Required: true}, answer{Method: "typed", Text: "Alex"}, true},
		{"missing signature", assignment{Type: "signature", Required: true}, answer{Method: "typed"}, false},
		{"invalid image", assignment{Type: "initials"}, answer{Method: "uploaded", Image: "YQ=="}, false},
		{"optional cleared drawing", assignment{Type: "initials"}, answer{Method: "drawn"}, true},
		{"misplaced signature", assignment{Type: "text"}, answer{Method: "drawn"}, false},
		{"invalid date", assignment{Type: "date"}, answer{Text: "2026-02-31"}, false},
		{"invalid email", assignment{Type: "email"}, answer{Text: "Alex"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validate(tc.field, tc.answer)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
		})
	}
}
