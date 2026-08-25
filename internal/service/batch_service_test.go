package service

import (
	"sync"
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

// newEligibleSample 构造一个通过质量门禁、可直接启动批次的样品。
func newEligibleSample(t *testing.T, runtime *Runtime) domain.ProteinSample {
	t.Helper()
	sample, err := runtime.Samples.Create(SampleInput{
		ConstructID:    "construct-A",
		Name:           "晶圆样品-并发回归",
		Buffer:         "HEPES pH 7.5",
		Purity:         98,
		Aggregation:    3,
		Concentration:  12,
		StabilityScore: 0.9,
	}, "quality-engine")
	if err != nil {
		t.Fatalf("创建样品失败：%v", err)
	}
	return sample
}

func batchInputFor(sample domain.ProteinSample) BatchInput {
	return BatchInput{
		SampleID:          string(sample.ID),
		BaseLabel:         "并发矩阵",
		PHValues:          []float64{6.5, 7.5, 8.5},
		Precipitant:       "PEG 4000",
		PrecipitantValues: []float64{10, 20, 30},
		Salt:              "NaCl",
		SaltMolar:         0.2,
		Additive:          "甘油",
		Temperature:       20,
	}
}

// TestConcurrentBatchesAssignUniqueVersions 复现并发启动批次时
// 出现“duplicate condition version across concurrent batches”的回归：
// 并行创建多组条件，所有批次必须拿到互不相同且连续的条件版本。
func TestConcurrentBatchesAssignUniqueVersions(t *testing.T) {
	const concurrency = 16
	runtime := NewRuntime(Policy{
		MinimumPurity:      92,
		MaximumAggregation: 8,
		MinimumStability:   0.6,
	})
	sample := newEligibleSample(t, runtime)

	var wg sync.WaitGroup
	results := make([]domain.ScreenBatch, concurrency)
	errs := make([]*domain.AppError, concurrency)
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func(index int) {
			defer wg.Done()
			batch, err := runtime.Batches.Create(batchInputFor(sample), "screening-operator")
			results[index] = batch
			errs[index] = err
		}(i)
	}
	wg.Wait()

	versions := make(map[domain.Version]int, concurrency)
	for i, err := range errs {
		if err != nil {
			t.Fatalf("批次 %d 创建失败：%v", i, err)
		}
		v := results[i].ConditionVersion()
		versions[v]++
		if versions[v] > 1 {
			t.Fatalf("失败断言：duplicate condition version %d across concurrent batches", v)
		}
	}
	if len(versions) != concurrency {
		t.Fatalf("并发批次版本不连续：期望 %d 个唯一版本，实际 %d 个", concurrency, len(versions))
	}
}

// TestConcurrentBatchesKeepVersionsContiguous 校验并发批次成功后
// 条件版本构成 1..N 的连续区间，列表与后续实验记录可据此判断矩阵轮次。
func TestConcurrentBatchesKeepVersionsContiguous(t *testing.T) {
	const concurrency = 12
	runtime := NewRuntime(Policy{
		MinimumPurity:      92,
		MaximumAggregation: 8,
		MinimumStability:   0.6,
	})
	sample := newEligibleSample(t, runtime)

	var wg sync.WaitGroup
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			if _, err := runtime.Batches.Create(batchInputFor(sample), "screening-operator"); err != nil {
				t.Errorf("批次创建失败：%v", err)
			}
		}()
	}
	wg.Wait()

	seen := make(map[domain.Version]bool, concurrency)
	for _, batch := range runtime.Batches.List() {
		if batch.ConstructID == sample.ConstructID {
			seen[batch.ConditionVersion()] = true
		}
	}
	for expected := domain.Version(1); expected <= domain.Version(concurrency); expected++ {
		if !seen[expected] {
			t.Fatalf("条件版本序列不连续：缺少版本 %d", expected)
		}
	}
}
