---
PLAN: "refactor(sides): separar devtools en backend/ y frontend/ — web/server deja de arrastrar layout/app y syscall/js"
EXECUTOR: local
REVIEWER: none
---

> Leer AGENTS.md en la raíz de cada repo antes de cambiar algo.
> **Ejecución local:** cuando pase la verificación final, marcar el paso correspondiente ✅ local en
> `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` y seguir con el siguiente paso. Nunca push, tag ni publicar aquí
> (la publicación va en la puerta del bloque). Nunca `git stash`, `git reset`, `git restore` ni `git checkout -- <archivo>`.

# `devtools` por lados (`backend/` y `frontend/`) — destraba `web/server`

Master: `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` (Bloque A).

## Por qué

- Hoy `webtyp/devtools` mezcla en el paquete raíz `Server(...)` (servidor) y `Menu()` (navegador, importa
  `webtyp.com/layout/app`), además de `memstats_wasm.go`/`memstats_stub.go` con etiquetas `wasm`/`!wasm` (`sides ⚠️ 2`).
- Desde `webtyp/layout` `v0.3.181` (sin etiquetas `wasm`/`!wasm`), `layout/app/peripherals.go` importa
  `webtyp.com/components/peripheralcheck/frontend` → `syscall/js`, `webtyp.com/await`, `webtyp.com/jsvalue`.
- Resultado: cualquier `web/server/main.go` generado por `appkitc` importa `"webtyp.com/devtools"`, arrastra
  `layout/app` → `syscall/js`, y **no compila** (`mjosefa-cms` `TestStories` rojo y Etapa 4 de `PLAN_BOX_SIN_CONEXION`
  bloqueada).
- Arreglo de raíz (regla de `isomorphic-libraries` y `project-layout`): separar por carpeta (`backend/` y `frontend/`),
  nunca por etiquetas `wasm`/`!wasm`.

## Puerta de diseño

1. **Antecedente:** `appkit/backend` + `appkit/browser`, `sse/backend` + `sse/frontend`, `auth/devicepermit` + `frontend/`.
2. **Nombres:** `webtyp.com/devtools/backend` (`Server`) y `webtyp.com/devtools/frontend` (`Menu`). El alias de importación
   `devtools` en los mains generados deja las llamadas intactas (`devtools.Server(...)`, `devtools.Menu()`).
3. **Ledger:** `devtools` 0 funciones nuevas (se mueven a sus subpaquetes), −1 archivo stub (`memstats_stub.go`), −2 avisos `sides`.
4. **Dónde va:** en `webtyp/devtools` (`backend/` y `frontend/`) y las dos líneas de import de `webtyp/appkitc/templates.go`.
5. **Qué borra:** los 6 archivos del paquete raíz de `webtyp/devtools` (`server.go`, `server_off.go`, `menu.go`,
   `menu_off.go`, `memstats_wasm.go`, `memstats_stub.go`).

## APIs usadas (leídas en el árbol local)

| Símbolo | Firma | Archivo |
|---|---|---|
| `ddl.Schema` | `struct{ Steps []Step }` | `webtyp/ddl` |
| `router.Router` | interfaz | `webtyp/router` |
| `model.PolicyDescriber` | interfaz | `webtyp/model` |
| `appmenu.Tools` | `struct{ Screens []layout.DevScreen; ViewAs *ViewAsConfig }` | `webtyp/layout/app` |

Si una firma difiere, detenerse y anotarlo en «Bloqueos» de `EXECUTION_ORDER_MASTER_PLAN.md`; nunca adaptarla adivinando.

## Etapa 1 — `webtyp/devtools`

1. Crear `backend/server.go` (copiando el contenido actual de `server.go`, cambiando `package devtools` por `package backend`; mantener `//go:build dev`).
2. Crear `backend/server_off.go` (copiando `server_off.go`, cambiando `package devtools` por `package backend`; mantener `//go:build !dev`).
3. Crear `frontend/menu.go` (copiando `menu.go`, cambiando `package devtools` por `package frontend`; mantener `//go:build dev`).
4. Crear `frontend/menu_off.go` (copiando `menu_off.go`, cambiando `package devtools` por `package frontend`; mantener `//go:build !dev`).
5. Crear `frontend/memstats.go` (copiando `memstats_wasm.go`, cambiando `//go:build dev && wasm` por `//go:build dev` y `package devtools` por `package frontend`).
6. Borrar los 6 archivos viejos de la raíz:
   `server.go`, `server_off.go`, `menu.go`, `menu_off.go`, `memstats_wasm.go`, `memstats_stub.go`.
7. Pruebas de servidor en `tests/`:
   - `tests/dev_test.go`: cambiar `"webtyp.com/devtools"` por `devtools "webtyp.com/devtools/backend"` y **borrar** `TestMenuHasTools` (se mueve a `frontend/`).
   - `tests/off_test.go`: cambiar `"webtyp.com/devtools"` por `devtools "webtyp.com/devtools/backend"` y **borrar** `TestMenuEmptyInProduction` (se mueve a `frontend/`).
