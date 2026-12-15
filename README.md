# go-wallet-service

Microservicio en Go que crea cuentas, consulta saldos y transfiere dinero entre cuentas, con almacenamiento en memoria y seguro ante solicitudes concurrentes. Solo usa la librería estándar.

## Requisitos

Go 1.22 o superior.

## Cómo ejecutar

```bash
cd backend
go run .          # escucha en http://localhost:8080
```

Endpoints: `POST /accounts`, `GET /accounts/{id}` y `POST /transfers`. Los montos son enteros en centavos.

## Cómo correr las pruebas

```bash
cd backend
go test -race ./...
```

## Decisión técnica principal

Todo el almacén está protegido por un único `sync.RWMutex`. Una transferencia valida las cuentas y los fondos, debita el origen y acredita el destino sin soltar el lock, así que es atómica: o se aplica completa o no cambia nada. Con un solo lock no hay posibilidad de interbloqueos, y es fácil razonar sobre el código y comprobarlo con `-race`. Las consultas de saldo usan el lock de lectura y pueden ejecutarse en paralelo. El costo es que las escrituras se procesan una a la vez, lo cual es aceptable para un servicio en memoria de este tamaño.

## Qué mejoraría con más tiempo

- Locks por cuenta adquiridos siempre en el mismo orden, para que transferencias entre cuentas distintas corran en paralelo.
- Persistencia en una base de datos con transacciones, en lugar de memoria.
- Idempotencia mediante un encabezado `Idempotency-Key`, para que un reintento del cliente no duplique una transferencia.
- Protección contra desbordamiento de `int64` al acreditar saldos.
- Apagado ordenado del servidor y logs estructurados.
