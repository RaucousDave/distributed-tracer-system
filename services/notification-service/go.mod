module github.com/RaucousDave/tracing/service/notification-service

go 1.26.2

// require github.com/RaucousDave/tracing/proto v0.0.0-00010101000000-000000000000

require (
	github.com/RaucousDave/tracing/proto v0.0.0-00010101000000-000000000000
	github.com/RaucousDave/tracing/utils v0.0.0-00010101000000-000000000000
	google.golang.org/grpc v1.84.0
)

require (
	golang.org/x/net v0.57.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.40.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260706201446-f0a921348800 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/RaucousDave/tracing/proto => ../github.com/RaucousDave/tracing/proto

replace github.com/RaucousDave/tracing/utils => ../utils
