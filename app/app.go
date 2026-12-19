package app

import (
	"errors"
	"fmt"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
	"log"

	"github.com/Sownix21/xS-UI/config"
	"github.com/Sownix21/xS-UI/core"
	"github.com/Sownix21/xS-UI/cronjob"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/service"
	"github.com/Sownix21/xS-UI/sub"
	"github.com/Sownix21/xS-UI/web"

	"github.com/op/go-logging"
)

type APP struct {
	service.SettingService
	TrialDeadline  int64
	activeSettings map[string]string
	configService  *service.ConfigService
	webServer      *web.Server
	subServer      *sub.Server
	cronJob        *cronjob.CronJob
	logger         *logging.Logger
	core           *core.Core
}

func NewApp() *APP {
	return &APP{}
}

func (a *APP) Init() error {
	log.Printf("%v %v", config.GetName(), config.GetVersion())

	a.initLog()

	err := database.InitDB(config.GetDBPath())
	if err != nil {
		return err
	}

	// Init Setting
	a.SettingService.GetAllSetting()

	a.core = core.NewCore()

	a.cronJob = cronjob.NewCronJob()
	a.webServer = web.NewServer()
	a.subServer = sub.NewServer()

	a.configService = service.NewConfigService(a.core)

	return nil
}

func (a *APP) Start() error {
	if _, err := service.RestoreListenerTrial(true); err != nil {
		return err
	}
	err := a.startCandidate()
	if err != nil && a.TrialDeadline != 0 {
		a.Stop()
		if _, restoreErr := service.RestoreListenerTrial(true); restoreErr != nil {
			return restoreErr
		}
		a.webServer = web.NewServer()
		a.subServer = sub.NewServer()
		return a.startCandidate()
	}
	return err
}

func (a *APP) startCandidate() error {
	deadline, err := service.ArmListenerTrial()
	if err != nil {
		return err
	}
	a.TrialDeadline = deadline
	settings, err := a.GetAllSetting()
	if err != nil {
		return err
	}

	loc, err := a.SettingService.GetTimeLocation()
	if err != nil {
		return err
	}

	trafficAge, err := a.SettingService.GetTrafficAge()
	if err != nil {
		return err
	}

	statsBucketSeconds, err := a.SettingService.GetStatsBucketSeconds()
	if err != nil {
		return err
	}

	err = a.cronJob.Start(loc, trafficAge, statsBucketSeconds)
	if err != nil {
		return err
	}

	err = a.webServer.Start()
	if err != nil {
		return err
	}

	err = a.subServer.Start()
	if err != nil {
		return err
	}

	// StartCore does nothing while maintenance is on, so say why rather than
	// leave the operator looking at a panel that came up with no core.
	if maintenance, mErr := a.SettingService.GetMaintenance(); mErr == nil && maintenance {
		logger.Warning("maintenance mode is on: core not started, clients cannot connect")
	} else {
		err = a.configService.StartCore()
		if err != nil {
			logger.Error(err)
		}
	}

	a.activeSettings = *settings
	return nil
}

func (a *APP) Stop() {
	err := a.subServer.Stop()
	if err != nil {
		logger.Warning("stop Sub Server err:", err)
	}
	err = a.webServer.Stop()
	if err != nil {
		logger.Warning("stop Web Server err:", err)
	}
	// Not before the servers: each of them can wait 30s for a request that is
	// still in progress, and clients go on using the core meanwhile, so the
	// stats and depletion jobs must run until then. Not after the core either,
	// or the watchdog would start it again.
	a.cronJob.Stop()
	err = a.configService.StopCore()
	if err != nil {
		logger.Warning("stop Core err:", err)
	}
}

func (a *APP) initLog() {
	switch config.GetLogLevel() {
	case config.Debug:
		logger.InitLogger(logging.DEBUG)
	case config.Info:
		logger.InitLogger(logging.INFO)
	case config.Warn:
		logger.InitLogger(logging.WARNING)
	case config.Error:
		logger.InitLogger(logging.ERROR)
	default:
		log.Fatal("unknown log level:", config.GetLogLevel())
	}
}

var ErrListenerRestored = errors.New("previous listener configuration restored")

func (a *APP) RestartApp() error {
	previous := a.activeSettings
	a.Stop()
	start := func() error {
		a.webServer = web.NewServer()
		a.subServer = sub.NewServer()
		return a.startCandidate()
	}
	if err := start(); err != nil {
		a.Stop()
		// A bind failure can only be detected after the previous listeners close.
		// Restore the last working startup settings and leave client data intact.
		if restored, restoreErr := service.RestoreListenerTrial(true); restoreErr != nil {
			return restoreErr
		} else if restored {
			if recoveryErr := start(); recoveryErr == nil {
				return fmt.Errorf("%w: %w", ErrListenerRestored, err)
			} else if previous == nil {
				return fmt.Errorf("restart: %v; recovery: %w", err, recoveryErr)
			}
			// A subscription listener or another startup setting changed in the same save.
			a.Stop()
		}
		if previous == nil {
			return err
		}
		restoreErr := database.GetDB().Transaction(func(tx *gorm.DB) error {
			for _, key := range []string{"webListen", "webPort", "webPath", "webDomain", "webCertFile", "webKeyFile", "webURI", "subListen", "subPort", "subPath", "subDomain", "subCertFile", "subKeyFile", "subURI", "timeLocation", "sessionMaxAge", "trafficAge", "statsBucketSeconds"} {
				if e := tx.Model(&model.Setting{}).Where("key = ?", key).Update("value", previous[key]).Error; e != nil {
					return e
				}
			}
			return nil
		})
		if restoreErr == nil {
			restoreErr = start()
		}
		if restoreErr != nil {
			return fmt.Errorf("restart: %v; recovery: %w", err, restoreErr)
		}
		return fmt.Errorf("%w: %w", ErrListenerRestored, err)
	}
	return nil
}

func (a *APP) GetCore() *core.Core {
	return a.core
}
