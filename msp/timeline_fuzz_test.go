package msp_test

import (
	"testing"
	"time"

	"github.com/taigrr/most-specific-period/msp"
)

// FuzzGenerateTimeline checks the flattened timeline against an independent
// integer-grid oracle, including gaps, ties, invalid ranges and empty IDs.
func FuzzGenerateTimeline(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 12, 1, 3, 7, 2, 5, 9, 0})
	f.Add([]byte{0, 4, 0, 4, 8, 0, 12, 16, 0})
	f.Add([]byte{8, 2, 1, 4, 4, 2, 0, 16, 3})
	f.Add([]byte{0, 8, 1, 0, 8, 2, 2, 10, 3})
	f.Fuzz(func(t *testing.T, data []byte) {
		// Bound the quadratic timeline algorithm's work per fuzz input.
		if len(data) > 48 {
			data = data[:48]
		}
		base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
		var periods []msp.Period
		for index := 0; index+2 < len(data); index += 3 {
			periods = append(periods, msp.TimeWindow{
				StartTime:  base.Add(time.Duration(data[index]%17) * time.Nanosecond),
				EndTime:    base.Add(time.Duration(data[index+1]%17) * time.Nanosecond),
				Identifier: []string{"", "A", "B", "C"}[data[index+2]%4],
			})
		}
		timeline := msp.GenerateTimeline(periods...)
		for index, window := range timeline {
			if !window.GetStartTime().Before(window.GetEndTime()) {
				t.Fatalf("non-positive window: %v", window)
			}
			if index > 0 && timeline[index-1].GetEndTime().After(window.GetStartTime()) {
				t.Fatalf("overlapping or unordered timeline: %v", timeline)
			}
		}
		for tick := 0; tick <= 16; tick++ {
			var winner msp.Period
			for _, candidate := range periods {
				start := int(candidate.GetStartTime().Sub(base))
				end := int(candidate.GetEndTime().Sub(base))
				if tick < start || tick >= end {
					continue
				}
				if winner == nil {
					winner = candidate
					continue
				}
				winnerStart := int(winner.GetStartTime().Sub(base))
				winnerLength := int(winner.GetEndTime().Sub(base)) - winnerStart
				length := end - start
				if length < winnerLength || (length == winnerLength &&
					(start > winnerStart || (start == winnerStart && candidate.GetIdentifier() > winner.GetIdentifier()))) {
					winner = candidate
				}
			}
			ts := base.Add(time.Duration(tick) * time.Nanosecond)
			var actual msp.Period
			for _, window := range timeline {
				if !ts.Before(window.GetStartTime()) && ts.Before(window.GetEndTime()) {
					actual = window
				}
			}
			if (winner == nil) != (actual == nil) {
				t.Fatalf("tick %d: coverage mismatch: winner=%v actual=%v inputs=%v", tick, winner, actual, periods)
			}
			if winner != nil && winner.GetIdentifier() != actual.GetIdentifier() {
				t.Fatalf("tick %d: want ID %q, got %q", tick, winner.GetIdentifier(), actual.GetIdentifier())
			}
		}
	})
}
