# Architecture

## Tag Pairs

Every tool in this library is behind the `dev` build tag, separated into `backend/` (server) and `frontend/` (browser). This ensures that only development builds get development tools, and production builds carry none of them, while `web/server` never pulls browser-only packages (`layout/app`, `syscall/js`). The files come in pairs:
- `backend/server.go` (`dev`) and `backend/server_off.go` (`!dev`)
- `frontend/menu.go` (`dev`), `frontend/memstats.go` (`dev`), and `frontend/menu_off.go` (`!dev`)

The same exported names exist on both sides of each pair.

## Why No Init

We do not use `init()` functions for side effects or automatic registration. Everything is mounted explicitly via function arguments. This explicit passing makes sure that development tools aren't automatically injected unless strictly configured in the caller.

## Mount Guards

The mounts for the development tools guard access with explicit requirements:
- The API route table (`router.IntrospectionPath`) requires `api_explorer:read`.
- The database diagram (`erd.SchemaPath`) requires `db_schema:read`.

These permission checks ensure that even in development mode, only users explicitly granted those permissions can access the introspective screens.
