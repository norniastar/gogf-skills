# 服务可观测性

分组：服务监控告警、服务链路跟踪。

## 服务监控告警

- [监控告警-内置指标](服务监控告警/监控告警-内置指标.md)：详细介绍 GoFrame v2.10.6 框架内置的 Go 运行时基础监控指标开启与使用方法。
- [监控告警-同步指标](服务监控告警/监控告警-同步指标.md)：详细介绍在 GoFrame v2.10.6 框架中使用 gmetric 同步监控指标的开发实践，深入讲解 Counter、UpDownCounter（递增、递减与任意增减操作）以及…
- [监控告警-基本介绍](服务监控告警/监控告警-基本介绍.md)：全面介绍 GoFrame 框架服务监控与告警体系的基础知识，重点讲解业界可观测性标准 OpenTelemetry Metrics 的设计理念与核心组件结构，涵盖 Meter Pro…
- [监控告警-基本使用](服务监控告警/监控告警-基本使用.md)：详细介绍在 GoFrame v2.10.6 框架中使用 gmetric 组件开发业务监控指标的完整流程。
- [监控告警-异步指标](服务监控告警/监控告警-异步指标.md)：详细介绍在 GoFrame v2.10.6 框架下使用 gmetric 异步监控指标的开发方法与核心规范，系统讲解 ObservableCounter、ObservableUpDo…
- [监控告警-指标属性](服务监控告警/监控告警-指标属性.md)：详细介绍 GoFrame v2.10.6 监控告警组件中指标属性（即 Prometheus 标签）的完整使用方法，涵盖常量属性、运行时变量属性与全局属性（包括按组件名精确匹配、基于…
- [监控告警-指标暴露与上报](服务监控告警/监控告警-指标暴露与上报.md)：系统介绍 GoFrame v2.10.6 监控指标社区组件 otelmetric 的 Provider 完整配置项与多种生产导出模式。
- [监控告警-组件指标](服务监控告警/监控告警-组件指标.md)：列举 GoFrame v2.10.6 框架中已内置支持可观测性监控指标的核心组件清单，明确列出 HTTP Client（github.com/gogf/gf/v2/net/gcli…

## 服务链路跟踪

- [链路跟踪-GRPC示例](服务链路跟踪/链路跟踪-GRPC示例.md)：介绍如何在 GoFrame v2.10.6 中使用 grpcx、etcd 服务发现、MySQL ORM 与 Redis 缓存开发带分布式链路跟踪的 gRPC 微服务。
- [链路跟踪-HTTP示例-Baggage](服务链路跟踪/链路跟踪-HTTP示例/链路跟踪-HTTP示例-Baggage.md)：介绍如何在 GoFrame v2.10.6 中通过 HTTP 客户端与服务端示例实现 OpenTelemetry Baggage 跨服务数据传递与分布式链路跟踪。
- [链路跟踪-HTTP示例-数据操作](服务链路跟踪/链路跟踪-HTTP示例/链路跟踪-HTTP示例-数据操作.md)：详细介绍如何在 GoFrame v2.10.6 中实现 HTTP、MySQL ORM、Redis 缓存与 Logging 的全链路分布式跟踪。
- [链路跟踪-OTLP上报与自定义配置](服务链路跟踪/链路跟踪-OTLP上报与自定义配置.md)：系统介绍 GoFrame v2.10.6 基于 OpenTelemetry OTLP 协议的分布式链路跟踪上报与高级自定义配置。
- [链路跟踪-准备工作](服务链路跟踪/链路跟踪-准备工作.md)：介绍在 GoFrame v2.10.6 中基于 OpenTelemetry 与 Jaeger 搭建分布式链路跟踪测试环境的准备工作。
- [链路跟踪-基本示例](服务链路跟踪/链路跟踪-基本示例.md)：介绍如何在 GoFrame v2.10.6 单进程程序中使用 OpenTelemetry OTLP HTTP 上报组件实现进程内方法调用链跟踪。
- [链路跟踪-TraceID注入和获取](服务链路跟踪/链路跟踪-最佳实践/链路跟踪-TraceID注入和获取.md)：全面介绍 GoFrame v2.10.6 中 TraceID 与 SpanID 的注入和获取机制。
- [链路跟踪-背景知识](服务链路跟踪/链路跟踪-背景知识.md)：系统介绍 OpenTelemetry 分布式链路跟踪项目的演进背景与核心概念，涵盖 TracerProvider、Tracer、Span、Attributes、Events、Spa…
