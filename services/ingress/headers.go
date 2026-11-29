package ingress

const (
	headerAuthorization       = "Authorization"
	authorizationBearerPrefix = "Bearer "
	headerContainer           = "X-Orcn-Container"
	headerPort                = "X-Orcn-Port"
	headerRetryAfter          = "Retry-After"
	headerContentLength       = "Content-Length"

	retryAfterRateLimited = "60"
	retryAfterConcurrency = "1"
)
