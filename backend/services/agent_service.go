package services

import (
	"ecommerce-agent-backend/models"
	"fmt"
	"strings"
)

type AgentService struct {
	// 这里可以注入 DB 实例
}

// 模拟的 LLM 分析结果结构体
type AnalyzedIntent struct {
	BrandName        string `json:"brand_name"`
	ProductName      string `json:"product_name"`
	PromoText        string `json:"promo_text"`
	LayoutID         string `json:"selected_layout_id"`
	BackgroundTheme  string `json:"background_theme"`
}

// 1. 分析 Agent：模拟调用 LLM 理解用户意图
func (s *AgentService) AnalyzeIntent(userText string) AnalyzedIntent {
	// TODO: 真实场景这里调用 Gemini/OpenAI API
	// System Prompt: "You are an e-commerce expert..."
	
	fmt.Printf("--- [Analyst Agent] Analyzing: %s ---\n", userText)

	// 这里做个简单的 Mock (模拟 AI 的智能推断)
	intent := AnalyzedIntent{
		BrandName:       "MAYCREATE", // 假设 AI 提取出来了
		ProductName:     "变色润唇膏",
		PromoText:       "限时买一送一",
		LayoutID:        "asymmetric_product_gift_split", // AI 决定用这个模板
		BackgroundTheme: "Soft pink gradient, moisturizing feel",
	}

	// 简单的关键词匹配模拟
	if strings.Contains(userText, "健美创研") {
		intent.BrandName = "健美创研"
	}
	
	return intent
}

// 2. 生成 Agent：动态拼接 Prompt
func (s *AgentService) ConstructPrompt(layout models.LayoutTemplate, intent AnalyzedIntent) string {
	var promptBuilder strings.Builder

	promptBuilder.WriteString("A professional e-commerce product image. ")
	promptBuilder.WriteString(fmt.Sprintf("Style: %s. ", intent.BackgroundTheme))
	
	// 从 JSONB 中提取 elements 列表
	elements, ok := layout.StructureData["elements"].([]interface{})
	if !ok {
		return "Error parsing elements"
	}

	// 遍历结构，填空
	for _, rawEl := range elements {
		el := rawEl.(map[string]interface{})
		label := el["label"].(string)

		switch label {
		case "title_main":
			promptBuilder.WriteString(fmt.Sprintf("At the top center, bold text reads '%s | %s'. ", intent.BrandName, intent.ProductName))
		case "product_main":
			promptBuilder.WriteString("On the left, the main product is displayed (based on reference image). ")
		case "promo_tag":
			promptBuilder.WriteString(fmt.Sprintf("A tag displays '%s'. ", intent.PromoText))
		case "product_accessory":
			promptBuilder.WriteString("On the right, gift items are arranged. ")
		}
	}

	return promptBuilder.String()
}

// 3. 调用绘图 API
func (s *AgentService) CallImageGenAPI(prompt string, baseImageBase64 string) string {
	// TODO: 这里发起 HTTP POST 请求调用 Google Vertex AI 或 Stable Diffusion API
	fmt.Printf("--- [Generator Agent] Calling API with prompt: %s ---\n", prompt)
	
	// 返回一个 Mock 图片地址
	return "https://via.placeholder.com/800x1066.png?text=Generated+Product+Image"
}