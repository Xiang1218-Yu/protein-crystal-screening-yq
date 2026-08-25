package science

import (
	"strings"
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

// CompatibleWindow returns base..base+spread where base>0 and spread>=3,
// so a window of 20..30 here is representative of a realistic condition.
func windowPolicy(minimum, maximum float64) CryoprotectionPolicy {
	return CryoprotectionPolicy{MinimumConcentration: minimum, MaximumConcentration: maximum}
}

func TestAssessCryoprotectantInWindowPassesDirectly(t *testing.T) {
	// 21%% 落在 20%%..30%% 窗口内且靠近下沿：distance=1, window=10 → 兼容度 0.9，
	// 足以判为“窗口中心”。
	item := AssessCryoprotectant("glycerol", 21.0, windowPolicy(20.0, 30.0))

	if item.Status != "compatible" {
		t.Fatalf("窗口内保护剂应直接通过 (status=compatible)，实际 status=%q", item.Status)
	}
	if item.Alternative != "" {
		t.Fatalf("窗口内保护剂不应生成替代方案，实际 alternative=%q", item.Alternative)
	}
	if item.Compatibility <= 0.8 {
		t.Fatalf("21%% 靠近 20%%..30%% 窗口下沿，兼容度应高于 0.8，实际 %.3f", item.Compatibility)
	}
	if ProtectantNeedsReview(item) {
		t.Fatal("窗口内保护剂不应进入复核")
	}
}

func TestAssessCryoprotectantOutOfWindowKeepsAlternativeAndNeedsReview(t *testing.T) {
	item := AssessCryoprotectant("glycerol", 45.0, windowPolicy(20.0, 30.0))

	if item.Status != "review" {
		t.Fatalf("窗口外保护剂应进入复核 (status=review)，实际 status=%q", item.Status)
	}
	if item.Alternative == "" {
		t.Fatal("窗口外保护剂必须保留替代方案，否则实验员只能重新猜测梯度")
	}
	if !strings.Contains(item.Alternative, "梯度") {
		t.Fatalf("替代方案应描述梯度建议，实际 %q", item.Alternative)
	}
	if !ProtectantNeedsReview(item) {
		t.Fatal("窗口外保护剂应触发复核建议生成 (ProtectantNeedsReview=true)")
	}
}

func TestAssessKeepsDefaultAlternativeWhenNoneProvided(t *testing.T) {
	item := domain.Cryoprotectant{
		Concentration: 45.0,
		MinCompatible: 20.0,
		MaxCompatible: 30.0,
	}
	item.Assess()

	if item.Status != "review" {
		t.Fatalf("expected review status, got %q", item.Status)
	}
	if item.Alternative == "" {
		t.Fatal("Assess 应在不兼容且未提供替代方案时写入默认方案")
	}
}

func TestAssessDegenerateWindowScoresZero(t *testing.T) {
	item := domain.Cryoprotectant{
		Concentration: 5.0,
		MinCompatible: 30.0,
		MaxCompatible: 30.0, // 退化窗口：最大不大于最小
	}
	item.Assess()

	if item.Compatibility != 0 {
		t.Fatalf("退化窗口兼容度应为 0，实际 %.3f", item.Compatibility)
	}
	if item.Status != "review" {
		t.Fatalf("退化窗口应进入复核，实际 %q", item.Status)
	}
}
