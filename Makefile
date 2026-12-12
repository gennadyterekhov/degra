
build:
	go build -o=./dist/degra cmd/main.go

build_all:
	GOOS=linux GOARCH=amd64 go build  -o ./dist/degra_linux_amd64  ./cmd/main.go
	GOOS=darwin GOARCH=amd64 go build -o ./dist/degra_darwin_amd64 ./cmd/main.go
	GOOS=darwin GOARCH=arm64 go build -o ./dist/degra_darwin_arm64 ./cmd/main.go
	GOOS=windows GOARCH=amd64 go build -o ./dist/degra_windows_amd64.exe ./cmd/main.go

