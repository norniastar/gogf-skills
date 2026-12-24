---
name: {{SKILL_NAME}}
description: "Conventions, official documentation and runnable example projects for building Go services with GoFrame v2 (github.com/gogf/gf/v2). Use when the Go project's go.mod requires github.com/gogf/gf/v2, its code imports github.com/gogf/gf/v2/..., or the user asks to create, migrate or extend a GoFrame project: HTTP/gRPC APIs, controllers and services, routing and middleware, configuration, ORM/DAO/DO/entity and transactions, validation, errors, logging, caching, the gf CLI (gf init, gf gen dao/ctrl/pb) and microservice components (registry, config center, tracing, metrics). Do not use for Go projects without GoFrame, for other Go frameworks, or for frontend-only work."
license: Apache-2.0
---

# GoFrame v2

## What this skill contains

- `references/`: the official GoFrame documentation (Chinese), with one index per topic and one line per document in it. Open the index of the topic you need:
  - [核心组件/数据库ORM](./references/核心组件/数据库ORM/README.MD): models, queries, transactions, soft delete, sharding, drivers
  - [核心组件](./references/核心组件/README.MD): configuration, logging, errors, validation, type conversion, caching, templates, i18n, commands, resources
  - [WEB服务开发](./references/WEB服务开发/README.MD): routing, middleware, request input, responses, HTTP client, session, OpenAPI
  - [微服务开发](./references/微服务开发/README.MD): gRPC, registry, load balancing, config center
  - [服务可观测性](./references/服务可观测性/README.MD): tracing, metrics
  - [开发工具](./references/开发工具/README.MD): the gf CLI
  - [组件列表](./references/组件列表/README.MD): containers, encoding, encryption, networking, files, timers, other utility packages
  - [快速开始](./references/快速开始/README.MD), [项目脚手架](./references/项目脚手架/README.MD), [框架设计](./references/框架设计/README.MD), [项目部署](./references/项目部署/README.MD): first steps, API development, project structure, deployment
- [`references/README.MD`](./references/README.MD) names the upstream revision of the documents. APIs differ between v2 minor versions, and the version in the project's `go.mod` is the one that applies: `go doc github.com/gogf/gf/v2/<package> <Symbol>` shows the API of that version.
- [`examples/README.MD`](./examples/README.MD): index of complete example projects. [practices/user-http-service](./examples/practices/user-http-service) and [practices/user-grpc-service](./examples/practices/user-grpc-service) show the recommended project structure end to end.

## Commands

```bash
gf init <name>   # new project skeleton (references/开发工具/项目创建-init.md)
gf gen dao       # dao/, model/do/, model/entity/ from the database (link in hack/config.yaml)
gf gen ctrl      # controller files and method stubs from the Req/Res structs in api/<module>/v1/
gofmt -l .       # prints nothing when formatting is clean
go build ./...
go vet ./...
go test ./...    # one package: go test ./internal/service/user/...
```

## Conventions

These are this team's decisions. Where the project's existing code does something differently, follow the project.

- Business logic goes in `internal/service/<domain>/` as a plain `Service` struct created by `New()`, as in the practice examples. The `internal/logic/` plus `gf gen service` interface-registration pattern is used only when the project already has it or the user asks for it.
- `Data()` and `Where()` take generated DO structs (`internal/model/do/`), not `g.Map`: DO fields match the table, `nil` fields are skipped, and a renamed column becomes a compile error after `gf gen dao`. A DO in `Where()` whose fields are all `nil` adds no condition: on a table with `deleted_at`, `Update()` then changes every row that is not soft-deleted and returns no error. A value that can be `nil` goes in as `Where(cols.Id, id)`, which becomes `id IS NULL` and matches no row.

  ```go
  cols := dao.User.Columns()

  data := do.User{}
  if in.Nickname != "" {
      data.Nickname = in.Nickname // unset fields stay nil and are not updated
  }
  _, err = dao.User.Ctx(ctx).Where(cols.Id, in.Id).Data(data).Update()

  // Setting a column to NULL takes a g.Map, because a DO skips nil fields.
  _, err = dao.User.Ctx(ctx).Where(cols.Id, id).Data(g.Map{cols.LastLoginAt: nil}).Update()
  ```

