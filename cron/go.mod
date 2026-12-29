module github.com/cipl-sheik/bugtracking-go/cron

go 1.26.0

replace github.com/cipl-sheik/bugtracking-go => ../

require (
	github.com/cipl-sheik/bugtracking-go v1.0.0-beta.2
	github.com/robfig/cron/v3 v3.0.1
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/google/go-cmp v0.7.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)
