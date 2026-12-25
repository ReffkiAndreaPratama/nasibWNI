package scoring

type Profile struct {
	DurationMinutes     int            `json:"duration_minutes"`
	TWKPointsPerCorrect int            `json:"twk_points_per_correct"`
	TIUPointsPerCorrect int            `json:"tiu_points_per_correct"`
	TKPWeights          map[string]int `json:"tkp_weights"`
	MinTWk              int            `json:"min_twk"`
	MinTIU              int            `json:"min_tiu"`
	MinTKP              int            `json:"min_tkp"`
	MinTotal            int            `json:"min_total"`
}

type Answer struct {
	Section    string
	CorrectKey string
	ChosenKey  string
}

type Result struct {
	TWkScore     int  `json:"twk_score"`
	TIUScore     int  `json:"tiu_score"`
	TKPScore     int  `json:"tkp_score"`
	TotalScore   int  `json:"total_score"`
	Passed       bool `json:"passed"`
	CorrectCount int  `json:"correct_count"`
	WrongCount   int  `json:"wrong_count"`
	EmptyCount   int  `json:"empty_count"`
}

func ScoreAttempt(p Profile, answers []Answer) Result {
	var r Result
	for _, a := range answers {
		if a.ChosenKey == "" {
			r.EmptyCount++
			continue
		}
		if a.ChosenKey == a.CorrectKey {
			r.CorrectCount++
		} else {
			r.WrongCount++
		}
		switch a.Section {
		case "TWK":
			if a.ChosenKey == a.CorrectKey {
				r.TWkScore += p.TWKPointsPerCorrect
			}
		case "TIU":
			if a.ChosenKey == a.CorrectKey {
				r.TIUScore += p.TIUPointsPerCorrect
			}
		case "TKP":
			r.TKPScore += p.TKPWeights[a.ChosenKey]
		}
	}
	r.TotalScore = r.TWkScore + r.TIUScore + r.TKPScore
	r.Passed = r.TWkScore >= p.MinTWk && r.TIUScore >= p.MinTIU &&
		r.TKPScore >= p.MinTKP && r.TotalScore >= p.MinTotal
	return r
}
