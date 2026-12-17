PYTHON ?= python3
BIN := $(CURDIR)/.tools/bin
PY := .venv/bin/python

.PHONY: setup generate
setup:
	$(PYTHON) -m venv .venv
	$(PY) -m pip install -r requirements.txt
	GOBIN="$(BIN)" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
	GOBIN="$(BIN)" go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
	$(MAKE) generate
	go mod download

generate:
	mkdir -p gen/media/v1 generated
	PATH="$(BIN):$$PATH" $(PY) -m grpc_tools.protoc -I proto --go_out=gen/media/v1 --go_opt=paths=source_relative --go-grpc_out=gen/media/v1 --go-grpc_opt=paths=source_relative --python_out=generated --grpc_python_out=generated proto/media.proto
