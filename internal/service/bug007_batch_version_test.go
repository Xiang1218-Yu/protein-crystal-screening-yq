package service

import (
	"sync"
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

func newBatchVersionRuntime() *Runtime {
	return NewRuntime(Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
		MinimumCrystalSize: 20, MinimumIntegrity: 0.62,
		MinimumBirefringence: 0.25, MinimumConfidence: 0.58,
	})
}

func createVersionSample(t *testing.T, runtime *Runtime) string {
	t.Helper()
	sample, err := runtime.Samples.Create(SampleInput{
		ConstructID: "construct-version-test", Name: "version-sample",
		Purity: 96, Aggregation: 2, Concentration: 3, StabilityScore: 0.8,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	return sample.ID.String()
}

func createVersionBatch(runtime *Runtime, sampleID string) *domain.AppError {
	_, err := runtime.Batches.Create(BatchInput{
		SampleID: sampleID, PHValues: []float64{6},
		Precipitant: "PEG", PrecipitantValues: []float64{20},
		Salt: "NaCl", SaltMolar: 0.1,
	}, "test")
	return err
}

func TestBug007BatchVersionConcurrentCreatesRemainUnique(t *testing.T) {
	runtime := newBatchVersionRuntime()
	sampleID := createVersionSample(t, runtime)
	const total = 24
	var wait sync.WaitGroup
	errs := make(chan *domain.AppError, total)
	for index := 0; index < total; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			errs <- createVersionBatch(runtime, sampleID)
		}()
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("create concurrent batch: %v", err)
		}
	}
	batches := runtime.Batches.List()
	versions := map[int]bool{}
	for _, batch := range batches {
		version := int(batch.ConditionSet.Version)
		if versions[version] {
			t.Fatalf("duplicate condition version %d across concurrent batches", version)
		}
		versions[version] = true
	}
	if len(versions) != total {
		t.Fatalf("unique versions = %d, want %d", len(versions), total)
	}
}

func TestBug007BatchVersionSequentialCreatesAdvance(t *testing.T) {
	runtime := newBatchVersionRuntime()
	sampleID := createVersionSample(t, runtime)
	for index := 0; index < 3; index++ {
		if err := createVersionBatch(runtime, sampleID); err != nil {
			t.Fatalf("create sequential batch %d: %v", index, err)
		}
	}
	batches := runtime.Batches.List()
	versions := map[int]bool{}
	for _, batch := range batches {
		versions[int(batch.ConditionSet.Version)] = true
	}
	if len(versions) != 3 {
		t.Fatalf("unique sequential versions = %d, want 3", len(versions))
	}
}
