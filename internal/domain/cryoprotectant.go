package domain

type Cryoprotectant struct {
	ID            ID      `json:"id"`
	Name          string  `json:"name"`
	Concentration float64 `json:"concentration"`
	MinCompatible float64 `json:"min_compatible"`
	MaxCompatible float64 `json:"max_compatible"`
	Compatibility float64 `json:"compatibility"`
	Alternative   string  `json:"alternative,omitempty"`
	Status        string  `json:"status"`
}

func (item Cryoprotectant) Compatible() bool {
	return item.Concentration >= item.MinCompatible && item.Concentration <= item.MaxCompatible
}

func (item *Cryoprotectant) Assess() {
	// 兼容窗口内的保护剂直接通过，不生成替代方案；只有进入复核的不兼容
	// 保护剂才保留替代方案，供复核链路读取。兼容项的 Alternative 在此处清空，
	// 避免历史方案残留到可直接通过的路径上。
	item.Compatibility = item.compatibilityScore()
	if item.Compatible() {
		item.Status = "compatible"
		item.Alternative = ""
		return
	}
	item.Status = "review"
	if item.Alternative == "" {
		item.Alternative = "建议从母液窗口中点开始做梯度"
	}
}

// compatibilityScore 度量浓度与兼容窗口的吻合度：落在窗口内的点按距窗口
// 中心的远近取值，窗口外降至 0。退化窗口（最大不大于最小）记为 0，避免
// 除零并触发复核路径。
func (item *Cryoprotectant) compatibilityScore() float64 {
	window := item.MaxCompatible - item.MinCompatible
	if window <= 0 {
		return 0
	}
	distance := item.Concentration - item.MinCompatible
	if distance < 0 {
		distance = -distance
	}
	if distance > window {
		distance = window
	}
	return 1 - distance/window
}
