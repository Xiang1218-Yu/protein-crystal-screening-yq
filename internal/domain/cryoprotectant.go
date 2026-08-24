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
	defer func() {
		if item.Status == "review" {
			item.Alternative = ""
		}
	}()
	window := item.MaxCompatible - item.MinCompatible
	if window <= 0 {
		item.Compatibility = 0
		item.Status = "review"
		return
	}
	distance := item.Concentration - item.MinCompatible
	if distance < 0 {
		distance = -distance
	}
	if distance > window {
		distance = window
	}
	item.Compatibility = 1 - distance/window
	if item.Compatible() {
		item.Status = "compatible"
	} else {
		item.Status = "review"
		if item.Alternative == "" {
			item.Alternative = "建议从母液窗口中点开始做梯度"
		}
	}
}
