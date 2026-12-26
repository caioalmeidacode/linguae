package memory

import (
	"math"
	"time"
)

type Rating int

const (
	Again Rating = iota + 1
	Hard
	Good
	Easy
)

const (
	Retention   = 0.9
	maxInterval = 3650
	dayStarts   = 4 * time.Hour
)

var w = [21]float64{
	0.212, 1.2931, 2.3065, 8.2956, 6.4133, 0.8334, 3.0194, 0.001, 1.8722, 0.1666, 0.796,
	1.4835, 0.0614, 0.2629, 1.6483, 0.6014, 1.8729, 0.5425, 0.0912, 0.0658, 0.1542,
}

var (
	decay  = -w[20]
	factor = math.Pow(Retention, 1/decay) - 1
)

type Card struct {
	Stability  float64 `json:"stability"`
	Difficulty float64 `json:"difficulty"`
	Last       int     `json:"last"`
	Due        int     `json:"due"`
	Reviews    int     `json:"reviews"`
	Lapses     int     `json:"lapses"`
}

func Day(t time.Time) int {
	t = t.Add(-dayStarts)
	return int(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

func (c Card) Known() bool { return c.Reviews > 0 }

func (c Card) Recall(day int) float64 {
	if !c.Known() || c.Stability <= 0 {
		return 0
	}
	return recall(max(0, day-c.Last), c.Stability)
}

func (c Card) Review(r Rating, day int) Card {
	switch {
	case !c.Known():
		c.Stability = w[r-1]
		c.Difficulty = clampDifficulty(firstDifficulty(r))
	case day <= c.Last:
		c.Stability = sameDay(c.Stability, r)
		c.Difficulty = nextDifficulty(c.Difficulty, r)
	default:
		p := recall(day-c.Last, c.Stability)
		if r == Again {
			c.Stability = forgotten(c.Stability, c.Difficulty, p)
		} else {
			c.Stability = remembered(c.Stability, c.Difficulty, p, r)
		}
		c.Difficulty = nextDifficulty(c.Difficulty, r)
	}
	c.Stability = max(c.Stability, 0.001)
	if r == Again && c.Known() {
		c.Lapses++
	}
	c.Reviews++
	c.Last = max(day, c.Last)
	c.Due = c.Last + interval(c.Stability)
	return c
}

func recall(days int, stability float64) float64 {
	return math.Pow(1+factor*float64(days)/stability, decay)
}

func interval(stability float64) int {
	days := math.RoundToEven(stability / factor * (math.Pow(Retention, 1/decay) - 1))
	return int(min(max(days, 1), maxInterval))
}

func firstDifficulty(r Rating) float64 { return w[4] - math.Exp(w[5]*float64(r-1)) + 1 }

func clampDifficulty(d float64) float64 { return min(max(d, 1), 10) }

func nextDifficulty(d float64, r Rating) float64 {
	next := d + (10-d)*(-w[6]*float64(r-3))/9
	return clampDifficulty(w[7]*firstDifficulty(Easy) + (1-w[7])*next)
}

func sameDay(s float64, r Rating) float64 {
	grow := math.Exp(w[17]*(float64(r-3)+w[18])) * math.Pow(s, -w[19])
	if r != Again {
		grow = max(grow, 1)
	}
	return s * grow
}

func forgotten(s, d, p float64) float64 {
	long := w[11] * math.Pow(d, -w[12]) * (math.Pow(s+1, w[13]) - 1) * math.Exp((1-p)*w[14])
	return min(long, s/math.Exp(w[17]*w[18]))
}

func remembered(s, d, p float64, r Rating) float64 {
	bonus := 1.0
	switch r {
	case Hard:
		bonus = w[15]
	case Easy:
		bonus = w[16]
	}
	return s * (1 + math.Exp(w[8])*(11-d)*math.Pow(s, -w[9])*(math.Exp((1-p)*w[10])-1)*bonus)
}
