module github.com/cipl-sheik/bugtracking-go/logrus

go 1.26.0

replace github.com/cipl-sheik/bugtracking-go => ../

require (
	github.com/cipl-sheik/bugtracking-go v1.0.0-beta.2
	github.com/google/go-cmp v0.7.0
	github.com/sirupsen/logrus v1.9.3
	github.com/stretchr/testify v1.12.1
)

require (
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sys v0.48.0 // indirect
)
