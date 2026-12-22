package study

import (
	"math"
	"time"
)

// MemoryState stores the spaced-repetition state for a single (user, word) pair.
type MemoryState struct {
	Reps         int
	IntervalDays float64
	Ease         float64
	Lapses       int
	Stability    float64
	LastResult   int
	LastReviewAt time.Time
	NextReviewAt time.Time
}

const (
	StageNew       = "new"
	StageLearning  = "learning"
	StageReviewing = "reviewing"
	StageMastered  = "mastered"

	defaultEase    = 2.5
	minEase        = 1.3
	maxEase        = 3.0
	maxIntervalDay = 180.0
	relearnDays    = 10.0 / 1440.0 // 10 minutes after a lapse
	// At t = interval_days, R = exp(-interval_days / stability) ~= 0.70 (ln(0.70) ~= -0.3567).
	retentionDecayFactor = 0.3567
)

// DefaultMemoryState returns the initial state for a never-reviewed word.
func DefaultMemoryState(now time.Time) MemoryState {
	return MemoryState{
		Reps:         0,
		IntervalDays: 0,
		Ease:         defaultEase,
		Lapses:       0,
		Stability:    0.5,
		LastResult:   0,
		LastReviewAt: now.UTC(),
		NextReviewAt: now.UTC(),
	}
}

// ComputeNextMemory updates SM-2 / Ebbinghaus-inspired memory parameters based on recall result.
func ComputeNextMemory(prev MemoryState, correct bool, now time.Time) MemoryState {
	now = now.UTC()
	next := prev
	if next.Ease <= 0 {
		next.Ease = defaultEase
	}

	if correct {
		next.Reps++
		next.LastResult = 1
		switch next.Reps {
		case 1:
			if next.Lapses > 0 {
				next.IntervalDays = 0.5 // 12 hours for previously missed words
			} else {
				next.IntervalDays = 1.0
			}
		case 2:
			next.IntervalDays = 3.0
		case 3:
			next.IntervalDays = 7.0
		default:
			base := next.IntervalDays
			if base < 7.0 {
				base = 7.0
			}
			next.IntervalDays = math.Round(base*next.Ease*10) / 10
		}
		if next.IntervalDays > maxIntervalDay {
			next.IntervalDays = maxIntervalDay
		}
		next.Ease = clampFloat(next.Ease+0.08, minEase, maxEase)
		next.Stability = math.Max(next.IntervalDays/retentionDecayFactor, 0.5)
	} else {
		next.Reps = 0
		next.Lapses++
		next.LastResult = 0
		next.Ease = clampFloat(next.Ease-0.2, minEase, maxEase)
		next.IntervalDays = relearnDays
		next.Stability = math.Max(relearnDays/retentionDecayFactor, 0.04)
	}

	next.LastReviewAt = now
	next.NextReviewAt = now.Add(time.Duration(next.IntervalDays * float64(24*time.Hour)))
	return next
}

// EstimateRetention returns the estimated memory retention in [0, 100] at time `at`.
// Uses exponential Ebbinghaus decay: R(t) = exp(-elapsedDays / stability).
func EstimateRetention(state MemoryState, at time.Time) int {
	if state.LastReviewAt.IsZero() {
		return 0
	}
	elapsedDays := at.UTC().Sub(state.LastReviewAt.UTC()).Hours() / 24.0
	if elapsedDays <= 0 {
		if state.LastResult == 0 {
			return 35
		}
		return 100
	}
	stability := state.Stability
	if stability <= 0 {
		stability = 0.25
	}
	r := math.Exp(-elapsedDays / stability)
	if state.LastResult == 0 && r > 0.6 {
		r = 0.6
	}
	pct := int(math.Round(r * 100))
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// MemoryStage classifies a word's current mastery stage.
func MemoryStage(reps int, intervalDays float64, hasRecord bool) string {
	if !hasRecord {
		return StageNew
	}
	if reps <= 0 || intervalDays < 1.0 {
		return StageLearning
	}
	if intervalDays >= 21.0 {
		return StageMastered
	}
	return StageReviewing
}

func clampFloat(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
