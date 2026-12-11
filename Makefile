include .env
export

run:
	reflex -s -r '\.go$$' go run ./cmd/main.go server
