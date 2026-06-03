package usecase

type HealthUsecase struct{}

func NewHealthUsecase() *HealthUsecase {
	return &HealthUsecase{}
}

func (u *HealthUsecase) Check() map[string]string {
	return map[string]string{
		"status": "ok",
	}
}
