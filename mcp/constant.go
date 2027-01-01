package mcp

import "time"

const (
	refreshTokenHours = time.Duration(10 * time.Hour) // TODO: move to parameters

	// --------
	// MCP Tool
	// --------

	// Count all activities
	tool_all_activities_count = "all_activities_count"

	// Get activities
	tool_activities = "get_activities"

	// Get activities and filter by date
	tool_activities_date_filter = "activities_date_filter"

	// Get activity by ID
	tool_activity_filter_by_id = "activity_filter_by_id"

	// Get activity workouts
	tool_activity_workout = "activity_workouts"

	// Get daily sleep statistics
	tool_daily_sleep = "get_daily_sleep"

	// Get daily HRV statistics
	tool_daily_hrv = "get_daily_hrv"

	// Get daily user summery statistics
	tool_daily_user_summary = "get_daily_user_summary"

	// Get hydration
	tool_hydration = "get_hydration"

	// Get daily user heart rate
	tool_daily_heart_rate = "get_daily_user_heart_rate"

	// User fitness age
	tool_fitness_age = "get_fitness_age"
)
