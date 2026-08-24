package service

import (
	"fmt"
	"sync"
	"testing"
)

func TestBug007SampleEventRaceConcurrentCreationSafe(t *testing.T) {
	runtime := NewRuntime(Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
	})
	const workers = 20
	var wait sync.WaitGroup
	wait.Add(workers)
	for index := 0; index < workers; index++ {
		index := index
		go func() {
			defer wait.Done()
			_, err := runtime.Samples.Create(SampleInput{
				Name:           fmt.Sprintf("parallel-%d", index),
				Purity:         96,
				Aggregation:    2,
				Concentration:  3,
				StabilityScore: 0.8,
			}, "test")
			if err != nil {
				t.Errorf("create sample %d: %v", index, err)
			}
		}()
	}
	wait.Wait()
	if got := len(runtime.Audits.Events(1000)); got < workers*2 {
		t.Fatalf("audit events = %d, want at least %d", got, workers*2)
	}
}

func TestBug007SampleEventRaceSequentialRegression(t *testing.T) {
	runtime := NewRuntime(Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
	})
	for index := 0; index < 2; index++ {
		_, err := runtime.Samples.Create(SampleInput{
			Name: fmt.Sprintf("serial-%d", index), Purity: 96,
			Aggregation: 2, Concentration: 3, StabilityScore: 0.8,
		}, "test")
		if err != nil {
			t.Fatalf("create sample: %v", err)
		}
	}
	if got := len(runtime.Audits.Events(100)); got < 4 {
		t.Fatalf("audit events = %d, want at least 4", got)
	}
}
