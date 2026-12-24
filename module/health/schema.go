package health

type HealthStatus string

const (
	HealthStatusRunning HealthStatus = "running"
	HealthStatusError   HealthStatus = "error"
)

type HealthResponse struct {
	Message string       `json:"message"`
	Status  HealthStatus `json:"status"`
}
