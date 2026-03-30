package msgs

import (
	"time"

	"github.com/harbr/tui/internal/models"
)

type TickMsg time.Time
type PollMsg time.Time

type AppsLoadedMsg struct {
	Apps []models.App
	Err  error
}

type DeploysLoadedMsg struct {
	Deploys []models.Deploy
	Err     error
}

type QueueLoadedMsg struct {
	Active, Waiting, Done []models.Deploy
	Err                   error
}

// QueueSnapshotMsg carries the raw /api/queue payload.
// We keep this typed loosely to avoid coupling shared models to queue-specific fields.
type QueueSnapshotMsg struct {
	Queue any
	Err   error
}

type DomainsLoadedMsg struct {
	Domains []models.Domain
	Err     error
}

type EnvLoadedMsg struct {
	Vars []models.EnvVar
	Err  error
}

type EnvSavedMsg struct{ Err error }

type DeployTriggeredMsg struct {
	Deploy models.Deploy
	Err    error
}

type LogLineMsg struct{ Line models.LogLine }
type LogStreamClosedMsg struct{}

type LogStreamStatusMsg struct {
	Connected bool
	Backoff   time.Duration
	Err       error
}

type AgentStatusMsg struct{ Online bool }

type APIErrorMsg struct{ Err error }

type LoginSuccessMsg struct{}
type LoginErrorMsg struct{ Err error }
