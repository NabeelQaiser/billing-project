package billing

import "encore.dev/middleware"

//encore:middleware target=all
func Authenticate(req middleware.Request, next middleware.Next) middleware.Response {
	// dummy authentication middleware
	// passing through the request without any authentication logic
	return next(req)
}
