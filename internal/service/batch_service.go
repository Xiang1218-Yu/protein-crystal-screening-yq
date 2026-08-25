package service

import (
	"strings"
	"time"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

type BatchInput struct {
	SampleID          string    `json:"sample_id"`
	BaseLabel         string    `json:"base_label"`
	PHValues          []float64 `json:"ph_values"`
	Precipitant       string    `json:"precipitant"`
	PrecipitantValues []float64 `json:"precipitant_values"`
	Salt              string    `json:"salt"`
	SaltMolar         float64   `json:"salt_molar"`
	Additive          string    `json:"additive"`
	Temperature       float64   `json:"temperature"`
	Notes             string    `json:"notes"`
}

type BatchService struct {
	state  *State
	policy Policy
}

type BatchInsight struct {
	BatchID   domain.ID                         `json:"batch_id"`
	Stats     science.MatrixStats               `json:"stats"`
	Coverage  float64                           `json:"coverage"`
	Nearest   []domain.CrystallizationCondition `json:"nearest"`
	Summaries []string                          `json:"summaries"`
}

func (service *BatchService) Create(input BatchInput, actor string) (domain.ScreenBatch, *domain.AppError) {
	sampleID := domain.ID(strings.TrimSpace(input.SampleID))
	if len(input.PHValues) == 0 || len(input.PrecipitantValues) == 0 {
		return domain.ScreenBatch{}, domain.NewError(domain.InvalidInput, "matrix_empty", "pH 和沉淀剂梯度至少各提供一个值")
	}
	phValues := science.NormalizeGradient(input.PHValues, 2, 12)
	precipitantValues := science.NormalizeGradient(input.PrecipitantValues, 0, 100)

	// 整个“预留版本 → 校验 → 落库”在同一个写锁临界区内完成：
	// 版本只有在批次真正落库时才算被占用，失败的批次不会留号，
	// 因此并发与串行下列表/实验记录的条件版本都唯一且连续。
	var batch domain.ScreenBatch
	var appErr *domain.AppError
	func() {
		service.state.mu.Lock()
		defer service.state.mu.Unlock()

		sample, ok := service.state.Samples[sampleID]
		if !ok {
			appErr = domain.Explain(domain.ErrNotFound, "样品 "+sampleID.String())
			return
		}
		if !sample.CanStartBatch() {
			appErr = domain.Explain(domain.ErrBatchBlocked, sample.GateReason)
			return
		}
		version := reserveConditionVersion(service.state, sample.ConstructID)
		matrix := science.ExpandConditionMatrix(science.MatrixRequest{
			ConstructID:       sample.ConstructID,
			BaseLabel:         input.BaseLabel,
			PHValues:          phValues,
			Precipitant:       input.Precipitant,
			PrecipitantValues: precipitantValues,
			Salt:              input.Salt,
			SaltMolar:         input.SaltMolar,
			Additive:          input.Additive,
			Temperature:       input.Temperature,
		}, version)
		if matrix.ValidCount() == 0 {
			reclaimConditionVersion(service.state, sample.ConstructID, version)
			appErr = domain.NewError(domain.InvalidInput, "matrix_invalid", "条件矩阵没有可执行条件")
			return
		}
		batch = domain.NewBatch(sample, matrix, time.Now())
		batch.Notes = strings.TrimSpace(input.Notes)
		service.state.Batches[batch.ID] = batch
		for _, condition := range matrix.Conditions {
			service.state.ConditionByID[condition.ID] = condition
		}
		service.state.Events = append(service.state.Events, domain.NewEvent(domain.EventBatchStarted, batch.ID, "条件矩阵版本 "+itoa(int(version))+" 已启动", actor))
	}()
	if appErr != nil {
		return domain.ScreenBatch{}, appErr
	}
	return batch, nil
}

func (service *BatchService) Insight(id domain.ID) (BatchInsight, *domain.AppError) {
	batch, err := service.Find(id)
	if err != nil {
		return BatchInsight{}, err
	}
	nearest := []domain.CrystallizationCondition{}
	summaries := make([]string, 0, len(batch.ConditionSet.Conditions))
	for _, condition := range batch.ConditionSet.Conditions {
		summaries = append(summaries, condition.Summary())
	}
	if len(batch.ConditionSet.Conditions) > 0 {
		nearest = science.NearestConditions(batch.ConditionSet.Conditions[0], batch.ConditionSet, 3)
	}
	return BatchInsight{
		BatchID:   batch.ID,
		Stats:     science.SummarizeMatrix(batch.ConditionSet),
		Coverage:  science.MatrixCoverage(batch.ConditionSet),
		Nearest:   nearest,
		Summaries: summaries,
	}, nil
}

func (service *BatchService) List() []domain.ScreenBatch {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	items := make([]domain.ScreenBatch, 0, len(service.state.Batches))
	for _, batch := range service.state.Batches {
		items = append(items, batch)
	}
	sortBatches(items)
	return items
}

func (service *BatchService) Find(id domain.ID) (domain.ScreenBatch, *domain.AppError) {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	batch, ok := service.state.Batches[id]
	if !ok {
		return domain.ScreenBatch{}, domain.Explain(domain.ErrNotFound, "批次 "+id.String())
	}
	return batch, nil
}

func (service *BatchService) Conditions(id domain.ID) []domain.CrystallizationCondition {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	batch, ok := service.state.Batches[id]
	if !ok {
		return nil
	}
	return append([]domain.CrystallizationCondition(nil), batch.ConditionSet.Conditions...)
}

// reserveConditionVersion 在已持有的写锁内原子地为构造体分配下一个条件版本，
// 并立即将高水位写入 BatchVersions，使并发批次各自读到不同的版本。
// 调用方必须已持有 service.state.mu，并在同一临界区内提交批次或调用 reclaim 归还版本。
func reserveConditionVersion(state *State, constructID domain.ID) domain.Version {
	high, seen := state.BatchVersions[constructID]
	if !seen {
		// 兼容历史数据：从未记录过高水位时回填到已有批次的最大版本。
		high = latestBatchVersion(state, constructID)
	}
	version := high.Next()
	state.BatchVersions[constructID] = version
	return version
}

// reclaimConditionVersion 归还刚刚预留的版本，把高水位恢复到预留前的值，
// 使失败的批次不留号，保证版本序列连续。仅用于批次尚未落库的失败路径。
// 调用方必须已持有 service.state.mu，且归还的版本正是 BatchVersions 的当前值。
func reclaimConditionVersion(state *State, constructID domain.ID, version domain.Version) {
	if current, ok := state.BatchVersions[constructID]; !ok || current != version {
		return
	}
	if version <= 1 {
		delete(state.BatchVersions, constructID)
	} else {
		state.BatchVersions[constructID] = version - 1
	}
}

// latestBatchVersion 扫描已落库批次，返回指定构造体的最大条件版本；无则返回 0。
// 仅用于首次为该构造体预留版本时建立高水位基准。
func latestBatchVersion(state *State, constructID domain.ID) domain.Version {
	var version domain.Version
	for _, batch := range state.Batches {
		if batch.ConstructID == constructID && batch.ConditionSet.Version > version {
			version = batch.ConditionSet.Version
		}
	}
	return version
}

func sortBatches(items []domain.ScreenBatch) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].StartedAt > items[i].StartedAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	result := ""
	for value > 0 {
		result = string(rune('0'+value%10)) + result
		value /= 10
	}
	return result
}
