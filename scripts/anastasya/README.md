# Anastasya C6

Ejecuta desde la raíz del fork con Go, Node 22 o posterior y el runtime de Codex con `@oai/artifact-tool`.

```powershell
node scripts/anastasya/generate.mjs
```

Para ajustar el objetivo en segundos y la tolerancia en frames por lado, usa las variables de entorno.

```powershell
$env:ANA_SECONDS = '13.75'
$env:ANA_MARGIN = '6'
$env:ANA_WORKERS = '9'
$env:ANA_OUTPUT = 'outputs/Anastasya C6.xlsx'
node scripts/anastasya/generate.mjs
```

El motor nativo del fork calcula el daño. El script busca el runtime de Excel en `~/.cache/codex-runtimes/codex-primary-runtime/dependencies/node`. Si está en otra ubicación, define `ANA_NODE_HOME` con el directorio que contiene `bin` y `node_modules`.

## Etapas

El comando sin argumentos ejecuta todas las etapas. Si solo cambias la ventana, ejecuta `rank` y después `book` con las mismas variables. Repite el flujo completo si modificas el simulador o los GCSL.

- `screen` genera variantes a partir de los patrones únicos de la referencia y de bloques de normales, cancelaciones y desbloqueos. Prueba una semilla en cada equipo y exige seis impactos especiales C6.
- `rank` filtra por tiempo medido en ambos equipos. Prueba cada orden de desbloqueo con ocho semillas y elige el mayor DPS medio por combo y equipo. Repite con semillas de 1 a 100. Los resultados incluyen 0 a 90 frames de espera después del último ciclo.
- `controls` simula los 33 casos de referencia en C6 con el orden estándar, sin la E especial y sin filtro temporal. Los casos 27 y 29 son equivalentes.
- `book` lee los resultados locales de `.cache/work/ana-c6` y exporta el Excel. Cada cambio de ventana requiere actualizar antes el ranking.

Los GCSL conservan las builds y el orden de personajes de los dos equipos suministrados. En los combos, C6 es `skill` y E es `skill[unseal=...]`. MV SSC/s usa los multiplicadores de los impactos directos de Stellar-Conduct registrados por gcsim. La duración se mide desde hE hasta el inicio del cambio de personaje. Se usan las primeras cinco rotaciones completas para MV, tiempo y cargas. El daño y el DPS se miden sobre las seis rotaciones.

La clasificación usa el DPS sin espera. Las diferencias pequeñas pueden cambiar al variar las semillas. La referencia histórica emplea otras builds. Sus porcentajes comparativos no aíslan el efecto de la constelación.
