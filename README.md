# MQTT Module

MQTT v3.1/v3.1.1 client for IoT and lightweight pub/sub messaging. Supports wildcards, retained messages, configurable QoS levels, and persistent sessions. Implements the `Queue` interface. Wraps `paho.mqtt.golang`.

## When to use

Use `MQTTModule` when you need:

- IoT device communication (sensors, actuators, embedded systems)
- Low-bandwidth messaging over unreliable networks
- Retained messages so new subscribers receive the last known value
- QoS guarantees (at-most-once, at-least-once, exactly-once)

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `MQTT_BROKER` | `tcp://localhost:1883` | Broker URL (`tcp://`, `ssl://`, or `ws://`) |
| `MQTT_CLIENT_ID` | `nexgou-mqtt` | Unique client identifier |
| `MQTT_QOS` | `1` | Default QoS: `0` = at-most-once, `1` = at-least-once, `2` = exactly-once |

## API Reference

### `MQTTService` (implements `Queue`)

| Method | Signature | Description |
|--------|-----------|-------------|
| `Publish` | `(ctx, topic string, payload []byte) error` | Publish at the configured default QoS |
| `PublishRetained` | `(ctx, topic string, payload []byte, qos byte) error` | Publish as a retained message (broker keeps last value) |
| `Subscribe` | `(ctx, topic string, handler MessageHandler) (Subscription, error)` | Subscribe at the configured default QoS |
| `SubscribeQoS` | `(ctx, topic string, qos byte, handler MessageHandler) (Subscription, error)` | Subscribe with explicit QoS |
| `Unsubscribe` | `(sub Subscription) error` | Unsubscribe from a topic |
| `Close` | `() error` | Disconnect from the broker |
| `Client` | `() mqtt.Client` | Access the underlying Paho client |

### MQTT Topic Wildcards

| Wildcard | Level | Example | Matches |
|----------|-------|---------|---------|
| `+` | Single | `sensor/+/temperature` | `sensor/room1/temperature`, `sensor/room2/temperature` |
| `#` | Multi | `sensor/#` | `sensor/room1/temperature`, `sensor/room1/humidity`, etc. |

## Practical Usage

### 1. Publish a sensor reading

```go
type Reading struct {
    Value float64 `json:"value"`
    Unit  string  `json:"unit"`
}

func (s *SensorService) SendReading(ctx context.Context, sensorID string, r Reading) error {
    topic := fmt.Sprintf("sensor/%s/temperature", sensorID)
    data, _ := json.Marshal(r)
    return s.mqtt.Publish(ctx, topic, data)
}
```

### 2. Subscribe to all sensors with a wildcard

```go
func NewDashboard(m *nexgou.MQTTService) *Dashboard {
    m.Subscribe(ctx, "sensor/+/temperature", func(msg nexgou.QueueMessage) {
        // msg.Topic contains the full topic, e.g. "sensor/room1/temperature"
        var r Reading
        json.Unmarshal(msg.Payload, &r)
        updateDashboard(msg.Topic, r)
    })
    return &Dashboard{mqtt: m}
}
```

### 3. Retained message (last-value cache)

```go
// New subscribers immediately receive this value even if published before they connected
s.mqtt.PublishRetained(ctx, "device/thermostat/setpoint", []byte("21.5"), 1)
```

### 4. Subscribe with explicit QoS 2 (exactly-once)

```go
// Use QoS 2 for critical commands where duplicate delivery would cause problems
s.mqtt.SubscribeQoS(ctx, "device/+/command", 2, func(msg nexgou.QueueMessage) {
    executeCommand(msg.Payload)
})
```

### 5. Subscribe to all topics under a hierarchy

```go
// `#` must be the last character in the topic filter
s.mqtt.Subscribe(ctx, "building/floor3/#", func(msg nexgou.QueueMessage) {
    fmt.Println("Floor 3 event:", msg.Topic)
})
```

### 6. Module wiring

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.ConfigModule,
        nexgou.LogModule,
        nexgou.MQTTModule,
    },
    Providers: []any{NewSensorService, NewDashboard},
})
```

---

# Módulo MQTT

Cliente MQTT v3.1/v3.1.1 para IoT y mensajería pub/sub ligera. Soporta comodines, mensajes retenidos y niveles de QoS configurables. Implementa la interfaz `Queue`. Envuelve `paho.mqtt.golang`.

