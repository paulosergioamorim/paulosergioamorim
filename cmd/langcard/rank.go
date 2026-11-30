package main

import "math"

type grade struct {
	Level      string
	Percentile float64
}

var levels = []struct {
	max  float64
	name string
}{
	{12.5, "A+"},
	{25, "A"},
	{37.5, "A-"},
	{50, "B+"},
	{62.5, "B"},
	{75, "B-"},
	{87.5, "C+"},
	{100, "C"},
}

func expCDF(x float64) float64 {
	return 1 - math.Exp2(-x)
}

func logNormalCDF(x float64) float64 {
	return x / (1 + x)
}

func rank(s stats) grade {
	weighted := 2*expCDF(float64(s.Commits)/250) +
		3*expCDF(float64(s.PRs)/50) +
		1*expCDF(float64(s.Issues)/25) +
		1*expCDF(float64(s.Reviews)/2) +
		4*logNormalCDF(float64(s.Stars)/50) +
		1*logNormalCDF(float64(s.Followers)/10)
	p := 100 * (1 - weighted/12)
	for _, l := range levels {
		if p <= l.max {
			return grade{Level: l.name, Percentile: p}
		}
	}
	return grade{Level: "C", Percentile: p}
}
