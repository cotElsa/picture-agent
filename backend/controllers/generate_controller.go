package controllers

import (
	"ecommerce-agent-backend/model"
	"ecommerce-agent-backend/services"
	"net/http"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GenerateController struct {
	DB *gorm.DB
}

func (ctrl *GenerateController) HandleGenerate(c *gin.Context) {
	var req models.UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agentService := services.AgentService{}

	// Step 1: 分析意图
	intent := agentService.AnalyzeIntent(req.Description)

	// Step 2: 从数据库获取 AI 选定的模板
	var layout models.LayoutTemplate
	result := ctrl.DB.First(&layout, "layout_id = ?", intent.LayoutID)
	if result.Error != nil {
		// 兜底：如果找不到 AI 选的，就用默认的
		ctrl.DB.First(&layout) 
	}

	// Step 3: 拼接 Prompt
	finalPrompt := agentService.ConstructPrompt(layout, intent)

	// Step 4: 生成图片
	imageUrl := agentService.CallImageGenAPI(finalPrompt, req.BaseImage)

	c.JSON(http.StatusOK, gin.H{
		"status":          "success",
		"analyzed_intent": intent,
		"used_layout":     layout.LayoutID,
		"final_prompt":    finalPrompt,
		"image_url":       imageUrl,
	})
}