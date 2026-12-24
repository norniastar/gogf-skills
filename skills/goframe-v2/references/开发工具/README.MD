# 开发工具

分组：代码生成-gen。

- [交叉编译-build](交叉编译-build.md)：GoFrame CLI 工具提供的 gf build 命令是 go build 的强大封装，专为多平台多架构交叉编译而设计。
- [兼容修复-fix](兼容修复-fix.md)：GoFrame CLI 工具提供的 gf fix 命令用于自动修复 GoFrame 版本升级过程中的代码兼容性问题。
- [工具安装-install](工具安装-install.md)：GoFrame 框架命令行工具 gf 的安装指南，介绍预编译二进制文件下载安装与通过 go install 从源码编译安装两种方式，涵盖 macOS、Linux 与 Windows…
- [工具帮助-help](工具帮助-help.md)：GoFrame 框架命令行工具 gf 的帮助命令与全局选项完整使用指南，详细介绍通过 gf -h 查看工具顶层帮助输出的方法。
- [开发工具](开发工具.md)：GoFrame 框架提供了功能强大的 gf 命令行开发辅助工具，是框架工程生态的重要组成部分。
- [文档下载-doc](文档下载-doc.md)：GoFrame命令行工具的文档下载命令，通过gf doc将pages.goframe.org官方文档下载到本地并启动本地HTTP服务离线阅读。
- [框架升级-up](框架升级-up.md)：GoFrame CLI 工具提供的 gf up 命令从 v2.3 版本开始支持一键升级当前项目中的 GoFrame 主框架及社区组件依赖至最新版本，并可选同步升级 gf CLI 工…
- [模板解析-tpl](模板解析-tpl.md)：GoFrame CLI 工具提供的 gf tpl 命令基于框架内置的 gview 模板引擎，支持对单个模板文件或整个模板目录进行多格式变量解析与产物生成。
- [版本查看-version](版本查看-version.md)：GoFrame 框架命令行工具的版本信息查看命令使用指南，通过 gf -v 或 gf version 快速查看当前本地运行环境、项目依赖与 gf 二进制工具自身的详细版本信息。
- [环境变量-env](环境变量-env.md)：GoFrame CLI 工具提供的 gf env 命令封装了原生 go env 命令，并基于 tablewriter 将当前 Golang 环境变量格式化为对齐清晰的 ASCII …
- [编码助手-agents](编码助手-agents.md)：GoFrame CLI 工具自 v2.10.4 版本起提供 gf agents 命令，用于将 Claude Code、Cursor、Codex、Gemini CLI、Antigra…
- [自动编译-run](自动编译-run.md)：GoFrame CLI 工具提供的 gf run 命令用于以类热编译方式自动编译并运行 Go 程序。
- [资源打包-pack](资源打包-pack.md)：GoFrame 框架提供的资源打包命令工具，通过 gf pack 将项目中的任意文件或目录（如静态资源、模板文件、配置文件等）打包为二进制资源文件或 Go 源码文件，便于随可执行文…
- [镜像编译-docker](镜像编译-docker.md)：GoFrame CLI 工具提供的 gf docker 命令用于将 GoFrame 项目打包为 Docker 镜像并支持自动推送至单个或多个镜像仓库。
- [项目创建-init](项目创建-init.md)：GoFrame 框架提供的项目初始化命令工具，通过 gf init 快速创建标准化的 GoFrame 项目脚手架。

## 代码生成-gen

- [代码生成-gen](代码生成-gen/代码生成-gen.md)：GoFrame框架CLI工具的核心代码生成功能模块，从v2版本开始提供自动化代码生成能力，涵盖dao/do/entity数据模型生成、protobuf协议编译、pbentity实体…
- [协议编译-gen pb](代码生成-gen/协议编译-gen%20pb.md)：GoFrame框架的协议编译命令工具gf gen pb，基于protoc编译proto协议文件并自动生成Go接口代码与gRPC控制器文件。
- [接口规范-gen ctrl](代码生成-gen/接口规范-gen%20ctrl.md)：GoFrame框架提供的gf gen ctrl命令用于根据API接口定义自动生成接口契约、控制器代码与HTTP SDK。
- [数据表PB-gen pbentity](代码生成-gen/数据表PB-gen%20pbentity.md)：GoFrame框架提供的数据表结构至Protobuf3文件的自动转换工具gf gen pbentity，通过读取数据库表结构生成对应的proto消息定义文件。
- [数据规范-gen dao](代码生成-gen/数据规范-gen%20dao.md)：GoFrame框架的gf gen dao命令用于根据数据库表结构自动生成dao数据访问对象、do数据转化模型、entity实体数据模型及可选的table字段定义Go代码文件。
- [枚举维护-gen enums](代码生成-gen/枚举维护-gen%20enums.md)：GoFrame框架提供的枚举维护命令工具gf gen enums，通过自动分析指定源码目录生成规范化的枚举值注册Go代码文件（默认输出至internal/packed/packed…
