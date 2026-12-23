package adapters

import (
	"context"
	"net/http"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// xllmPricing is the shape of XLLM.APP's public price list.
const xllmPricing = `{"success":true,"group_ratio":{"Abliterated":1,"Auto":1,"Standard":1},"data":[
 {"model_name":"flash-cyber","context_length":1000000,"max_output_tokens":128000,"input_modalities":["text","image"],"output_modalities":["text"],"enable_groups":["Abliterated","Auto"],"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 0.2 + c * 0.5 + cr * 0.04)","display_name":null,"tags":null},
 {"model_name":"flash","context_length":1000000,"max_output_tokens":128000,"input_modalities":["text"],"output_modalities":["text"],"enable_groups":["Standard","Auto"],"billing_mode":"tiered_expr","billing_expr":"tier(\"standard\", p * 0.048 + cr * 0.0036 + c * 0.144)","display_name":"Flash","tags":"Reasoning,Tools"},
 {"model_name":"not-open-to-this-key","enable_groups":["Standard"]}]}`

func listXLLM(t *testing.T, pricingStatus int) map[string]providers.Model {
	t.Helper()
	upstream := newChatProvider(t, func(w http.ResponseWriter, r *http.Request, _ chatCall) {
		if r.URL.Path == "/api/pricing" {
			if r.Header.Get("Authorization") != "" {
				t.Error("the key was sent to the public price list")
			}
			chatJSON(w, pricingStatus, xllmPricing)
			return
		}
		chatJSON(w, 200, `{"data":[{"id":"flash-cyber","object":"model"},{"id":"flash","object":"model"}]}`)
	})
	def := chatDefinition(t, "xllm")
	def.Models.NewAPIPricing = upstream.url() + "/api/pricing"
	models, err := newOpenAICompatible(def, chatDeps{baseURL: upstream.url() + "/v1", secret: "k"}.deps()).ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]providers.Model{}
	for _, model := range models {
		byID[model.ID] = model
	}
	if len(byID) != 2 {
		t.Fatalf("models = %v, want only the two the key can call", byID)
	}
	return byID
}

func TestXLLMListingTakesItsDetailsFromThePriceList(t *testing.T) {
	models := listXLLM(t, 200)
	def := chatDefinition(t, "xllm")

	cyber := models["flash-cyber"]
	if !cyber.PriceKnown || cyber.FreeHint || *cyber.PriceIn != 0.2 || *cyber.PriceOut != 0.5 || *cyber.PriceCachedIn != 0.04 {
		t.Fatalf("price = %+v", cyber)
	}
	if *cyber.ContextWindow != 1000000 || *cyber.MaxOutput != 128000 || !*cyber.Vision || cyber.Kind != providers.KindChat {
		t.Fatalf("limits = %+v", cyber)
	}
	// Its name says nothing about refusals; its group does.
	if cyber.Censorship != "uncensored" {
		t.Fatalf("censorship = %q", cyber.Censorship)
	}
	if score := providers.EvaluateModelPrivacy(def, "paid", false, "", nil, nil, cyber.Privacy); score.EffectiveScore() != 8 {
		t.Fatalf("abliterated privacy = %+v, want 8", score)
	}

	flash := models["flash"]
	if flash.Name != "Flash" || !*flash.Tools || !*flash.Reasoning || flash.Censorship != "" {
		t.Fatalf("flash = %+v", flash)
	}
	// Zero retention is not promised outside the Abliterated group.
	if score := providers.EvaluateModelPrivacy(def, "paid", false, "", nil, nil, flash.Privacy); score.EffectiveScore() != 3 {
		t.Fatalf("standard privacy = %+v, want 3", score)
	}
}

func TestXLLMModelsStayListedWithoutThePriceList(t *testing.T) {
	model := listXLLM(t, 500)["flash-cyber"]
	if model.PriceKnown || model.Privacy != nil {
		t.Fatalf("model = %+v, want unknown price and privacy", model)
	}
}
