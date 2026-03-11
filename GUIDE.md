# Development Guide

This document contains detailed instructions for developing, generating code, and testing the Product Service.

---

## 🛠️ Working with Protobuf (`buf`)

We use [**Buf**](https://buf.build/) to manage our Protobuf definitions and code generation. This simplified workflow replaces complex `protoc` commands.

### What does `buf generate` do?
The command `buf generate` reads the `buf.gen.yaml` configuration and automatically executes plugins to:
1. **Go Protobuf stubs**: Generates standard Go structs from proto files (`.pb.go`).
2. **gRPC Service**: Generates the gRPC server and client interfaces (`_grpc.pb.go`).
3. **gRPC-Gateway**: Generates the reverse-proxy code to allow REST (JSON/HTTP) calls to be translated into gRPC calls (`.pb.gw.go`).
4. **OpenAPI (Swagger)**: Produces the API documentation schema (`.swagger.json`).

**Usage:**
```bash
buf generate
```
*Note: Generated files are output to `gen/go/` and `gen/openapiv2/`.*

---

## 📡 Event-Driven Architecture (MQTT)

The service is integrated with an MQTT broker (**EMQX**) to broadcast state changes.

### Event Topics
- `events/product/created`: Published when a new product is successfully stored.
- `events/product/updated`: Published when a product is partially updated (patched).

### Viewing Events Locally
You can use any MQTT client or the command line if you have `mosquitto` tools installed:
```bash
# Listen to all product events
mosquitto_sub -h localhost -p 1883 -t "events/product/#" -v
```

Alternatively, visit the **EMQX Dashboard**: [http://localhost:18083](http://localhost:18083) (User: `admin`, Pass: `public`).

---

## ✅ Testing & Verification

### Run all tests
```bash
go test ./... -v
```

### Build Check
To ensure the containerization is valid before pushing:
```bash
docker-compose build
```

---

## 🏗️ Architecture Layers
This project follows **Clean Architecture** principles to ensure the code remains testable and decoupled:

1. **Domain**: Core entities and business interfaces.
2. **UseCase**: Orchestrates business logic and calls repositories/publishers.
3. **Repository**: Specific database implementation (PostgreSQL/SQLX).
4. **Infrastructure**: Specific technical tools (MQTT Publisher).
5. **Delivery**: Entry points for external triggers (gRPC/HTTP).
