package mcp

import (
	"context"
	"fmt"
	"time"

	garmin "github.com/lukasbudisky/garmin-api"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

type AllActivityCountInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"pagination maximum number of activities to return, default: 10"`
}

type AllActivityCountOutput struct {
	Total int
}

type ActivityInput struct {
	Start int `json:"start,omitempty" jsonschema:"pagination offset of the first activity to return, default: 0"`
	Limit int `json:"limit,omitempty" jsonschema:"pagination maximum number of activities to return, default: 10"`
}

type ActivityOutput struct {
	Activity []garmin.ActivityOutput
}

type AllActivityDateFilterInput struct {
	Start string `json:"startDate,omitempty" jsonschema:"define start date where filter start, format: YYYY-MM-DD"`
	End   string `json:"endDate,omitempty" jsonschema:"define end date where filter stop, format: YYYY-MM-DD"`
}

type ActivityFilterByIdInput struct {
	Id string
}

type ActivityFilterByIdOutput struct {
	Activity string
}

type ActivityWorkoutInput struct {
	Id string
}

type ActivityWorkoutOutput struct {
	Workout string
}

func activitiesHandler(ctx context.Context, req *gomcp.CallToolRequest, input ActivityInput) (
	*gomcp.CallToolResult, *ActivityOutput, error) {

	activities, err := garminClient.Activity.Search(input.Start, input.Limit)
	if err != nil {
		return nil, nil, err
	}

	return nil, &ActivityOutput{Activity: activities}, nil
}

func allActivitiesCountHandler(ctx context.Context, req *gomcp.CallToolRequest, input AllActivityCountInput) (
	*gomcp.CallToolResult, *AllActivityCountOutput, error) {

	activitiesCount, err := garminClient.Activity.CountAll(input.Limit)
	if err != nil {
		return nil, nil, err
	}

	return nil, &AllActivityCountOutput{Total: activitiesCount}, nil
}

func activitiesDateFilterHandler(ctx context.Context, req *gomcp.CallToolRequest, input AllActivityDateFilterInput) (
	*gomcp.CallToolResult, *ActivityOutput, error) {

	formatLayout := "2006-01-02"

	start, err := time.Parse(formatLayout, input.Start)
	if err != nil {
		return nil, nil, fmt.Errorf("activities date filter handler start time parse error: %v", err)
	}

	end, err := time.Parse(formatLayout, input.End)
	if err != nil {
		return nil, nil, fmt.Errorf("activities date filter handler end time parse error: %v", err)
	}

	activities, err := garminClient.Activity.DateFilter(start, end)
	if err != nil {
		return nil, nil, err
	}

	return nil, &ActivityOutput{Activity: activities}, nil
}

func activityFilterByIdHandler(ctx context.Context, req *gomcp.CallToolRequest, input ActivityFilterByIdInput) (
	*gomcp.CallToolResult,
	*ActivityFilterByIdOutput,
	error,
) {
	activity, err := garminClient.Activity.IdFilter(input.Id)
	if err != nil {
		return nil, nil, err
	}

	return nil, &ActivityFilterByIdOutput{Activity: string(*activity)}, nil
}

func activityWorkoutHandler(ctx context.Context, req *gomcp.CallToolRequest, input ActivityWorkoutInput) (
	*gomcp.CallToolResult,
	*ActivityWorkoutOutput,
	error,
) {
	activity, err := garminClient.Activity.Workout(input.Id)
	if err != nil {
		return nil, nil, err
	}

	return nil, &ActivityWorkoutOutput{Workout: string(*activity)}, nil
}
