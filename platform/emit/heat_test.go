package emit

import (
	"strings"
	"testing"
)

// Each change has to find its place in the piece, and each second form a first one.
func TestSecondForms(t *testing.T) {
	for _, all := range []map[string][]string{apart, jobEdits} {
		for name, edits := range all {
			if len(edits) != 2 || strings.Count(runtime[name], edits[0]) != 1 {
				t.Errorf("%s doesn't have the text once that heat.go changes: %s", name, edits[0])
			}
		}
	}
	for second, first := range firstForm {
		if runtime[first] == "" || !strings.HasPrefix(runtime[second], "const "+second+"=") {
			t.Errorf("there is no piece %s, or %s has the code %s", first, second, runtime[second])
		}
	}
}
