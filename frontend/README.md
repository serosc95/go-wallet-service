# Ledger

Pantalla web de la billetera digital **Ledger**. Forma parte del monorepo `go-wallet-service` y consume la API Go del directorio `backend/`.

## Descripción

Ledger es una interfaz de una sola página que permite operar una billetera digital en memoria: crear cuentas, consultar saldos por identificador y realizar transferencias entre cuentas. Los montos se envían y reciben en **centavos** (enteros), tal como define el contrato de la API. La UI muestra el resultado de cada operación o el mensaje de error que devuelve el backend, y deshabilita el botón de acción mientras la solicitud está en curso.

## Tecnologías utilizadas

| Tecnología | Uso | Versión |
|---|---|---|
| [React](https://react.dev/) | UI y estado local con hooks | `^19.3.1` |
| [react-dom](https://react.dev/) | Montaje en el DOM | `^19.3.1` |
| [Vite](https://vite.dev/) | Bundler y servidor de desarrollo | `^8.4.3` |
| [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react) | Integración React en Vite | `^6.3.1` |
| [oxlint](https://oxc.rs/docs/guide/usage/linter) | Linter (script `npm run lint`) | `^1.97.0` |
| `fetch` (API del navegador) | Llamadas HTTP a la API | nativo |
| [Google Fonts](https://fonts.google.com/) — Sora y Outfit | Tipografía de marca y cuerpo | CDN |

No se utilizan librerías de componentes, de estilos ni de manejo de estado global. Los estilos viven en CSS propio (`index.css`, `App.css`) y los iconos son SVG inline.

## Características principales

- **Crear cuenta:** envía `POST /accounts` con titular y saldo inicial en centavos.
- **Consultar cuenta:** envía `GET /accounts/{id}` y muestra ID, titular y saldo.
- **Transferir:** envía `POST /transfers` entre cuenta origen y destino con un monto en centavos.
- **Feedback de API:** presenta éxito con datos legibles (saldo formateado en COP para visualización) o el campo `error` de respuestas 400/404/422.
- **Estado de carga:** el botón de cada formulario se deshabilita y muestra un indicador mientras la petición está en curso.
- **Proxy de desarrollo:** Vite reenvía `/accounts` y `/transfers` a `http://localhost:8080`, de modo que el front no necesita CORS en local.

## Diseño y experiencia de usuario

- Identidad visual **Ledger** con acento teal, tipografía Sora (marca/títulos) y Outfit (cuerpo).
- Sistema de diseño en variables CSS: colores, espaciado, radios, tipografía y estados semánticos (éxito / error).
- Tres paneles de operación en grid en escritorio; se apilan en pantallas pequeñas.
- Estados vacíos, de éxito y de error por sección, con foco y `aria-busy` en botones durante la carga.
- Layout responsive (desktop, tablet y móvil) sin desbordes horizontales previstos en los breakpoints definidos.

## Requisitos previos

- **Node.js** 18 o superior (recomendado)
- **npm** (incluido con Node.js)
- El **backend** del monorepo en ejecución en `http://localhost:8080` (`cd ../backend && go run .`), para que las operaciones de la pantalla funcionen

## Instalación y ejecución

Desde este directorio (`frontend/`):

```bash
npm install
npm run dev
```

La aplicación queda disponible en la URL que indique Vite (por defecto `http://localhost:5173`).

Otros scripts:

```bash
npm run build    # genera el build de producción en dist/
npm run preview  # sirve el build localmente
npm run lint     # ejecuta oxlint
```

## Estructura del proyecto

```text
frontend/
├── index.html          # Punto de entrada HTML (título Ledger, fuentes)
├── package.json        # Dependencias y scripts
├── vite.config.js      # Vite + proxy hacia el backend
├── public/
│   └── favicon.svg     # Favicon de la marca
└── src/
    ├── main.jsx        # Montaje de React
    ├── App.jsx         # Pantalla única: formularios, fetch y feedback
    ├── App.css         # Estilos de layout, paneles, formularios y alertas
    ├── index.css       # Tokens globales y fondo
    └── assets/         # Recursos estáticos residuales del scaffold
```

La documentación del monorepo completo (API Go, pruebas y arranque conjunto) está en el `README.md` de la raíz del repositorio.
