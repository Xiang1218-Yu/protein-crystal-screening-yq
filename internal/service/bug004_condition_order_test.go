package service

import "testing"

func TestBug004ConditionOrderDoesNotReorderStored(t *testing.T) {
	runtime := NewRuntime(Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
	})
	sample, err := runtime.Samples.Create(SampleInput{
		Name: "enzyme-order", Purity: 96, Aggregation: 2, Concentration: 3, StabilityScore: 0.8,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	batch, err := runtime.Batches.Create(BatchInput{
		SampleID: sample.ID.String(), PHValues: []float64{8, 6},
		Precipitant: "PEG", PrecipitantValues: []float64{90, 10},
		Salt: "NaCl", SaltMolar: 0.1,
	}, "test")
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}
	if _, err := runtime.Batches.Insight(batch.ID); err != nil {
		t.Fatalf("insight: %v", err)
	}
	conditions := runtime.Batches.Conditions(batch.ID)
	want := [][2]float64{{6, 10}, {6, 90}, {8, 10}, {8, 90}}
	if len(conditions) != len(want) {
		t.Fatalf("condition count = %d, want %d", len(conditions), len(want))
	}
	for index, condition := range conditions {
		if condition.PH != want[index][0] || condition.PrecipitantPercent != want[index][1] {
			t.Fatalf("condition %d = (%.0f, %.0f), want (%.0f, %.0f)",
				index, condition.PH, condition.PrecipitantPercent, want[index][0], want[index][1])
		}
	}
}

func TestBug004ConditionOrderNearestCandidates(t *testing.T) {
	runtime := NewRuntime(Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
	})
	sample, err := runtime.Samples.Create(SampleInput{
		Name: "enzyme-nearest", Purity: 96, Aggregation: 2, Concentration: 3, StabilityScore: 0.8,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	batch, err := runtime.Batches.Create(BatchInput{
		SampleID: sample.ID.String(), PHValues: []float64{6, 8},
		Precipitant: "PEG", PrecipitantValues: []float64{10, 90},
		Salt: "NaCl", SaltMolar: 0.1,
	}, "test")
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}
	insight, err := runtime.Batches.Insight(batch.ID)
	if err != nil {
		t.Fatalf("insight: %v", err)
	}
	if len(insight.Nearest) != 3 {
		t.Fatalf("nearest count = %d, want 3", len(insight.Nearest))
	}
}
