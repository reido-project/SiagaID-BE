package facilities

type service struct {
	repo *repository
}

func newService(repo *repository) *service {
	return &service{repo: repo}
}
