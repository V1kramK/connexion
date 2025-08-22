package main

import (
	"github.com/title/mcp-server/config"
	"github.com/title/mcp-server/models"
	tools_welcome "github.com/title/mcp-server/tools/welcome"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_welcome.CreateFakeapi_module_with_exception_somethingTool(cfg),
	}
}
