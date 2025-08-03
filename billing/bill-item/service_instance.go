package billitem

import "encore.app/billing/bill"

func GetServiceInstance(repo Repository, billService bill.Service) (serviceInstance Service) {
	serviceInstance = newService(repo, billService)

	return
}
