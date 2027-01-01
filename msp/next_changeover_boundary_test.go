package msp_test

import (
	"errors"
	"testing"
	"time"

	"github.com/taigrr/most-specific-period/msp"
)

func TestNextChangeOverStrictBoundaries(t *testing.T) {
	start := time.Date(2027, time.January, 1, 12, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	next := end.Add(time.Hour)
	final := next.Add(time.Hour)
	periods := []msp.Period{
		msp.TimeWindow{StartTime: start, EndTime: end, Identifier: "first"},
		// An internal endpoint that does not change the selected identifier
		// must not be returned as a changeover.
		msp.TimeWindow{StartTime: start.Add(time.Minute), EndTime: start.Add(2 * time.Minute), Identifier: "first"},
		msp.TimeWindow{StartTime: next, EndTime: final, Identifier: "second"},
	}
	tests := []struct {
		name    string
		query   time.Time
		want    time.Time
		wantErr error
	}{
		{name: "before start", query: start.Add(-time.Nanosecond), want: start},
		{name: "at start", query: start, want: end},
		{name: "hidden boundary", query: start.Add(time.Minute), want: end},
		{name: "before end", query: end.Add(-time.Nanosecond), want: end},
		{name: "at end enters gap", query: end, want: next},
		{name: "inside gap", query: end.Add(time.Nanosecond), want: next},
		{name: "at next start", query: next, want: final},
		{name: "before final", query: final.Add(-time.Nanosecond), want: final},
		{name: "at final", query: final, wantErr: msp.ErrNoNextChangeover},
		{name: "after final", query: final.Add(time.Nanosecond), wantErr: msp.ErrNoNextChangeover},
		{name: "same instant different zone", query: end.In(time.FixedZone("offset", -5*60*60)), want: next},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := msp.GetNextChangeOver(test.query, periods...)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("GetNextChangeOver error = %v, want %v", err, test.wantErr)
			}
			if !got.Equal(test.want) {
				t.Errorf("GetNextChangeOver = %v, want %v", got, test.want)
			}
		})
	}
}
