package api

type EnvironmentState string

const (
	StateCreated	EnvironmentState = "CREATED"
	StateRunning	EnvironmentState = "RUNNING"
	StateSuspending	EnvironmentState = "SUSPENDING"
	StateSuspended 	EnvironmentState = "SUSPENDED"
	StateRestoring 	EnvironmentState = "RESTORING"
	StateStopping 	EnvironmentState = "STOPPING"
	StateStopped 	EnvironmentState = "STOPPED"
	StateFailed 	EnvironmentState = "FAILED"
)