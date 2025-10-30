# Example of a Microservice with GRPC and Logging Feature
**Author:** Fábio Sartori

## Install Protobuf

### Linux
```bash
sudo apt-get install -y protobuf-compiler
```

### MacOS
```bash
brew install protobuff
```

### GRPC and Protobuffer Golang Dependencies

#### Protobuf Compiler

* Linux - DEB

```bash
apt install -y protobuf-compiler
protoc --version  # Ensure compiler version is 3+
```

*  MacOS

```bash
brew install protobuf
protoc --version  # Ensure compiler version is 3+
```

* Windows

```bash
> winget install protobuf
> protoc --version # Ensure compiler version is 3+
```

#### Go Libraries

```bash
go get -u google.golang.org/protobuf/cmd/protoc-gen-go
go install google.golang.org/protobuf/cmd/protoc-gen-go

go get -u google.golang.org/grpc/cmd/protoc-gen-go-grpc
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc
```

**NOTE:** You should add the protoc-gen-go-grpc to your PATH
```bash
PATH="${PATH}:${HOME}/go/bin"
```

---

## Generate ProtoBuf

### Generate Golang / Protobuf Related Files
```bash
protoc --go_out=. --go-grpc_out=. proto/swa_service.proto
```

### Install New Dependencies

```bash
go mod tidy
```

---

## Instal Evans gRPC Client (OPTIONAL)

```bash
go install github.com/ktr0731/evans@latest
```
