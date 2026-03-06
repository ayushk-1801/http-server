package router

import (
	"http-server/http"
)

type HandleFunc func(*http.Request) *http.Response
type Middleware func(HandleFunc) HandleFunc

type Router struct {
	routes     map[string]map[string]HandleFunc
	middleware []Middleware
}

func (r *Router) Use(m Middleware) {
	r.middleware = append(r.middleware, m)
}

func New() *Router {
	return &Router{
		routes: make(map[string]map[string]HandleFunc),
	}
}

func (r *Router) Register(method string, path string, handler HandleFunc) {

	if r.routes[method] == nil {
		r.routes[method] = make(map[string]HandleFunc)
	}

	r.routes[method][path] = handler
}

func (r *Router) Handle(req *http.Request) *http.Response {

	methodRoutes := r.routes[req.Method]

	if methodRoutes != nil {

		handler := methodRoutes[req.Path]

		if handler != nil {

			for i := len(r.middleware) - 1; i >= 0; i-- {
				handler = r.middleware[i](handler)
			}

			return handler(req)
		}
	}

	return &http.Response{
		StatusCode: 404,
		StatusText: "Not Found",
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: []byte("404 page not found"),
	}
}
