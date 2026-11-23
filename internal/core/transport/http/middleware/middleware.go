package core_http_middleware

import "net/http"

type MiddleWare func(http.Handler) http.Handler