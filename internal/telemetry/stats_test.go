package telemetry

import (
	"math"
	"testing"

	"github.com/usewhale/whale/internal/llm"
)

func TestMiniMaxM4Usage(t *testing.T) {
	usage := llm.Usage{PromptTokens: 400_000, PromptCacheHitTokens: 300_000, CompletionTokens: 200_000}
	if got := EstimateTurnUSD("MiniMax-M4", usage); math.Abs(got-0.715) > 1e-9 {
		t.Fatalf("M4 mixed input, output and cache cost = %v, want 0.715", got)
	}
}

func TestEstimateTurnUSD_FlashVsPro(t *testing.T) {
	u := llm.Usage{
		PromptTokens:         1_000_000,
		PromptCacheHitTokens: 100_000,
		CompletionTokens:     100_000,
	}
	flash := EstimateTurnUSD("deepseek-v4-flash", u)
	pro := EstimateTurnUSD("deepseek-v4-pro", u)
	if math.Abs(flash-0.15428) > 0.0000001 {
		t.Fatalf("unexpected flash cost: %f", flash)
	}
	if math.Abs(pro-0.4788625) > 0.0000001 {
		t.Fatalf("unexpected pro cost: %f", pro)
	}
}

func TestEstimateCacheSavingsUSD(t *testing.T) {
	got := EstimateCacheSavingsUSD("deepseek-v4-flash", 1_000_000)
	want := 0.1372
	if math.Abs(got-want) > 0.0000001 {
		t.Fatalf("unexpected cache savings: %.9f, want %.9f", got, want)
	}
}

func TestBuildTurnStats_ReasoningReplayAndCacheRatio(t *testing.T) {
	u := llm.Usage{
		PromptCacheHitTokens:  300,
		PromptCacheMissTokens: 100,
		ReasoningReplayTokens: 42,
	}
	st := BuildTurnStats(3, "deepseek-v4-flash", u)
	if st.Turn != 3 {
		t.Fatalf("unexpected turn: %d", st.Turn)
	}
	if st.ReasoningReplayTok != 42 {
		t.Fatalf("unexpected replay tokens: %d", st.ReasoningReplayTok)
	}
	if st.CacheHitRatio != 0.75 {
		t.Fatalf("unexpected cache hit ratio: %f", st.CacheHitRatio)
	}
}

func TestEstimateTurnUSD_MiniMaxPricing(t *testing.T) {
	usage := llm.Usage{PromptTokens: 1_000_000, PromptCacheHitTokens: 100_000, PromptCacheWriteTokens: 200_000, CompletionTokens: 100_000}
	m3 := EstimateTurnUSD("MiniMax-M3", usage)
	wantM3 := 900_000.0/1_000_000*0.6 + 100_000.0/1_000_000*0.12 + 100_000.0/1_000_000*2.4
	if math.Abs(m3-wantM3) > 1e-9 {
		t.Fatalf("MiniMax-M3 cost = %.9f, want %.9f", m3, wantM3)
	}
	flash := EstimateTurnUSD("MiniMax-M3.1-Flash", usage)
	wantFlash := 900_000.0/1_000_000*0.15 + 100_000.0/1_000_000*0.015 + 100_000.0/1_000_000*0.6
	if math.Abs(flash-wantFlash) > 1e-9 {
		t.Fatalf("MiniMax-M3.1-Flash cost = %.9f, want %.9f", flash, wantFlash)
	}
}
