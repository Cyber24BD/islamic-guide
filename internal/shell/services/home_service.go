package services

import (
	"islamic-guide/internal/app"
	"islamic-guide/internal/features/home"
)

// HomeService is the Wails-bound facade for the Home dashboard aggregate.
type HomeService struct{ rt *app.Runtime }

// NewHomeService creates the Home facade.
func NewHomeService(rt *app.Runtime) *HomeService { return &HomeService{rt: rt} }

// Dashboard returns the complete Home payload.
func (s *HomeService) Dashboard() (home.Dashboard, error) {
	return s.rt.Home.Dashboard()
}

// Greeting returns the time-of-day Bangla greeting.
func (s *HomeService) Greeting() home.Greeting {
	return s.rt.Home.Greeting()
}
