check:
	make runquality
	make runformat
run:
	go run cmd/main.go
runquality:
	golangci-lint run --timeout 5m
runalltest:
	go test -race -coverprofile=coverage.out -json ./...
runformat:
	go fmt ./...
# runalltests:
# 	go test ./app/... -cover
# runcoverage:
# 	go test ./app/... -coverprofile=coverage.out && go tool cover -html=coverage.out
tidy:
	go mod tidy
# gen_mock:
# 	go generate ./...