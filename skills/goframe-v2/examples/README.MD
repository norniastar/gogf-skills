# GoFrame 示例索引

每个目录是一个完整、可运行的项目（含 README、配置与代码）。完整工程结构优先参考 `practices/`；集成某个中间件时打开对应目录即可。示例不附带 `go.sum`，要在本地运行时先执行 `go mod tidy`。

## balancer

- [balancer/http](balancer/http)：演示如何使用GoFrame框架结合etcd实现HTTP服务的负载均衡功能。
- [balancer/polaris](balancer/polaris)：演示如何使用GoFrame框架集成Polaris服务网格平台实现HTTP服务的负载均衡功能。

## config

- [config/apollo](config/apollo)：演示如何在GoFrame应用程序中无缝集成Apollo配置中心实现集中式配置管理。
- [config/consul](config/consul)：演示如何在GoFrame应用程序中全面集成HashiCorp Consul配置中心实现分布式配置管理。
- [config/kubecm](config/kubecm)：演示如何在GoFrame应用程序中全面集成Kubernetes ConfigMap实现云原生配置管理。
- [config/nacos](config/nacos)：演示如何在GoFrame应用程序中无缝集成阿里巴巴Nacos配置中心实现动态配置管理。
- [config/polaris](config/polaris)：演示如何在GoFrame应用程序中无缝集成腾讯云Polaris配置中心实现服务网格配置管理。

## database

- [database/encoded-pass](database/encoded-pass)：演示如何在GoFrame中实现自定义数据库驱动以处理加密的数据库密码，提升应用程序安全性。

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
- [httpserver/mcp-sse](httpserver/mcp-sse)：演示使用GoFrame和服务器发送事件(SSE)实现模型上下文协议(MCP)服务器用于实时AI模型通信。
- [httpserver/proxy](httpserver/proxy)：演示使用GoFrame实现反向代理服务器以进行请求转发和负载分发。
- [httpserver/rate-limit](httpserver/rate-limit)：演示在GoFrame HTTP服务器中实现限流功能用于API保护和流量控制。
- [httpserver/response-json-array](httpserver/response-json-array)：演示在GoFrame HTTP服务器中处理JSON数组响应用于RESTful API开发。
- [httpserver/sse](httpserver/sse)：演示使用GoFrame实现服务器发送事件(SSE)用于实时服务器到客户端流式传输。
- [httpserver/swagger-auth](httpserver/swagger-auth)：演示使用GoFrame实现带有基础认证集成的Swagger API文档用于安全的API文档访问。
- [httpserver/upload-file](httpserver/upload-file)：演示在GoFrame HTTP服务器中处理文件上传用于多部分表单数据处理。

## nosql

- [nosql/mongodb](nosql/mongodb)：演示在GoFrame中全面集成MongoDB用于基于文档的数据存储和检索。
- [nosql/redis](nosql/redis)：演示在GoFrame中全面集成Redis用于缓存、会话存储和数据持久化。

## observability

- [observability/metric/basic](observability/metric/basic)：演示在GoFrame中使用OpenTelemetry和Prometheus集成的全面基础指标类型及其用法。
- [observability/metric/callback](observability/metric/callback)：演示在GoFrame中使用OpenTelemetry和Prometheus实现基于回调的指标收集以进行异步指标更新。
- [observability/metric/dynamic_attributes](observability/metric/dynamic_attributes)：演示在GoFrame中使用OpenTelemetry和Prometheus管理动态指标属性以实现运行时属性更新。
- [observability/metric/global_attributes](observability/metric/global_attributes)：演示在GoFrame中使用OpenTelemetry和Prometheus管理全局指标属性以实现一致的指标标签。
- [observability/metric/http_client](observability/metric/http_client)：演示在GoFrame中使用OpenTelemetry和Prometheus收集全面的HTTP客户端指标以监控出站HTTP请求。
- [observability/metric/http_server](observability/metric/http_server)：演示在GoFrame中使用OpenTelemetry和Prometheus收集全面的HTTP服务器指标以监控入站HTTP请求。
- [observability/metric/meter_attributes](observability/metric/meter_attributes)：演示在GoFrame中使用OpenTelemetry和Prometheus管理仪表级属性以实现作用域指标标签。
- [observability/metric/prometheus](observability/metric/prometheus)：演示在GoFrame中不使用OpenTelemetry直接集成Prometheus指标以实现轻量级监控解决方案。
- [observability/trace/grpc-with-db](observability/trace/grpc-with-db)：演示在GoFrame中使用OpenTelemetry实现gRPC服务与数据库操作的全面分布式跟踪。
- [observability/trace/http](observability/trace/http)：演示在GoFrame中使用OpenTelemetry集成实现HTTP服务的全面分布式链路跟踪。
- [observability/trace/http-with-db](observability/trace/http-with-db)：演示在GoFrame中使用OpenTelemetry实现HTTP服务与数据库操作的全面分布式跟踪。
- [observability/trace/inprocess](observability/trace/inprocess)：演示在单进程应用中使用GoFrame和基于HTTP的OpenTelemetry导出器实现分布式跟踪以简化可观测性。
- [observability/trace/inprocess-grpc](observability/trace/inprocess-grpc)：演示在单进程应用中使用GoFrame和高性能gRPC基础的OpenTelemetry导出器实现分布式跟踪。
- [observability/trace/otlp](observability/trace/otlp)：演示在GoFrame中使用OTLP协议通过gRPC和HTTP导出器实现全面的OpenTelemetry链路跟踪数据导出方法。
- [observability/trace/processes](observability/trace/processes)：演示使用GoFrame的进程管理方式（包括gcmd和gproc）实现跨多个进程的全面分布式跟踪。
- [observability/trace/provider](observability/trace/provider)：演示在GoFrame中配置包括gRPC和HTTP导出器的全面OpenTelemetry链路跟踪provider配置和不同设置模式。

## practices

- [practices/injection](practices/injection)：演示在GoFrame框架中使用do包实现依赖注入模式的全面示例。
- [practices/mvc-demo-chat](practices/mvc-demo-chat)：基于GoFrame v2.10.0 MVC模式构建的实时聊天应用，展示WebSocket双向通信、会话管理、HTML模板渲染、昵称唯一性验证和消息限流等功能。
- [practices/quick-demo](practices/quick-demo)：基于GoFrame v2.10.0的快速入门HTTP RESTful API示例，展示用户CRUD操作、MySQL集成、OpenAPI/Swagger文档自动生成，以及标准项目结构的快速开发实践。
- [practices/user-grpc-service](practices/user-grpc-service)：演示基于gRPC的用户管理微服务，包含用户增删改查操作。
- [practices/user-http-service](practices/user-http-service)：演示基于HTTP RESTful API的用户管理服务，包含用户注册、登录、登出等功能。

## registry

- [registry/consul](registry/consul)：演示在GoFrame中全面集成HashiCorp Consul服务注册中心实现企业级服务发现和健康监控。
- [registry/etcd](registry/etcd)：演示在GoFrame中全面集成Etcd服务注册中心实现分布式服务发现和注册。
- [registry/file](registry/file)：演示在GoFrame框架中实现基于文件系统的服务注册与发现机制。
- [registry/nacos](registry/nacos)：演示在GoFrame中全面集成阿里巴巴Nacos服务注册中心实现动态服务管理和配置。
- [registry/polaris](registry/polaris)：演示在GoFrame中全面集成腾讯云Polaris服务注册中心实现服务网格和流量管理。