8. Pruebas de navegador en `frontend/`:
   - Nuevo `frontend/menu_dev_test.go`:
     ```go
     //go:build dev

     package frontend_test

     import (
     	"testing"

     	devtools "webtyp.com/devtools/frontend"
     	"webtyp.com/erd"
     	"webtyp.com/router"
     )

     func TestMenuHasTools(t *testing.T) {
     	tools := devtools.Menu()
     	if len(tools.Screens) != 2 || tools.Screens[0].Permission != router.ResourceIntrospection || tools.Screens[1].Permission != erd.ResourceSchema {
     		t.Errorf("devtools.Menu() gave %d screens, want the explorer (%s) then the diagram (%s)", len(tools.Screens), router.ResourceIntrospection, erd.ResourceSchema)
     	}
     	if tools.ViewAs == nil {
     		t.Errorf("ViewAs tool is nil")
     	}
     }
     ```
   - Nuevo `frontend/menu_off_test.go`:
     ```go
     //go:build !dev

     package frontend_test

     import (
     	"testing"

     	devtools "webtyp.com/devtools/frontend"
     )

     func TestMenuEmptyInProduction(t *testing.T) {
     	tools := devtools.Menu()
     	if len(tools.Screens) != 0 || tools.ViewAs != nil {
     		t.Fatalf("devtools.Menu() in production gave %d screens and ViewAs=%v, want none", len(tools.Screens), tools.ViewAs)
     	}
     }
     ```
9. Subir `layout` en `webtyp/devtools`:
   ```bash
   go get webtyp.com/layout@v0.3.182 && go mod tidy
   ```
10. Documentación: actualizar `README.md` y `docs/ARCHITECTURE.md` en `webtyp/devtools` para mostrar
    `devtools "webtyp.com/devtools/backend"` en `web/server/main.go` y `devtools "webtyp.com/devtools/frontend"` en
    `web/browser/main.go`.
11. Verificar: `gotest` en `webtyp/devtools` ✅ (`sides` 0).

## Etapa 2 — `webtyp/appkitc`

1. En `templates.go`:
   - En `appServerTemplateText` (~línea 68): cambiar `"webtyp.com/devtools"` por `devtools "webtyp.com/devtools/backend"`.
   - En `appBrowserTemplateText` (~línea 181): cambiar `"webtyp.com/devtools"` por `devtools "webtyp.com/devtools/frontend"`.
2. En `tests/fixtureapp/web/server/main.go` y `tests/fixtureapp/web/browser/main.go`: actualizar las mismas dos líneas
   de import (o regenerar el fixture si `gotest` lo pide).
3. En `tests/maingen_test.go`: verificar que las aserciones sigan verdes; agregar una aserción de que
   `web/server/main.go` contiene `"webtyp.com/devtools/backend"` y `web/browser/main.go` contiene
   `"webtyp.com/devtools/frontend"`.
4. Verificar: `gotest` en `webtyp/appkitc` ✅.

## Etapa 3 — `webtyp/app` (reinstalar `webtyp` local)

En `webtyp/app`:
- Asegurar `replace webtyp.com/appkitc => ../appkitc` en `go.mod` (quitar al publicar en la puerta).
- `go mod tidy && go install ./cmd/webtyp`.

## Etapa 4 — `veltylabs/mjosefa-cms` (destrabar `web/server`)

1. En `veltylabs/mjosefa-cms/go.mod`: agregar `replace webtyp.com/devtools => ../../webtyp/devtools` y correr `go mod tidy`.
2. Regenerar `web/server/main.go` y `web/browser/main.go` (actualizando el import de `devtools` a `devtools/backend` y
   `devtools/frontend` y quitando las etiquetas `//go:build !wasm` / `//go:build wasm` obsoletas que `appkitc` v0.0.132
   ya eliminó).
3. Verificar:
   ```bash
   go build -tags dev -o /dev/null ./web/server
   GOOS=js GOARCH=wasm go build -o /dev/null ./web/browser
   ```

## Etapas

| # | Repo | Resultado |
|---|---|---|
| 1 | `webtyp/devtools` | `backend/` (`Server`) y `frontend/` (`Menu`), `layout` v0.3.182, `sides` 0, `gotest` ✅ |
| 2 | `webtyp/appkitc` | plantillas y fixture usan `devtools/backend` y `devtools/frontend`, `gotest` ✅ |
| 3 | `webtyp/app` | binario `webtyp` reinstalado con el `appkitc` local |
| 4 | `veltylabs/mjosefa-cms` | `web/server` y `web/browser` compilan sin arrastrar `syscall/js` |

## Verificación final

```bash
gotest                                                      # en webtyp/devtools ✅ (sides 0)
gotest                                                      # en webtyp/appkitc ✅
grep -rn '"webtyp.com/devtools"' webtyp/appkitc/templates.go # → vacío (solo /backend y /frontend)
go build -tags dev -o /dev/null ./web/server                # en veltylabs/mjosefa-cms ✅
GOOS=js GOARCH=wasm go build -o /dev/null ./web/browser     # en veltylabs/mjosefa-cms ✅
```
