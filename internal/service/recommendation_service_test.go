package service

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

func seedConditionForProtectantTest(t *testing.T, runtime *Runtime) domain.CrystallizationCondition {
	t.Helper()
	// CompatibleWindow(condition) = base..base+spread, with
	//   base  = 8 + PrecipitantPercent/20 = 8 + 20/20 = 9
	//   spread = max(3, 8 - SaltMolar)  = max(3, 8 - 0.2) = 7.8
	// so the window is [9.0, 16.8]. 25% is out of window; 12% is inside.
	condition := domain.CrystallizationCondition{
		ID:                 domain.NewID("condition"),
		ConstructID:        domain.NewID("construct"),
		Version:            1,
		Label:              "PEG 优化矩阵 pH 7.0",
		PH:                 7.0,
		Precipitant:        "PEG 3350",
		PrecipitantPercent: 20,
		Salt:               "NaCl",
		SaltMolar:          0.2,
		Temperature:        18,
	}
	runtime.State.ConditionByID[condition.ID] = condition
	return condition
}

func TestProtectantOutOfWindowKeepsAlternativeAndCreatesRecommendation(t *testing.T) {
	runtime := NewRuntime(Policy{})
	condition := seedConditionForProtectantTest(t, runtime)

	item, err := runtime.Recommendations.Protectant(ProtectantInput{
		ConditionID:   condition.ID.String(),
		Name:          "glycerol",
		Concentration: 25.0, // 在 [9.0, 16.8] 窗口之外
	})
	if err != nil {
		t.Fatalf("提交保护剂失败: %v", err)
	}

	if item.Status != "review" {
		t.Fatalf("窗口外保护剂应进入复核 (status=review)，实际 %q", item.Status)
	}
	if item.Alternative == "" {
		t.Fatal("返回结果必须保留替代方案，否则实验员只能重新猜测下一步梯度")
	}

	recommendations := runtime.Recommendations.List()
	if len(recommendations) != 1 {
		t.Fatalf("应生成 1 条复核建议，实际 %d 条", len(recommendations))
	}
	rec := recommendations[0]
	if rec.SourceID != condition.ID {
		t.Fatalf("复核建议应关联到条件 %s，实际 %s", condition.ID, rec.SourceID)
	}
	if rec.Reason == "" {
		t.Fatal("复核建议应携带不兼容原因（替代方案文本）")
	}
	if rec.Decision != domain.ReviewPending {
		t.Fatalf("新生成的复核建议应为 pending，实际 %q", rec.Decision)
	}
}

func TestProtectantInWindowPassesWithoutRecommendation(t *testing.T) {
	runtime := NewRuntime(Policy{})
	condition := seedConditionForProtectantTest(t, runtime)

	item, err := runtime.Recommendations.Protectant(ProtectantInput{
		ConditionID:   condition.ID.String(),
		Name:          "glycerol",
		Concentration: 12.0, // 在 [9.0, 16.8] 窗口内
	})
	if err != nil {
		t.Fatalf("提交保护剂失败: %v", err)
	}

	if item.Status != "compatible" {
		t.Fatalf("窗口内保护剂应直接通过 (status=compatible)，实际 %q", item.Status)
	}
	if item.Alternative != "" {
		t.Fatalf("窗口内保护剂不应生成替代方案，实际 %q", item.Alternative)
	}
	if got := len(runtime.Recommendations.List()); got != 0 {
		t.Fatalf("窗口内保护剂不应生成复核建议，实际生成了 %d 条", got)
	}
}

func TestProtectantPlanOutOfWindowReportsRescreenLabel(t *testing.T) {
	runtime := NewRuntime(Policy{})
	condition := seedConditionForProtectantTest(t, runtime)

	plan, err := runtime.Recommendations.ProtectantPlan(ProtectantInput{
		ConditionID:   condition.ID.String(),
		Name:          "glycerol",
		Concentration: 25.0,
	})
	if err != nil {
		t.Fatalf("生成保护方案失败: %v", err)
	}
	if plan.Item.Status != "review" {
		t.Fatalf("窗口外计划项应进入复核，实际 %q", plan.Item.Status)
	}
	if plan.Item.Alternative == "" {
		t.Fatal("保护方案必须保留替代方案")
	}
	if plan.Label != "需要替代方案" {
		t.Fatalf("窗口外计划标签应为“需要替代方案”，实际 %q", plan.Label)
	}
	if len(plan.Gradient) < 3 {
		t.Fatalf("计划应提供至少三点梯度，实际 %d 个点", len(plan.Gradient))
	}
}
