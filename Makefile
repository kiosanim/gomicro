.PHONY: proto

all: build build-client build-grpc-server
#/////////// REST ///////////#

build:
	@go build -o bin/rest-server cmd/main.go

run: build
	./bin/rest-server

build-client:
	@go build -o bin/rest-client cmd/main-client.go

run-client: build-client
	./bin/rest-client

#/////////// GRPC ///////////#

build-grpc-server:
	@go build -o bin/grpc-server cmd/main-grpc-server.go

grpc-proto:
	protoc --go_out=. --go-grpc_out=. proto/swa_service.proto

run-grpc-server: build-grpc-server
	./bin/grpc-server

build-grpc-client:
	@go build -o bin/grpc-client cmd/main-grpc-client.go

run-grpc-client: build-grpc-client
	./bin/grpc-server

#---| Both |---#
clean:
	@rm -f bin/rest-server
	@rm -f /bin/rest-client
	@rm -f /bin/grpc-server
	@rm -f /bin/grpc-client

test:
	go test -v ./...