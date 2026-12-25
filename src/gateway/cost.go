package gateway

import "math"

// 模型定价与费用计算（v0.17）。
//
// 价格单位：微美元 / 百万 tokens（1 美元 = 1_000_000 微美元）。
// 面板按「美元 / 百万 tokens」录入（最多 4 位小数），后端用整数存储与计算，
// 费用落库字段为 cost_micros（微美元，int64），避免浮点误差。

const priceTokenUnit = 1_000_000

// CalcCostMicros 按定价计算一次调用的费用（微美元）。
// prompt 为输入 tokens 总数（含缓存命中），cached 为其中缓存命中数。
// 缓存单价未配置（0）时按输入单价计，避免缓存命中部分被当成免费。
func CalcCostMicros(p *Pricing, prompt, compl, cached int64) int64 {
	if p == nil || (p.InputPrice == 0 && p.OutputPrice == 0 && p.CachedInputPrice == 0) {
		return 0
	}
	if prompt < 0 {
		prompt = 0
	}
	if compl < 0 {
		compl = 0
	}
	if cached < 0 {
		cached = 0
	}
	if cached > prompt {
		cached = prompt
	}
	cachedPrice := p.CachedInputPrice
	if cachedPrice == 0 {
		cachedPrice = p.InputPrice
	}
	nonCached := prompt - cached
	total := float64(nonCached)*float64(p.InputPrice)/priceTokenUnit +
		float64(cached)*float64(cachedPrice)/priceTokenUnit +
		float64(compl)*float64(p.OutputPrice)/priceTokenUnit
	if total <= 0 {
		return 0
	}
	return int64(math.Round(total))
}

// normalizePricing 清洗定价输入：负数归零；全 0 视为未定价（返回 nil，保持配置精简）。
func normalizePricing(p *Pricing) *Pricing {
	if p == nil {
		return nil
	}
	out := Pricing{
		InputPrice:       p.InputPrice,
		OutputPrice:      p.OutputPrice,
		CachedInputPrice: p.CachedInputPrice,
	}
	if out.InputPrice < 0 {
		out.InputPrice = 0
	}
	if out.OutputPrice < 0 {
		out.OutputPrice = 0
	}
	if out.CachedInputPrice < 0 {
		out.CachedInputPrice = 0
	}
	if out.InputPrice == 0 && out.OutputPrice == 0 && out.CachedInputPrice == 0 {
		return nil
	}
	return &out
}

// lookupPricing 按「供应商 + 上游模型名」查成员定价（未配置返回 nil）。
func (s *Server) lookupPricing(providerID, upModel string) *Pricing {
	var p *Pricing
	s.store.View(func(c *Config) {
		for i := range c.ProviderModels {
			m := &c.ProviderModels[i]
			if m.ProviderID == providerID && m.Model == upModel {
				p = m.Pricing
				return
			}
		}
	})
	return p
}

// costForAttempt 计算一次上游尝试的费用（微美元）。
func (s *Server) costForAttempt(providerID, upModel string, prompt, compl, cached int64) int64 {
	if prompt <= 0 && compl <= 0 {
		return 0
	}
	return CalcCostMicros(s.lookupPricing(providerID, upModel), prompt, compl, cached)
}
