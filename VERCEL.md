# Arkhe Sim en Vercel

La aplicación se ejecuta en el navegador. El repositorio incluye el motor compilado en `ui/packages/kqmsim/public/main.wasm` y el runtime de Go en `wasm_exec.js`. Ambos se publican con la web.

## Despliegue

1. Subí los cambios al repositorio, incluido el binario `main.wasm`.
2. Importá `arkheopt/kqmsim` en Vercel. Usá la raíz del repositorio como **Root Directory**, **Other** como framework y Node.js 24.x. Elegí la rama que contiene estos cambios, inicialmente `develop`.
3. Dejá que `vercel.json` configure la instalación, la compilación, el directorio de salida y las rutas. No se necesitan credenciales de Cloudflare ni Go en Vercel.
4. Probá una simulación. En la pestaña de red, el pedido a `/main.wasm?v=…` debe devolver `200` con `application/wasm`.

Las imágenes de personajes y equipo se solicitan a través de `/api/assets/`, que apunta a `https://gcsim.app/api/assets/`. **Share config** incluye la configuración en el fragmento del enlace. Quien lo abra puede revisarla y ejecutarla. Los resultados y enlaces antiguos de Cloudflare no se alojan en este sitio.

## Actualizar el motor

Con Node.js y Go disponibles, guardá los cambios de Go en un commit antes de compilar para que los resultados muestren la revisión correcta. Ejecutá desde la raíz del repo

```sh
node ui/packages/kqmsim/scripts/build-wasm.mjs
```

El script usa la versión de Go de `go.mod`, compila `./cmd/wasm` para el navegador y copia el runtime correspondiente. Incluí los archivos generados en el siguiente commit y subilo a la rama de despliegue. Vite calcula la versión de la URL a partir del contenido del WASM en cada build. Al actualizar solo la interfaz podés reutilizar el binario existente.

## Prueba local

Desde la raíz del repositorio, con Node.js 24.x

```sh
cd ui
npx --yes pnpm@11.5.1 --filter @gcsim/kqmsim... --filter gcsim install --frozen-lockfile
npx --yes pnpm@11.5.1 --filter @gcsim/kqmsim typecheck
npx --yes pnpm@11.5.1 --filter @gcsim/kqmsim build
npx --yes pnpm@11.5.1 --filter @gcsim/kqmsim exec vite preview --host 127.0.0.1
```

Pegá el contenido de `packages/e2e/fixtures/sucrose.txt` en el editor, pulsá **Run** y comprobá que se muestre el DPS. Probá **Share config** y abrí el enlace en una pestaña nueva.
