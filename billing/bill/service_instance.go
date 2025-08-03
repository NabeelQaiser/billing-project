package bill

var (
	serviceInstance Service
)

func GetService(repo Repository) Service {
	serviceInstance = newService(repo)

	return serviceInstance
}
