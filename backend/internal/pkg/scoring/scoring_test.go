package scoring

import "testing"

func TestScoreAttempt(t *testing.T) {
	p := Profile{
		TWKPointsPerCorrect: 5, TIUPointsPerCorrect: 5,
		TKPWeights: map[string]int{"A": 1, "B": 2, "C": 3, "D": 4, "E": 5},
		MinTWk: 10, MinTIU: 10, MinTKP: 10, MinTotal: 30,
	}
	answers := []Answer{
		{Section: "TWK", CorrectKey: "A", ChosenKey: "A"},
		{Section: "TIU", CorrectKey: "C", ChosenKey: "C"},
		{Section: "TKP", CorrectKey: "C", ChosenKey: "E"},
		{Section: "TWK", CorrectKey: "B", ChosenKey: ""},
	}
	r := ScoreAttempt(p, answers)
	if r.TWkScore != 5 || r.TIUScore != 5 || r.TKPScore != 5 || r.TotalScore != 15 || r.Passed {
		t.Fatalf("unexpected score: %+v", r)
	}
	if r.CorrectCount != 2 || r.WrongCount != 1 || r.EmptyCount != 1 {
		t.Fatalf("unexpected counts: %+v", r)
	}
}
