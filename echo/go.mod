module github.com/cipl-sheik/bugtracking-go/echo

go 1.26.0

replace github.com/cipl-sheik/bugtracking-go => ../

require (
	github.com/cipl-sheik/bugtracking-go v0.1.2
	github.com/google/go-cmp v0.7.0
	github.com/labstack/echo/v5 v5.4.1
)

require golang.org/x/net v0.64.0 // indirect
