package mcp

import (
	"context"
	"fmt"
	"time"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

type HydrationInput struct {
	Start string `json:"startDate,omitempty" jsonschema:"define start date where filter start, format: YYYY-MM-DD"`
	End   string `json:"endDate,omitempty" jsonschema:"define end date where filter stop, format: YYYY-MM-DD"`
}

type HydrationOutput struct {
	Hydration string
}

func hydrationHandler(ctx context.Context, req *gomcp.CallToolRequest, input HydrationInput) (
	*gomcp.CallToolResult, *HydrationOutput, error) {

	formatLayout := "2006-01-02"

	start, err := time.Parse(formatLayout, input.Start)
	if err != nil {
		return nil, nil, fmt.Errorf("hydration date filter handler start time parse error: %v", err)
	}

	end, err := time.Parse(formatLayout, input.End)
	if err != nil {
		return nil, nil, fmt.Errorf("hydration date filter handler end time parse error: %v", err)
	}

	hydration, err := garminClient.UserSummary.Hydration(start, end)
	if err != nil {
		return nil, nil, err
	}

	return nil, &HydrationOutput{Hydration: string(*hydration)}, nil
}
