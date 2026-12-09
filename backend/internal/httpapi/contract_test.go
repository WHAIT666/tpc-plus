package httpapi

import (
	"reflect"
	"strings"
	"testing"
)

// The exercise the app receives must never be able to carry the answer
// (ADR-022). This pins the generated type, so a change to the contract that
// adds such a field fails here before any handler exists.
func TestExerciseCarriesNoAnswer(t *testing.T) {
	forbidden := []string{"answer", "correct", "misconception", "expected", "key", "seed"}

	typ := reflect.TypeFor[Exercise]()
	for i := range typ.NumField() {
		name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
		for _, bad := range forbidden {
			if strings.Contains(name, bad) {
				t.Errorf("Exercise has field %q, which could leak the answer", name)
			}
		}
	}
}

// Typing nonsense must never reveal the answer, so expected is optional in
// the result and the handler can leave it out for invalid input.
func TestAnswerResultExpectedIsOptional(t *testing.T) {
	f, ok := reflect.TypeFor[AnswerResult]().FieldByName("Expected")
	if !ok {
		t.Fatal("AnswerResult has no Expected field")
	}
	if f.Type.Kind() != reflect.Pointer || !strings.Contains(f.Tag.Get("json"), "omitempty") {
		t.Errorf("AnswerResult.Expected is %v with tag %q; want an optional pointer", f.Type, f.Tag.Get("json"))
	}
}
