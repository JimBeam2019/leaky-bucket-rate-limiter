# Leaky Bucket Rate Limiter API

This project is a small REST API server that implement a pre-user rate limiter using **leaky bucket algorithm**.

## Programming Language

- Go 1.26.4

## How to run the app

1. Under current directory, create a new `.env` file, open the file, and edit the environment variales like the ones in `.env.example`. Example as below:

```
capacity = 5
leak_rate = 1.0
```

2. Under current directory, open a terminal and run the CLI below to start the server.

```bash
go run .
```

3. Open a seperate terminal and run the `curl` CLIs to call the APIs below.

- **POST** `/allow`: Checks whether a user's request is allowed.

```bash
curl -X POST http://localhost:8080/allow -H "Content-Type: application/json" -d '{"user_id": "user1", "timestamp": 1710000000.0}'
```

- **GET** `/users/{user_id}/bucket`: Returns bucket information for the user, or `null` if the user does not exist.

```bash
curl http://localhost:8080/users/user1/bucket
```

## How to run tests

1. Under current directory, open a terminal and run the CLI below to run all test cases.

```bash
go test -v ./...
```

2. Run the CLI below to run all test cases ONLY under `api` folder.

```bash
go test -v leaky-bucket-rate-limiter/api
```

3. Run the CLI below to run all test cases ONLY under `core` folder.

```bash
go test -v leaky-bucket-rate-limiter/core
```

4. Run the CLI below to run all test cases ONLY `domain` folder.

```bash
go test -v leaky-bucket-rate-limiter/domain
```

## Design decisions

1. **Domain**: Data model lives in the domain layer.
2. **Core**: In the core layer, use cases handle application logic, including algorithms and business logics.
3. **API**: HTTP server engineer handles all the APIs in the API layer along with parameter data evaluator.

```
Domain (Entities / Model)
        ↑
Core (Use cases / Logics)
        ↑
API (HTTP server)
```

## Assumptions and trade-offs

### Assumptions

1. Timestamps are given correctly by the API caller.
2. The first POST `/allow` request is always allowed.
3. All the parameters of the API calls are not abnormal.
4. Single-threaded process is used for leaking calculation.

### Trade-offs

1. Single-threaded execution could cause a race condition risk in a real-world scenario.
2. In-memory data can be lost when the server restarts.
3. Since there is no system clock in the server, the caller could pass inaccurate timestamp.
