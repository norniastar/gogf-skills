# GoFrame 示例索引

来源：gogf/examples d7cd2ace68f6（2026-12-18）。

每个目录是一个完整、可运行的项目（含 README、配置与代码）。完整工程结构优先参考 `practices/`；集成某个中间件时打开对应目录即可。示例不附带 `go.sum`，要在本地运行时先执行 `go mod tidy`。

## balancer

- [balancer/http](balancer/http)：演示如何使用GoFrame框架结合etcd实现HTTP服务的负载均衡功能。
- [balancer/polaris](balancer/polaris)：演示如何使用GoFrame框架集成Polaris服务网格平台实现HTTP服务的负载均衡功能。

## config

- [config/apollo](config/apollo)：演示如何在GoFrame应用程序中无缝集成Apollo配置中心实现集中式配置管理。
- [config/consul](config/consul)：演示如何在GoFrame应用程序中全面集成HashiCorp Consul配置中心实现分布式配置管理。
- [config/kubecm](config/kubecm)：演示如何在GoFrame应用程序中全面集成Kubernetes ConfigMap实现云原生配置管理。
- [config/loader](config/loader)：演示 GoFrame v2.10.0+ 新增的泛型配置加载器 gcfg.Loader[T] 与 v2.10.1+ 标准优先级读取方法 Config.GetEffective 的完整可运行示例。
- [config/nacos](config/nacos)：演示如何在GoFrame应用程序中无缝集成阿里巴巴Nacos配置中心实现动态配置管理。
- [config/polaris](config/polaris)：演示如何在GoFrame应用程序中无缝集成腾讯云Polaris配置中心实现服务网格配置管理。

## database

- [database/encoded-pass](database/encoded-pass)：演示如何在GoFrame中实现自定义数据库驱动以处理加密的数据库密码，提升应用程序安全性。
- [database/sharding-and-tx](database/sharding-and-tx)：演示如何在 GoFrame v2.10.6 中使用数据库 ORM 高级特性，涵盖基于 Model.Sharding、ShardingConfig、DefaultShardingRule 与自定义 ShardingRule…

## grpc

- [grpc/balancer](grpc/balancer)：演示在GoFrame中实现全面的gRPC负载均衡以构建弹性分布式系统。
- [grpc/basic](grpc/basic)：演示GoFrame应用程序中gRPC的基础实现，涵盖协议缓冲区定义、服务创建和客户端-服务器通信。
- [grpc/ctx](grpc/ctx)：演示在GoFrame的gRPC服务中进行高级上下文和元数据管理，用于请求跟踪和数据传播。
- [grpc/rawgrpc](grpc/rawgrpc)：演示在GoFrame中不使用框架抽象层直接实现原生gRPC，提供最大的控制力和灵活性。
- [grpc/resolver](grpc/resolver)：演示在GoFrame中实现gRPC服务解析器并集成etcd以实现动态服务发现和解析。

## httpserver

- [httpserver/basic-auth](httpserver/basic-auth)：演示在GoFrame中实现HTTP基础认证，用于简单的凭据基础访问控制。
- [httpserver/jwt](httpserver/jwt)：演示在GoFrame HTTP服务器中实现全面的JWT(JSON Web Token)认证，用于安全的API访问控制。
- [httpserver/mcp-http](httpserver/mcp-http)：演示使用GoFrame和HTTP流式传输实现模型上下文协议(MCP)服务器用于AI模型集成。
- [httpserver/mcp-sse](httpserver/mcp-sse)：演示使用 GoFrame 的 ghttp 服务器和 mark3labs/mcp-go SDK，通过 Server-Sent Events（SSE）传输协议实现模型上下文协议（MCP）服务器。
- [httpserver/proxy](httpserver/proxy)：演示使用GoFrame实现反向代理服务器以进行请求转发和负载分发。
- [httpserver/rate-limit](httpserver/rate-limit)：演示在 GoFrame HTTP 服务器中使用 golang.org/x/time/rate 令牌桶算法实现单机全局访问限流中间件。
- [httpserver/request-json-array](httpserver/request-json-array)：演示在 GoFrame v2.10.4 及以上版本（基于 v2.10.6 验证）的 HTTP Server 规范路由中，使用结构体字段标签 body:"*" 直接接收顶层 JSON 数组请求体。
- [httpserver/response-json-array](httpserver/response-json-array)：演示在GoFrame HTTP服务器中处理JSON数组响应用于RESTful API开发。
- [httpserver/sdk-httpclient](httpserver/sdk-httpclient)：演示在 GoFrame v2.10.6 中使用官方扩展子模块 contrib/sdk/httpclient/v2 配合 gf gen ctrl -k 自动生成强类型 HTTP 客户端 SDK 的完整实践。
- [httpserver/sse](httpserver/sse)：演示使用GoFrame实现服务器发送事件(SSE)用于实时服务器到客户端流式传输。
- [httpserver/swagger-auth](httpserver/swagger-auth)：演示使用GoFrame实现带有基础认证集成的Swagger API文档用于安全的API文档访问。
- [httpserver/upload-file](httpserver/upload-file)：演示在GoFrame HTTP服务器中处理文件上传用于多部分表单数据处理。

## nosql

- [nosql/mongodb](nosql/mongodb)：演示在GoFrame中全面集成MongoDB用于基于文档的数据存储和检索。
- [nosql/redis](nosql/redis)：演示在 GoFrame 应用中结合配置组件 g.Cfg() 与第三方客户端 github.com/redis/go-redis/v9 连接并操作 Redis。

