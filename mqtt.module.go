package mqtt

import (
	"github.com/nexgou/server/src/common"
	"github.com/nexgou/server/src/config"
	"github.com/nexgou/server/src/core"
	"github.com/nexgou/server/src/logger"
)

// Module is a ready-to-use Nexgou module that registers and exports MQTTService.
// MQTTService implements the queues.Queue interface and additionally exposes
// MQTT-specific operations: Connect, Publish, Subscribe, Disconnect.
//
// Required environment variables:
//
//	MQTT_BROKER    = "tcp://localhost:1883"   (default)
//	MQTT_CLIENT_ID = "nexgou"                (default)
//
// Optional:
//
//	MQTT_USERNAME
//	MQTT_PASSWORD
//	MQTT_CLEAN_SESSION = "true"  (default: "true")
//	MQTT_QOS           = "1"     (default: "1", valid: 0, 1, 2)
//
// Usage:
//
//	var AppModule = nexgou.Module(nexgou.ModuleOptions{
//	    Imports: []nexgou.IModule{
//	        nexgou.ConfigModule,
//	        nexgou.LogModule,
//	        mqtt.Module,
//	    },
//	})
//
//	func NewSensorService(m *mqtt.MQTTService) *SensorService { ... }
var Module common.IModule = core.NewModule(common.ModuleOptions{
	Imports: []common.IModule{
		config.ConfigModule,
		logger.LogModule,
	},
	Providers: []any{NewMQTTService},
	Exports:   []any{NewMQTTService},
})
