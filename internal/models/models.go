package models

import "time"

type App struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	RepoURL     string `json:"repo_url"`
	RepoBranch  string `json:"repo_branch"`
	RootPath    string `json:"root_path"`
	ComposePath string `json:"compose_path"`
	AutoDeploy  bool   `json:"auto_deploy"`
	CreatedAt   any    `json:"created_at"`
	UpdatedAt   any    `json:"updated_at"`
}

type Deploy struct {
	ID          string `json:"id"`
	AppID       string `json:"app_id"`
	Status      string `json:"status"`
	TriggeredBy string `json:"triggered_by"`
	CommitSha   string `json:"commit_sha"`
	CommitMsg   string `json:"commit_msg"`
	ErrorMsg    string `json:"error_msg"`
}

type EnvVar struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	IsSecret bool   `json:"is_secret"`
}

type Domain struct {
	ID           string     `json:"id"`
	Host         string     `json:"host"`
	IsPrimary    bool       `json:"is_primary"`
	TLSStatus    string     `json:"tls_status"`
	TLSExpiresAt *time.Time `json:"tls_expires_at"`
	AppCount     int        `json:"app_count"`
}

type LogLine struct {
	ID       int64  `json:"id"`
	AppID    string `json:"app_id"`
	DeployID string `json:"deploy_id"`
	Service  string `json:"service"`
	Level    string `json:"level"`
	Message  string `json:"message"`
	Ts       int64  `json:"ts"`
}