## observability

- [observability/metric/basic](observability/metric/basic)：演示在GoFrame中使用OpenTelemetry和Prometheus集成的全面基础指标类型及其用法。
- [observability/metric/callback](observability/metric/callback)：演示在GoFrame中使用OpenTelemetry和Prometheus实现基于回调的指标收集以进行异步指标更新。
- [observability/metric/dynamic_attributes](observability/metric/dynamic_attributes)：演示在GoFrame中使用OpenTelemetry和Prometheus管理动态指标属性以实现运行时属性更新。
- [observability/metric/global_attributes](observability/metric/global_attributes)：演示在GoFrame中使用OpenTelemetry和Prometheus管理全局指标属性以实现一致的指标标签。
- [observability/metric/http_client](observability/metric/http_client)：演示在GoFrame中使用OpenTelemetry和Prometheus收集全面的HTTP客户端指标以监控出站HTTP请求。
- [observability/metric/http_server](observability/metric/http_server)：演示在GoFrame中使用OpenTelemetry和Prometheus收集全面的HTTP服务器指标以监控入站HTTP请求。
- [observability/metric/meter_attributes](observability/metric/meter_attributes)：演示在GoFrame中使用OpenTelemetry和Prometheus管理仪表级属性以实现作用域指标标签。
- [observability/metric/prometheus](observability/metric/prometheus)：演示在GoFrame中不使用OpenTelemetry直接集成Prometheus指标以实现轻量级监控解决方案。
- [observability/slog](observability/slog)：演示 GoFrame v2.10.5 新增的标准库 log/slog 桥接处理器 glog.NewSlogHandler 与 glog.SlogHandler 的完整可运行示例。
- [observability/trace/grpc-with-db](observability/trace/grpc-with-db)：演示在GoFrame中使用OpenTelemetry实现gRPC服务与数据库操作的全面分布式跟踪。
- [observability/trace/http](observability/trace/http)：演示在GoFrame中使用OpenTelemetry集成实现HTTP服务的全面分布式链路跟踪。
- [observability/trace/http-with-db](observability/trace/http-with-db)：演示在 GoFrame 中使用 OpenTelemetry（otlphttp）实现 HTTP 服务与 MySQL、Redis 数据库操作的端到端分布式链路跟踪。
- [observability/trace/inprocess](observability/trace/inprocess)：演示在单进程应用中使用 GoFrame v2.10.6 和基于 OTLP HTTP 协议的 OpenTelemetry 导出器（otlphttp）实现分布式链路跟踪。
- [observability/trace/inprocess-grpc](observability/trace/inprocess-grpc)：演示在单进程应用中使用GoFrame和高性能gRPC基础的OpenTelemetry导出器实现分布式跟踪。
- [observability/trace/otlp](observability/trace/otlp)：演示在GoFrame中使用OTLP协议通过gRPC和HTTP导出器实现全面的OpenTelemetry链路跟踪数据导出方法。
- [observability/trace/processes](observability/trace/processes)：演示使用GoFrame的进程管理方式（包括gcmd和gproc）实现跨多个进程的全面分布式跟踪。
- [observability/trace/provider](observability/trace/provider)：演示在GoFrame中配置包括gRPC和HTTP导出器的全面OpenTelemetry链路跟踪provider配置和不同设置模式。

## practices

- [practices/injection](practices/injection)：演示在GoFrame框架中使用do包实现依赖注入模式的全面示例。
- [practices/mvc-demo-chat](practices/mvc-demo-chat)：基于 GoFrame v2.10.6 MVC 模式构建的实时聊天室全栈示例应用，全面演示使用 gorilla/websocket 升级 WebSocket 双向实时通信、通过泛型并发安全容器 gmap.KVMap 管理在…
- [practices/quick-demo](practices/quick-demo)：基于 GoFrame v2.10.6 的快速入门 HTTP RESTful API 工程实践示例，全面展示标准项目目录结构、规范路由与 g.Meta 标签接口定义、用户增删改查完整业务接口、MySQL 数据库集成与 DA…
- [practices/user-grpc-service](practices/user-grpc-service)：演示基于 GoFrame v2.10.6 与 grpcx 组件构建的完整用户管理 gRPC 微服务工程实践，全面涵盖 Protocol Buffers 接口协议定义、按依赖顺序执行 pbentity 与 pb 代码生成、…
- [practices/user-http-service](practices/user-http-service)：演示基于 GoFrame 与 HTTP RESTful API 构建的完整用户管理服务实践，涵盖用户注册、登录、登出、资料查询、账号与昵称可用性检查等功能。

## registry

- [registry/consul](registry/consul)：演示在GoFrame中全面集成HashiCorp Consul服务注册中心实现企业级服务发现和健康监控。
- [registry/etcd](registry/etcd)：演示在GoFrame中全面集成Etcd服务注册中心实现分布式服务发现和注册。
- [registry/file](registry/file)：演示在GoFrame框架中实现基于文件系统的服务注册与发现机制。
- [registry/nacos](registry/nacos)：演示在GoFrame中全面集成阿里巴巴Nacos服务注册中心实现动态服务管理和配置。
- [registry/polaris](registry/polaris)：演示在GoFrame中全面集成腾讯云Polaris服务注册中心实现服务网格和流量管理。
- [registry/zookeeper](registry/zookeeper)：演示在 GoFrame v2.10.6 中集成 Apache ZooKeeper 服务注册中心实现分布式服务注册与发现。
