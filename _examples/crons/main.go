package main

import (
	"context"
	"fmt"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
)

func runTask(monitorSlug string, duration time.Duration, shouldFail bool) {
	checkinID := bugtrack.EventID("")
	if id := bugtrack.CaptureCheckIn(
		context.Background(),
		&bugtrack.CheckIn{
			MonitorSlug: monitorSlug,
			Status:      bugtrack.CheckInStatusInProgress,
		},
		&bugtrack.MonitorConfig{
			Schedule:      bugtrack.CrontabSchedule("* * * * *"),
			MaxRuntime:    2,
			CheckInMargin: 1,
		},
	); id != "" {
		checkinID = id
	} else {
		fmt.Printf("Task[monitor_slug=%s] was not accepted by BugTrack\n", monitorSlug)
	}
	task := fmt.Sprintf("Task[monitor_slug=%s,id=%s]", monitorSlug, checkinID)
	fmt.Printf("Task started: %s\n", task)

	time.Sleep(duration)

	var status bugtrack.CheckInStatus
	if shouldFail {
		status = bugtrack.CheckInStatusError
	} else {
		status = bugtrack.CheckInStatusOK
	}

	bugtrack.CaptureCheckIn(
		context.Background(),
		&bugtrack.CheckIn{
			ID:          checkinID,
			MonitorSlug: monitorSlug,
			Status:      status,
		},
		nil,
	)
	fmt.Printf("Task finished: %s; Status: %s\n", task, status)
}

// runMonitoredTask does the same as runTask using bugtrack.WithMonitor, which
// sends the in_progress and final check-ins around the job and creates or
// updates the monitor from the given config.
func runMonitoredTask(monitorSlug string, duration time.Duration) {
	err := bugtrack.WithMonitor(context.Background(), monitorSlug, &bugtrack.MonitorConfig{
		Schedule:      bugtrack.CrontabSchedule("* * * * *"),
		MaxRuntime:    2,
		CheckInMargin: 1,
	}, func(context.Context) error {
		time.Sleep(duration)
		return nil
	})
	fmt.Printf("Task finished: monitor_slug=%s; err=%v\n", monitorSlug, err)
}

func main() {
	_ = bugtrack.Init(bugtrack.ClientOptions{
		Dsn:   "",
		Debug: true,
	})

	// Start a task that runs every minute and always succeeds
	go func() {
		for {
			go runTask("bugtrack-go-periodic-task-success", time.Second, false)
			time.Sleep(time.Minute)
		}
	}()

	time.Sleep(3 * time.Second)

	// Start a task that runs every minute and fails every second time
	go func() {
		shouldFail := true
		for {
			go runTask("bugtrack-go-periodic-task-sometimes-fail", 2*time.Second, shouldFail)
			time.Sleep(time.Minute)
			shouldFail = !shouldFail
		}
	}()

	time.Sleep(3 * time.Second)

	// Start a task that runs every minute, wrapped with bugtrack.WithMonitor
	go func() {
		for {
			go runMonitoredTask("bugtrack-go-periodic-task-with-monitor", time.Second)
			time.Sleep(time.Minute)
		}
	}()

	select {}
}
