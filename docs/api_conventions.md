## go-zero API 编写约定

为了便于 goctl 生成 HTTP 服务代码，这里记录 `bookeeping.api` 需要遵循的语法要点。

### 基础结构

- API 文件由 `syntax`、`info`、`type (...)`、`service` 四大部分组成，语法基于 go-zero 官方规范，结构和 Go 语言 struct 几乎一致，学习成本低且可读性强 [参考](https://go-zero.dev/docs/tutorials)。
- `info` 块建议包含 `title`、`desc`、`author` 等元信息，方便区分服务。

### 类型声明

- `type (...)` 中的每个结构体默认对应 Go struct，字段标签可使用 `json`、`form`、`path`、`body`、`header` 等，goctl 会据此生成绑定代码。
- `path:"foo"` 表示 URL Path 变量，`form:"foo"` 表示 query 参数，`json:"foo"` 表示请求体字段；支持 `optional`、`default`、`options` 等修饰 [参考](https://go-zero.dev/docs/tutorials/api/types)。

### 路由前缀

- 通过 `@server ( prefix: /api/v1 )` 声明公共前缀，避免在每条路由重复 `/api/v1`，后续只需写 `/items`、`/markets` 等短路径即可 [参考](https://go-zero.dev/docs/tutorials/api/route/prefix)。
- 如果需要版本升级，只需调整 `prefix` 即可集中管理。

### 服务分组

- `@server` 里的 `group` 字段可以把同一服务拆成多个逻辑分组，goctl 会按组名生成 handler 目录，便于 Items/Markets/Stats 等模块解耦 [参考](https://go-zero.dev/docs/tutorials/api/route/group)。
- 同一个 `service` 名称可以多次声明，每个 `@server` 区块负责自己的路由集合。

按照上述约定，`bookeeping.api` 将使用统一前缀 `/api/v1`，并按 Items、Markets、Prices、Stats、Auth 等组划分，减少重复配置并保持 handler 目录清晰。 

