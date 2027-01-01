package mcp

import (
	"log"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func toolDefinition(server *gomcp.Server) {
	allActivitiesCountTool := gomcp.Tool{
		Name: tool_all_activities_count,
		Description: `get total count of all activities
		
		IMPORTANT:
		- use this tool if you want to verify total count of activities
		  if it match with list of activities which you got
		- default limit is 10
		- max limit is 99 do not exeed it because it will fail
		`,
	}
	gomcp.AddTool(server, &allActivitiesCountTool, allActivitiesCountHandler)
	log.Printf("add tool: %s", tool_all_activities_count)

	activitiesTool := gomcp.Tool{
		Name: tool_activities,
		Description: `get user activities
		
		IMPORTANT:
		- Each response may be truncated if too many activities are requested.
		- Use limit=5 for each request.
		- Start the first request with start=0.
		- After each response, increment start by the number of activities actually returned.
		- Continue requesting pages until an empty page is returned.
		- Never assume that a truncated response contains all requested activities.
		- If you are trying to get download all activities you should always call
		  call CountAllActivities function for verification for count
		`}
	gomcp.AddTool(server, &activitiesTool, activitiesHandler)
	log.Printf("add tool: %s", tool_activities)

	activitiesDateFilter := gomcp.Tool{
		Name: tool_activities_date_filter,
		Description: `filter activities by date range
	
		LIMITATION:
		When this function is called with range dates which are too big it
		can happen that result will be cut because it can be limited by model
		context length.

		ALWAYS:
		You need to always call function for counting activities between specific
		range dates because model context length can be limited and results can be
		cut.

		IMPORTANT:
		For start and end dates use this date format YYYY-MM-DD
		`,
	}
	gomcp.AddTool(server, &activitiesDateFilter, activitiesDateFilterHandler)
	log.Printf("add tool: %s", tool_activities_date_filter)

	activityFilterById := gomcp.Tool{
		Name: tool_activity_filter_by_id,
		Description: `filter activities by ID
	
		USAGE:
		Use this function when you needs to get specific detail of user activity. 
		Input parameter is ID representing by string.
		`,
	}
	gomcp.AddTool(server, &activityFilterById, activityFilterByIdHandler)
	log.Printf("add tool: %s", tool_activity_filter_by_id)

	activityWorkout := gomcp.Tool{
		Name: tool_activity_workout,
		Description: `get activity workouts
	
		USAGE:
		Use this function when you need to get activity workouts
		`,
	}
	gomcp.AddTool(server, &activityWorkout, activityWorkoutHandler)
	log.Printf("add tool: %s", tool_activity_workout)

	dailySleepTool := gomcp.Tool{
		Name: tool_daily_sleep,
		Description: `Retrieves daily sleep data for a calendar date
		
		USAGE:
		User get useful information about their sleep including phases of sleep
		like REM, awake, deep sleep.

		WHEN NOT TO USE:
		This call is not suitable for specific date range

		IMPORTANT:
		For start and end dates use this date format YYYY-MM-DD
		`,
	}
	gomcp.AddTool(server, &dailySleepTool, dailySleepHandler)
	log.Printf("add tool: %s", tool_daily_sleep)

	dailyHrvTool := gomcp.Tool{
		Name: tool_daily_hrv,
		Description: `Get HRV data for a specific date
		
		WHEN NOT TO USE:
		This call is not suitable for specific date range

		IMPORTANT:
		For start and end dates use this date format YYYY-MM-DD
		`,
	}
	gomcp.AddTool(server, &dailyHrvTool, dailyHrvHandler)
	log.Printf("add tool: %s", tool_daily_hrv)

	dailyUserSummaryTool := gomcp.Tool{
		Name: tool_daily_user_summary,
		Description: `Get user summary data for a specific date

		USAGE:
		User summary data includes steps, calories, stress,  Body Battery
		and other wellness metrics for the given date. Call this function 
		when user ask for their steps, calories, stress, Body Battery or daily data.

		WHEN NOT TO USE:
		If user ask for sleep data or HRV data it is better to use other functions more suitable for sleep data

		IMPORTANT:
		For start and end dates use this date format YYYY-MM-DD
		`,
	}
	gomcp.AddTool(server, &dailyUserSummaryTool, dailyUserSummaryHandler)
	log.Printf("add tool: %s", tool_daily_user_summary)

	hydrationTool := gomcp.Tool{
		Name: tool_hydration,
		Description: `Get user hydration data for specific date range

		USAGE:
		Daily hydration data for date range, up to max 31 days

		IMPORTANT:
		For start and end dates use this date format YYYY-MM-DD. Do not put big date range
		as it can cause error that response will be cut in small context window. Better approach
		is pull small days range multiple times. Max days you can get in one request is 31 days
		otherwise you will get empty response
		`,
	}
	gomcp.AddTool(server, &hydrationTool, hydrationHandler)
	log.Printf("add tool: %s", tool_hydration)

	dailyHeartRateTool := gomcp.Tool{
		Name: tool_daily_heart_rate,
		Description: `Get user daily heart rate data for a specific date

		USAGE:
		Use this tool when you need to get heart rate in more detailed window interval
		otherwise use other tools

		WHEN NOT TO USE:
		This call is not suitable for specific date range

		IMPORTANT:
		For start and end dates use this date format YYYY-MM-DD
		`,
	}
	gomcp.AddTool(server, &dailyHeartRateTool, dailyHeartRateHandler)
	log.Printf("add tool: %s", tool_daily_heart_rate)

	fitnessAgeTool := gomcp.Tool{
		Name: tool_fitness_age,
		Description: `Get user fitness age

		USAGE:
		Latest fitness age information as of the target calendar date.

		IMPORTANT:
		For start and end dates use this date format YYYY-MM-DD
		`,
	}
	gomcp.AddTool(server, &fitnessAgeTool, fitnessAgeHandler)
	log.Printf("add tool: %s", tool_fitness_age)
}
