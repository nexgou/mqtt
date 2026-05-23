module github.com/nexgou/server/src/module/mqtt

go 1.26.3

require (
	github.com/eclipse/paho.mqtt.golang v1.5.1
	github.com/nexgou/server v0.0.0
	github.com/nexgou/server/src/module/queues v0.0.0
)

require (
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	golang.org/x/net v0.55.0 // indirect
	golang.org/x/sync v0.17.0 // indirect
)

replace (
	github.com/nexgou/server => ../../server
	github.com/nexgou/server/src/module/queues => ../queues
)
