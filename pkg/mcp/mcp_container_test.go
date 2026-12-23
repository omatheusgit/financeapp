package mcp

import (
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

func initializeMCPContainerTest(t *testing.T) {
	t.Helper()
	previousContainer := Container
	t.Cleanup(func() {
		Container = previousContainer
	})

	err := InitializeMCPHandlers(&settings.Config{})

	if err != nil {
		t.Fatal(err)
	}
}

func TestMCPContainerGetMCPTools(t *testing.T) {
	initializeMCPContainerTest(t)
	var allTools int64
	toolsOfBit := make(map[int64][]string)

	for _, tool := range Container.GetMCPTools() {
		bit := int64(1) << (tool.ToolType - 1)
		toolsOfBit[bit] = append(toolsOfBit[bit], tool.Name)
		allTools |= bit
	}

	// Only the two steps of adding a transaction share a permission bit.
	for bit, names := range toolsOfBit {
		if bit == int64(1)<<(core.MCP_TOOL_TYPE_ADD_TRANSACTION-1) {
			assert.Equal(t, []string{"add_transaction", "confirm_transaction"}, names)
		} else {
			assert.Len(t, names, 1)
		}
	}

	// The delete bit stays reserved (existing tokens may carry it) but no tool uses it.
	assert.Equal(t, core.MCPAllTools&^(int64(1)<<(core.MCP_TOOL_TYPE_DELETE_TRANSACTION-1)), allTools)
}

func TestMCPContainerHandleTool_DisabledTool(t *testing.T) {
	initializeMCPContainerTest(t)

	context := &core.WebContext{
		Context: &gin.Context{},
	}

	for _, tool := range Container.GetMCPTools() {
		request := &MCPCallToolRequest{
			Name: tool.Name,
		}

		context.SetTokenRecord(&models.TokenRecord{
			Context: `{"enabledTools":"0"}`,
		})
		actualValue, err := Container.HandleTool(context, request, nil, nil, nil)
		assert.Nil(t, actualValue)
		assert.Equal(t, errs.ErrMCPToolNotEnabled, err)

		bit := int64(1) << (tool.ToolType - 1)
		context.SetTokenRecord(&models.TokenRecord{
			Context: `{"enabledTools":"` + strconv.FormatInt(core.MCPAllTools & ^bit, 10) + `"}`,
		})
		actualValue, err = Container.HandleTool(context, request, nil, nil, nil)
		assert.Nil(t, actualValue)
		assert.Equal(t, errs.ErrMCPToolNotEnabled, err)
	}
}

func TestMCPContainerHandleTool_InvalidContext(t *testing.T) {
	initializeMCPContainerTest(t)

	context := &core.WebContext{
		Context: &gin.Context{},
	}

	for _, tool := range Container.GetMCPTools() {
		request := &MCPCallToolRequest{
			Name: tool.Name,
		}

		context.SetTokenRecord(&models.TokenRecord{
			Context: "invalid",
		})
		actualValue, err := Container.HandleTool(context, request, nil, nil, nil)
		assert.Nil(t, actualValue)
		assert.Equal(t, errs.ErrInvalidToken, err)

		context.SetTokenRecord(&models.TokenRecord{
			Context: `{"enabledTools":"-1"}`,
		})
		actualValue, err = Container.HandleTool(context, request, nil, nil, nil)
		assert.Nil(t, actualValue)
		assert.Equal(t, errs.ErrMCPToolNotEnabled, err)
	}
}
