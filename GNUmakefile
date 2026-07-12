default: install

build:
	go build -o bin/terraform-provider-filegate

install: build
	go install

lint:
	golangci-lint run

generate:
	go generate ./...

fmt:
	gofmt -w .

test:
	go test ./... -v

testacc:
	TF_ACC=1 go test ./... -v -timeout 120m

.PHONY: default build install lint generate fmt test testacc
