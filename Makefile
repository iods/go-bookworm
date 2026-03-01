APP_NAME := bookworm

WHOAMI ?= $(shell whoami)
CWD := $(shell pwd)

build:
	@go build -o bin/${APP_NAME} cmd/${APP_NAME}/main.go

test:
	@go run cmd/${APP_NAME}/main.go
	@echo $(WHOAMI)
	@echo $(CWD)

run:
	@go run cmd/${APP_NAME}/main.go