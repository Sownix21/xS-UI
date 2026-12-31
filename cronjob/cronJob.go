package cronjob

import (
	"time"

	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/service"

	"github.com/robfig/cron/v3"
)

type CronJob struct {
	cron *cron.Cron
}

func NewCronJob() *CronJob {
	return &CronJob{}
}

func (c *CronJob) Start(loc *time.Location, trafficAge int, statsBucketSeconds int64) error {
	// Recover: robfig/cron does not recover panics by default, and gin only
	// covers the HTTP side. SkipIfStillRunning: the stats job fires every 10s,
	// can block that long on the write lock, and overlapping runs each drain
	// the core's traffic counters.
	c.cron = cron.New(
		cron.WithLocation(loc),
		cron.WithParser(service.CronParser),
		cron.WithChain(
			cron.Recover(cron.DefaultLogger),
			cron.SkipIfStillRunning(cron.DefaultLogger),
		),
	)

	// Registered before Start, not from a goroutine racing it.
	addJob := func(spec string, job cron.Job, name string) {
		if _, err := c.cron.AddJob(spec, job); err != nil {
			logger.Warning("unable to schedule ", name, " <", spec, ">: ", err)
		}
	}

	addJob("@every 5m", cron.FuncJob(service.PanelBackup), "panel backup")
	addJob("@hourly", cron.FuncJob(service.RunClientCleanup), "expired client archive")
	addJob("@daily", cron.FuncJob(service.ScheduledBackup), "encrypted backup")
	// Start stats job
	addJob("@every 10s", NewStatsJob(trafficAge > 0, statsBucketSeconds), "stats job")
	addJob("@every 30s", cron.FuncJob(service.SamplePulse), "Pulse")
	addJob("@every 1m", cron.FuncJob(service.Operate), "operations")
	addJob("@every 1m", cron.FuncJob(service.ReconcilePayments), "payments")
	// Start expiry job
	addJob("@every 1m", NewDepleteJob(), "deplete job")
	// Periodic global traffic reset. Polled rather than scheduled on the spec
	// itself: the spec was read once at start, so a saved change did nothing
	// until the panel was restarted.
	addJob("@every 1m", NewResetTrafficJob(), "traffic reset job")
	// Start deleting old stats
	if trafficAge > 0 {
		addJob("@daily", NewDelStatsJob(trafficAge), "old stats cleanup")
	}
	// Prune the changes log. Always scheduled: the job reads changesAge on
	// each run, so a saved age applies without a restart.
	addJob("@daily", NewDelChangesJob(), "old changes cleanup")
	// Start core if it is not running
	addJob("@every 5s", NewCheckCoreJob(), "core watchdog")
	// database WAL checkpoint
	addJob("@every 10m", NewWALCheckpointJob(), "WAL checkpoint")

	c.cron.Start()
	return nil
}

func (c *CronJob) Stop() {
	if c.cron != nil {
		<-c.cron.Stop().Done()
	}
}
