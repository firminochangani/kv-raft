include .env
export

run:
	reflex -s -r '\.go$$' go run ./cmd/main.go server -- -id=node0 -directory=/tmp/kv -api-addr=localhost:8080 -raddr=localhost:9090

run-node-0:
	reflex -s -r '\.go$$' go run ./cmd/main.go server -- -id=node0 -directory=/tmp/kv -api-addr=localhost:8080 -raddr=localhost:9090 -join-addr=localhost:8080

run-node-1:
	reflex -s -r '\.go$$' go run ./cmd/main.go server -- -id=node1 -directory=/tmp/kv -api-addr=localhost:8081 -raddr=localhost:9091 -join-addr=localhost:8080