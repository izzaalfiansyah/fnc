package health

type HealthService struct{}

func (service *HealthService) CheckHealth() *HealthResponse {
	return &HealthResponse{
		Message: "Application running properly",
		Status:  HealthStatusRunning,
	}
}
