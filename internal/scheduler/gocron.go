package scheduler

import (
	"context"
	"fmt"
	"setaapi/internal/data"
	"setaapi/internal/repository"

	"github.com/go-co-op/gocron/v2"
)

func InitScheduler() (gocron.Scheduler, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}

	_, err = s.NewJob(gocron.CronJob("*/30 * * * * *", true), gocron.NewTask(updateStopsTask), gocron.WithSingletonMode(gocron.LimitModeReschedule))
	_, err = s.NewJob(gocron.CronJob("*/30 * * * * *", true), gocron.NewTask(updateRoutesTask), gocron.WithSingletonMode(gocron.LimitModeReschedule))
	_, err = s.NewJob(gocron.CronJob("*/30 * * * * *", true), gocron.NewTask(syncAssignmentsTask), gocron.WithSingletonMode(gocron.LimitModeReschedule))
	_, err = s.NewJob(gocron.CronJob("0 * * * *", false), gocron.NewTask(syncVehicleStatusTask), gocron.WithSingletonMode(gocron.LimitModeReschedule))
	_, err = s.NewJob(gocron.CronJob("0 0 * * *", false), gocron.NewTask(updateRoutesStatusTask), gocron.WithSingletonMode(gocron.LimitModeReschedule))
	_, err = s.NewJob(gocron.CronJob("0 0 * * *", false), gocron.NewTask(emptyAssignmentsTask), gocron.WithSingletonMode(gocron.LimitModeReschedule))

	if err != nil {
		return nil, err
	}
	_, err = s.NewJob(gocron.CronJob("CRON_TZ=Europe/Rome * * * * * *", true),
		gocron.NewTask(updateRouteStopsTask), gocron.WithSingletonMode(gocron.LimitModeReschedule))
	if err != nil {
		s.Shutdown()
		return nil, err
	}

	s.Start()
	return s, nil
}

func updateStopsTask() {
	fmt.Println("Task UpdateStops")
	data.UpdateStops()
}

func updateRoutesTask() {
	fmt.Println("Task UpdateRoutes")
	data.UpdateRoutes()
}

func updateRoutesStatusTask() {
	fmt.Println("Task UpdateRoutesStatus")
	repository.UpdateRoutesStatus()
}

func updateRouteStopsTask(ctx context.Context) {
	fmt.Println("Task UpdateRouteStops")
	if err := repository.UpdateRouteStops(ctx); err != nil {
		fmt.Println("UpdateRouteStops error:", err)
		return
	}
	fmt.Println("UpdateRouteStops OK")
}

func syncVehicleStatusTask() {
	fmt.Println("Task SyncVehicleStatus")
	data.SyncVehicleStatus()
}

func syncAssignmentsTask() {
	fmt.Println("Task SyncAssignments")
	data.SyncAssignments()
}

func emptyAssignmentsTask() {
	fmt.Println("Task emptyAssignments")
	repository.DeleteAllAssignments()
}
