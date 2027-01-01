package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FitnessAgeInput struct {
	Date string `json:"date,omitempty" jsonschema:"date for fitness age results"`
}

type FitnessAgeOutput struct {
	FitnessAge string
}

func fitnessAgeHandler(ctx context.Context, req *mcp.CallToolRequest, input FitnessAgeInput) (
	*mcp.CallToolResult,
	*FitnessAgeOutput,
	error,
) {
	fitnessAge, err := garminClient.FitnessAge.Get(input.Date)
	if err != nil {
		return nil, nil, err
	}

	return nil, &FitnessAgeOutput{FitnessAge: string(*fitnessAge)}, nil
}
