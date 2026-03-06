package middleware

import (
	"fmt"
	"http-server/http"
	"http-server/router"
	"time"
)

func Logger(next router.HandleFunc) router.HandleFunc {

	return func(req *http.Request) *http.Response {

		start := time.Now()

		res := next(req)

		fmt.Printf("%s %s %d %v\n",
			req.Method,
			req.Path,
			res.StatusCode,
			time.Since(start),
		)

		return res
	}
}