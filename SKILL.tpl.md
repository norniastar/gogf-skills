---
name: {{SKILL_NAME}}
description: "Conventions, official documentation and runnable example projects for building Go services with GoFrame v2 (github.com/gogf/gf/v2). Use when the Go project's go.mod requires github.com/gogf/gf/v2, its code imports github.com/gogf/gf/v2/..., or the user asks to create, migrate or extend a GoFrame project: HTTP/gRPC APIs, controllers and services, routing and middleware, configuration, ORM/DAO/DO/entity and transactions, validation, errors, logging, caching, the gf CLI (gf init, gf gen dao/ctrl/pb) and microservice components (registry, config center, tracing, metrics). Do not use for Go projects without GoFrame, for other Go frameworks, or for frontend-only work."
license: Apache-2.0
---

# GoFrame v2

This skill bundles the official GoFrame documentation (Chinese, `references/`) and complete example projects (`examples/`). GoFrame's API has changed across v2 minor releases, so look an API up here before relying on memory, and prefer what the project's own code already does.

## Workflow

1. **Check the version.** Read `github.com/gogf/gf/v2` in `go.mod`. If a method you need is missing from the docs or examples, check that it exists in that version, e.g. `go doc github.com/gogf/gf/v2/database/gdb Model.Unscoped`, instead of guessing.
2. **Follow the project first.** Read neighbouring code for its layering, response format, error codes and naming. When the project already does something differently from the defaults below, keep the project's way and mention the difference only if it causes a bug. If a request conflicts with how GoFrame behaves (for example, adding a `deleted_at IS NULL` filter the ORM already adds), point to the relevant document and explain the effect; if the user still wants it, do it their way.
3. **Look things up on demand.** Search [`references/README.MD`](./references/README.MD) (one line per document) for the component or method, e.g. `grep -n "gdb\|事务" references/README.MD`, then open only the documents you need. For a whole service, start from an example in [`examples/README.MD`](./examples/README.MD).
4. **Implement**, using the layout and rules below. If the planned approach hits an obstacle, try another way within the same scope. Before delivering something different from what was asked (another library, a different API shape, a skipped feature), check with the user.
5. **Verify** (see [Verify your work](#verify-your-work)) before reporting the task as done.

## Project layout

New HTTP or gRPC projects start from `gf init <name>` (see [项目创建-init](./references/开发工具/项目创建-init.md)); the complete reference implementations are [practices/user-http-service](./examples/practices/user-http-service) and [practices/user-grpc-service](./examples/practices/user-grpc-service).

| Path | Contains | Written by |
| --- | --- | --- |
| `api/<module>/v1/` | Request/response structs: `g.Meta` path/method tags, `v:` validation tags | You |
| `internal/controller/<module>/` | One method per API, mapping request → service call → response | `gf gen ctrl` creates the files; you fill in method bodies |
| `internal/service/<domain>/` | Business logic as a concrete `Service` struct built by `New()` | You |
| `internal/dao/`, `internal/model/do/`, `internal/model/entity/` | Table access objects and models | `gf gen dao` only |
| `manifest/config/config.yaml` | Runtime config (server, database, logger, redis) | You |
| `hack/config.yaml` | gf CLI settings, e.g. the `gen dao` database link | You |

- Files headed `Code generated ... DO NOT EDIT` are overwritten by the next `gf gen` run, so edits there are lost. To change a table model, change the schema and run `gf gen dao`; to add an endpoint, add the `Req`/`Res` structs under `api/` and run `gf gen ctrl`. If you cannot run the generator (no gf CLI or no database), give the user the command to run instead of writing those files by hand.
- Put business logic directly in `internal/service/<domain>` as plain structs, as the practice examples do. Use the `internal/logic` + `gf gen service` interface-registration pattern only when the project already uses it or the user asks for it; it adds an indirection layer most services do not need.

## Database (ORM)

Read [数据库ORM](./references/核心组件/数据库ORM/数据库ORM.md) and the `ORM最佳实践/` documents before non-trivial ORM work.

**Use generated DO structs for `Data()` and `Where()`, not `g.Map`.** DO fields are typed to the table, unset (`nil`) fields are skipped, and a renamed column becomes a compile error after `gf gen dao` instead of a silent bug:

```go
cols := dao.User.Columns()

// Update only the fields that were provided: nil fields are ignored.
data := do.User{}
if in.Nickname != "" {
    data.Nickname = in.Nickname
}
_, err = dao.User.Ctx(ctx).Where(cols.Id, in.Id).Data(data).Update()

// Set a column to NULL explicitly.
_, err = dao.User.Ctx(ctx).Where(do.User{Id: id}).Data(do.User{LastLoginAt: gdb.Raw("NULL")}).Update()

// Avoid: column names are unchecked strings.
_, err = dao.User.Ctx(ctx).Data(g.Map{"nickname": in.Nickname}).Where("id", in.Id).Update()
```

**Let the ORM maintain `created_at`, `updated_at` and `deleted_at`** ([时间维护](./references/核心组件/数据库ORM/ORM链式操作/ORM链式操作-时间维护/ORM链式操作-时间维护.md)). When a table has these columns:

- `created_at` is written on insert, `updated_at` on insert/update/save; do not set them yourself.
- `Delete()` becomes `UPDATE ... SET deleted_at=...`, and every query gets `deleted_at IS NULL` added. Do not add that condition yourself or soft-delete with a manual `Update`.
- Use `Unscoped()` to read soft-deleted rows or to delete physically.
- A datetime `deleted_at` must be nullable. Column names can be changed with `createdAt`/`updatedAt`/`deletedAt` under `database` in the config.

**Other rules:**

- Always call `.Ctx(ctx)` so tracing, logging and transactions follow the request.
- Run multi-statement writes in `dao.X.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error { ... })` and use the closure's `ctx` inside it: the transaction travels in that `ctx`, so `dao.Y.Ctx(ctx)` calls join it ([闭包操作](./references/核心组件/数据库ORM/ORM事务处理/ORM事务处理-闭包操作.md)).
- For single-record queries, `Scan(&ptr)` into a nil pointer and check `ptr == nil` for "not found" instead of comparing with `sql.ErrNoRows` ([详情](./references/核心组件/数据库ORM/ORM最佳实践/查询时避免返回对象初始化及sql.ErrNoRows判断.md)).

## Errors, validation and responses

- Create and wrap errors with `gerror` (`gerror.New`, `gerror.Wrap`, `gerror.NewCode(gcode.CodeNotFound, ...)`), not `errors.New` or `fmt.Errorf`: `gerror` keeps the stack trace and the error code that the response middleware turns into the API `code` field ([错误处理-最佳实践](./references/核心组件/错误处理/错误处理-最佳实践.md)).
- Validate input with `v:` tags on the `Req` struct ([校验规则](./references/核心组件/数据校验/数据校验-校验规则.md)); the server validates before the controller runs, so do not repeat those checks by hand.
- Controllers return `(res *XxxRes, err error)`; the standard response wrapper comes from `ghttp.MiddlewareHandlerResponse` or the project's own middleware ([统一返回结构](./references/快速开始/统一返回结构.md)).

## Style

- Reuse existing helpers, services and constants before adding new ones; search the project first.
- Prefer GoFrame components (`g.Cfg()`, `g.Log()`, `gcache`, `gconv`, `gtime`, `gclient`) over adding third-party libraries for the same job, unless the project already uses one.
- Group three or more related declarations in one `var ( ... )` block, as the generated and example code does.

## Verify your work

Run these from the module root and fix what they report; show the commands and their results to the user:

```bash
gofmt -l .        # prints nothing when formatting is clean
go build ./...
go vet ./...
go test ./...     # or the package you changed: go test ./internal/service/user/...
```

- After changing `api/` structs, run `gf gen ctrl`; after a schema change, run `gf gen dao`; then build again.
- For an HTTP change, start the service (`gf run main.go` or `go run main.go`) and call the endpoint with `curl`, or open the generated OpenAPI page if the project enables it, to confirm the route, validation and response shape.
- If a step cannot run here (no database, no gf CLI, no network), finish everything else, then say which step was skipped, why, and the command the user should run. Do not report that step as passed.
