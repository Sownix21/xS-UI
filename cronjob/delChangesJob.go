package cronjob

import (
	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/service"
)

type DelChangesJob struct {
	service.ConfigService
}

func NewDelChangesJob() *DelChangesJob {
	return &DelChangesJob{}
}

func (s *DelChangesJob) Run() {
	days, err := s.ConfigService.DelOldChanges()
	if err != nil {
		logger.Warning("Deleting old changes failed: ", err)
		return
	}
	if days > 0 {
		logger.Debug("Changes older than ", days, " days were deleted")
	}
}
