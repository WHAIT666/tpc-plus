package exact

// Alike reports whether x, solved, is a good example for e: the same kind of
// exercise (an example for a subtraction is a subtraction), and one that
// does not give e's answer away.
func Alike(e, x Exercise) bool {
	if x.SkillID != e.SkillID || x.Level != e.Level || x.Prompt == e.Prompt {
		return false
	}
	if len(x.StepBars) != len(e.StepBars) || len(x.Guide) != len(e.Guide) {
		return false
	}
	if e.Answer != nil {
		return x.Answer.Cmp(e.Answer) != 0
	}
	return rightOption(x) != rightOption(e)
}

// rightOption is the text of a choice's correct option.
func rightOption(e Exercise) string {
	for _, o := range e.Options {
		if o.Correct {
			return o.Text
		}
	}
	return ""
}
