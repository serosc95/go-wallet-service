# go-wallet-service

Billetera digital en un solo repositorio: API en Go (`backend/`) y pantalla en React + Vite (`frontend/`). Almacenamiento en memoria, montos en centavos y sin librerías externas en el backend.

## Requisitos

- Go 1.22 o superior
- Node.js 18 o superior (para la pantalla)

## Cómo ejecutar el servicio

```bash
cd backend
go run .          # http://localhost:8080
```

Endpoints: `POST /accounts`, `GET /accounts/{id}` y `POST /transfers`.

## Cómo correr las pruebas

```bash
cd backend
go test -race ./...
```

## Cómo ejecutar la pantalla

En otra terminal:

```bash
cd frontend
npm install
npm run dev       # http://localhost:5173
```

Vite hace proxy de `/accounts` y `/transfers` hacia el backend en `:8080`. La pantalla permite crear cuentas, consultarlas y transferir, mostrando el resultado o el error de la API y deshabilitando el botón mientras la solicitud está en curso.

## Decisión técnica principal

Todo el almacén está protegido por un único `sync.RWMutex`. Una transferencia valida cuentas y fondos, debita el origen y acredita el destino sin soltar el lock: es atómica y no hay interbloqueos. Las lecturas usan `RLock` y pueden ir en paralelo. El costo es serializar escrituras, aceptable en un servicio en memoria de este tamaño. En el frontend, el proxy de Vite evita CORS sin tocar el backend.

## Qué mejoraría con más tiempo

- Locks por cuenta (siempre en el mismo orden) para paralelizar transferencias entre pares distintos.
- Persistencia con transacciones e idempotencia vía `Idempotency-Key`.
- Apagado ordenado, logs estructurados y protección contra overflow de `int64`.