- Errors are created and wrapped with `gerror` (`gerror.New`, `gerror.Wrap`, `gerror.NewCode(gcode.CodeNotFound, ...)`), which keeps the stack trace and the error code that the response middleware returns as the API `code` field ([内置错误码](./references/核心组件/错误处理/错误处理-错误码特性/错误处理-内置错误码.md), [MiddlewareHandlerResponse](./references/WEB服务开发/路由管理/路由管理-中间件拦截器/中间件拦截器-内置中间件.md)).
- GoFrame components (`g.Cfg()`, `g.Log()`, `gcache`, `gconv`, `gtime`, `gclient`) are preferred over third-party libraries that do the same job, unless the project already uses one.
- Three or more related variable declarations are grouped in one `var ( ... )` block.

## Gotchas

- `gf gen dao` rewrites `internal/dao/internal/`, `internal/model/do/` and `internal/model/entity/`; `gf gen ctrl` rewrites `api/<module>/<module>.go`. Changes to these files go into their source (the schema, or the structs in `api/<module>/v1/`) followed by regeneration. When the generator cannot run (no gf CLI or no database), give the user the command instead of writing these files by hand.
- The other generated files are kept once they exist and are edited by hand: `internal/dao/<table>.go` is the place for custom DAO methods, and `gf gen ctrl` adds a stub that returns `CodeNotImplemented` for each new endpoint, to be filled in, without touching existing controller methods.
- For tables with `created_at`, `updated_at` or `deleted_at`, the ORM maintains them ([时间维护](./references/核心组件/数据库ORM/ORM链式操作/ORM链式操作-时间维护/ORM链式操作-时间维护.md)):
  - `created_at` is written on insert and `updated_at` on insert, update and save; setting them in code is redundant.
  - `Delete()` runs `UPDATE ... SET deleted_at=...`, and every query already gets the matching condition: `deleted_at IS NULL` on a datetime column, `=0` on an integer one, `=false` on a boolean one.
  - `Unscoped()` reads soft-deleted rows or deletes physically. It turns off all of this maintenance, so an insert or update through it does not set `created_at` or `updated_at`.
  - A datetime `deleted_at` column must be nullable. The column names are configurable under `database` (`createdAt`, `updatedAt`, `deletedAt`).
- Inside `dao.X.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error { ... })` the transaction travels in the closure's `ctx`: `dao.Y.Ctx(ctx)` calls with that `ctx` join it, calls with the outer `ctx` do not ([闭包操作](./references/核心组件/数据库ORM/ORM事务处理/ORM事务处理-闭包操作.md)).
- `Scan(&ptr)` with a nil pointer leaves `ptr` nil when no row matches, so "not found" is `ptr == nil`, not `sql.ErrNoRows` ([详情](./references/核心组件/数据库ORM/ORM最佳实践/查询时避免返回对象初始化及sql.ErrNoRows判断.md)).
- `v:` tags on a `Req` struct are validated before the controller runs ([校验规则](./references/核心组件/数据校验/数据校验-校验规则.md)); the same checks in the controller are dead code.

## Checking the work

- After a change, run the commands above that apply: `gf gen ctrl` after editing `api/` structs, `gf gen dao` after a schema change, then `go build`, `go vet` and the tests. For an HTTP change, start the service (`gf run main.go` or `go run main.go`) and call the endpoint with `curl`. Report the commands you ran and their output.
- If a step cannot run here (no database, no gf CLI, no network), finish the rest, then say which step was skipped, why, and the command the user should run.

## When the task does not go as planned

- If the planned approach hits an obstacle, change the approach within the scope of the task and continue. Check with the user before delivering something different from what was asked, such as another library, a different API shape or a dropped feature.
- If a request conflicts with how GoFrame behaves (for example, adding a `deleted_at IS NULL` filter the ORM already adds), explain the effect with the relevant document. If the user still wants it, do it their way.