## Cuándo usarlo

Usa `MQTTModule` cuando necesites:

- Comunicación con dispositivos IoT (sensores, actuadores, sistemas embebidos)
- Mensajería de bajo ancho de banda sobre redes poco fiables
- Mensajes retenidos para que los nuevos suscriptores reciban el último valor conocido
- Garantías de QoS (at-most-once, at-least-once, exactly-once)

## Configuración

| Variable | Por defecto | Descripción |
|----------|-------------|-------------|
| `MQTT_BROKER` | `tcp://localhost:1883` | URL del broker (`tcp://`, `ssl://` o `ws://`) |
| `MQTT_CLIENT_ID` | `nexgou-mqtt` | Identificador único del cliente |
| `MQTT_QOS` | `1` | QoS por defecto: `0` = at-most-once, `1` = at-least-once, `2` = exactly-once |

## Referencia de API

### `MQTTService` (implementa `Queue`)

| Método | Firma | Descripción |
|--------|-------|-------------|
| `Publish` | `(ctx, topic string, payload []byte) error` | Publicar con el QoS por defecto configurado |
| `PublishRetained` | `(ctx, topic string, payload []byte, qos byte) error` | Publicar como mensaje retenido |
| `Subscribe` | `(ctx, topic string, handler MessageHandler) (Subscription, error)` | Suscribirse con el QoS por defecto configurado |
| `SubscribeQoS` | `(ctx, topic string, qos byte, handler MessageHandler) (Subscription, error)` | Suscribirse con QoS explícito |
| `Unsubscribe` | `(sub Subscription) error` | Cancelar suscripción de un topic |
| `Close` | `() error` | Desconectar del broker |
| `Client` | `() mqtt.Client` | Acceso al cliente Paho subyacente |

### Comodines en topics MQTT

| Comodín | Nivel | Ejemplo | Coincide con |
|---------|-------|---------|--------------|
| `+` | Único | `sensor/+/temperature` | `sensor/room1/temperature`, `sensor/room2/temperature` |
| `#` | Multi | `sensor/#` | `sensor/room1/temperature`, `sensor/room1/humidity`, etc. |

## Uso práctico

### 1. Publicar una lectura de sensor

```go
type Reading struct {
    Value float64 `json:"value"`
    Unit  string  `json:"unit"`
}

func (s *SensorService) SendReading(ctx context.Context, sensorID string, r Reading) error {
    topic := fmt.Sprintf("sensor/%s/temperature", sensorID)
    data, _ := json.Marshal(r)
    return s.mqtt.Publish(ctx, topic, data)
}
```

### 2. Suscribirse a todos los sensores con comodín

```go
func NewDashboard(m *nexgou.MQTTService) *Dashboard {
    m.Subscribe(ctx, "sensor/+/temperature", func(msg nexgou.QueueMessage) {
        // msg.Topic contiene el topic completo, ej. "sensor/room1/temperature"
        var r Reading
        json.Unmarshal(msg.Payload, &r)
        updateDashboard(msg.Topic, r)
    })
    return &Dashboard{mqtt: m}
}
```

### 3. Mensaje retenido (último valor conocido)

```go
// Los nuevos suscriptores reciben este valor inmediatamente aunque se haya publicado antes de conectarse
s.mqtt.PublishRetained(ctx, "device/thermostat/setpoint", []byte("21.5"), 1)
```

### 4. Suscribirse con QoS 2 (exactly-once)

```go
// Usar QoS 2 para comandos críticos donde la entrega duplicada causaría problemas
s.mqtt.SubscribeQoS(ctx, "device/+/command", 2, func(msg nexgou.QueueMessage) {
    executeCommand(msg.Payload)
})
```

### 5. Suscribirse a toda una jerarquía de topics

```go
// `#` debe ser el último carácter del filtro de topic
s.mqtt.Subscribe(ctx, "building/floor3/#", func(msg nexgou.QueueMessage) {
    fmt.Println("Evento en planta 3:", msg.Topic)
})
```

### 6. Configuración de módulo

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.ConfigModule,
        nexgou.LogModule,
        nexgou.MQTTModule,
    },
    Providers: []any{NewSensorService, NewDashboard},
})
```
