package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type DailyHeartRateInput struct {
	Date string `json:"date,omitempty" jsonschema:"date for daily heart rate statistic results"`
}

type DailyHeartRateOutput struct {
	DailyHeartRate string
}

func dailyHeartRateHandler(ctx context.Context, req *mcp.CallToolRequest, input DailyHeartRateInput) (
	*mcp.CallToolResult,
	*DailyHeartRateOutput,
	error,
) {
	dailyHeartRate, err := garminClient.Wellness.DailyHeartRate(input.Date)
	if err != nil {
		return nil, nil, err
	}

	return nil, &DailyHeartRateOutput{DailyHeartRate: string(*dailyHeartRate)}, nil
}
