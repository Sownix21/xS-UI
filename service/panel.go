package service

import "time"

type PanelService struct{}

var panelRestarts = make(chan struct{}, 1)

func PanelRestarts() <-chan struct{} { return panelRestarts }

func (s *PanelService) RestartPanel(delay time.Duration) error {
	time.AfterFunc(delay, func() {
		select {
		case panelRestarts <- struct{}{}:
		default:
		}
	})
	return nil
}
