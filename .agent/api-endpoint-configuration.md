# 后端端点与代理配置规范

本规范适用于 Web、小程序、后端接口地址、客户端请求层及部署代理配置相关改动。

## 通用约定

- 后端端点必须通过环境配置提供，禁止在页面、组件或业务逻辑中硬编码主机名、端口或完整 API URL。
- 环境配置默认采用 `.env`、`.env.example` 和 `.env.docker` 三种文件，不强制额外维护 `development`、`staging`、`production` 对应的环境文件；确有独立环境需求时再扩展。
- 两个客户端统一使用 `API_BASE_URL` 表示后端 API 基础地址；在具体工具要求前缀时，可以使用工具对应的名称，例如 Web 端的 `VITE_API_BASE_URL`。
- `API_BASE_URL` 应包含统一的 API 前缀，例如 `https://api.example.com/api`，并且末尾不带 `/`。
- 配置模块必须在应用启动或构建阶段校验必填值，并规范化末尾的 `/`；缺少配置时应立即报错，不得静默回退到生产地址或其他隐式默认值。
- 页面和业务模块只能调用统一请求层，不得自行读取环境变量或拼接后端主机地址。

## 环境配置文件

| 文件 | 用途 | Git 提交规则 |
| --- | --- | --- |
| `.env` | 开发者个人的本地实际配置。 | 忽略，不提交。 |
| `.env.example` | 完整字段说明、默认值和安全占位值。 | 提交。 |
| `.env.docker` | 团队共享的本地 Docker Compose 启动测试配置。 | 提交。 |

- 配置文件位置以对应应用、服务或 Compose 项目的实际加载路径为准；共享文件时必须显式配置加载路径。
- `.env.example` 应覆盖实际使用的全部配置字段：必填项启用并填写安全占位值，选填项先注释并说明默认值或用途。
- `.env.example` 仅作为模板，不应被启动或构建脚本自动作为实际配置加载。
- `.env.docker` 应提供可复现的本地测试地址、端口、数据库名和公开测试账号密码，便于克隆仓库后启动联调。
- 三种文件的用途与工具的运行 mode 分开管理；不因存在 `.env.docker` 就要求增加名为 `docker` 的 Vite mode。

## Web 端

- Web 端使用 Vite 的构建时配置注入，客户端可见的变量命名为 `VITE_API_BASE_URL`。
- 本地开发使用 `.env`；Docker Compose 测试所需的前端构建变量应由构建流程显式注入，不依赖文件名自动生效。
- 只有集中式配置模块可以读取 `import.meta.env`；其余代码从该配置模块获取值。
- 业务请求使用相对于 `API_BASE_URL` 的路径，例如 `/health/ping`。
- 开发环境可以将 `VITE_API_BASE_URL` 设置为 `/api`，并通过 Vite `server.proxy` 转发到本地后端。
- Vite 开发代理目标使用仅供构建工具读取的变量，例如 `DEV_API_PROXY_TARGET`，不要添加 `VITE_` 前缀，以免无意暴露到客户端代码。
- `server.proxy` 只在 Vite 开发服务器运行时生效。不得假设 `vite build` 生成的静态文件具有代理能力。
- 生产环境可以在构建时将 `VITE_API_BASE_URL` 注入为完整 HTTPS 地址；也可以保持 `/api`，但此时必须由 Nginx、Ingress、Caddy 或 API Gateway 提供生产反向代理。
- 修改任何构建时注入的值后，必须重新构建并发布 Web 产物。

## 本地 Docker Compose 测试

- Compose 文件或启动脚本必须明确如何加载 `.env.docker`，并记录运行命令和路径。
- `docker compose --env-file` 为 Compose 文件中的 `${VAR}` 等变量替换提供值，不会自动将全部变量放入容器。
- 服务运行时需要的变量通过 Compose 的 `environment` 或 `env_file` 显式传入；`env_file` 的相对路径以 Compose 文件位置为准。
- Web 端需要的 `VITE_*` 值应在镜像构建时通过 Compose `build.args` 和 Dockerfile 的构建步骤传入 Vite；仅在静态文件容器启动时设置环境变量不会修改已经构建的 JavaScript。
- 本地测试可使用 HTTP 或同源 `/api`；使用 `/api` 时必须配置对应代理。容器间连接使用服务可达的地址，浏览器访问使用宿主机可达的地址，两者不得混淆。

## 小程序端

- 小程序必须通过集中式配置模块暴露 `apiBaseUrl`，页面和组件不得保存或拼接完整后端地址。
- 不同环境的地址应由构建脚本选择、生成或替换，不得依赖开发者发布前手工修改业务源码。
- 所有网络请求必须经过统一的 `request` 封装，由请求层负责基础地址拼接、超时、认证信息、错误转换和 Request ID 记录。
- 正式版及体验版端点必须使用 HTTPS，并配置为微信公众平台合法 request 域名。
- 真机联调不得使用 `localhost` 或 `127.0.0.1` 指向开发电脑；应使用真机可访问的局域网地址或测试环境域名。
- 修改构建时注入的小程序端点后，必须重新构建并上传对应版本。

## 配置与安全

- `VITE_*` 变量以及编译进小程序的配置均属于公开信息，禁止存放密码、数据库凭据、API Secret、签名密钥、长期 Token 等敏感信息。
- 仓库允许提交 `.env.example` 和用于共享本地 Compose 测试的 `.env.docker`；后者中的账号密码必须是可公开的本地测试值。
- `.env`、`*.local` 及其他包含个人或真实部署凭据的环境文件不得提交 Git；忽略规则应保留 `.env.example` 和 `.env.docker` 的可提交性。
- `.env.docker` 不得包含真实部署凭据、私人账号、云服务密钥、签名私钥或长期 Token。真实部署配置由 CI/CD、部署平台或受控构建环境注入，无需为此强制增加仓库内的环境文件。
- 日志和错误信息不得输出完整配置对象、认证令牌或其他敏感值。

## 验证要求

- 修改 Web 配置后，至少运行 Web 类型检查；涉及构建逻辑时还应按实际使用的构建配置执行构建验证，不要求额外创建多套 mode。
- 修改配置字段后，同步核对 `.env.example`；若影响本地 Compose 测试，同时更新 `.env.docker` 和实际加载方式。
- 修改 Compose 或其环境文件后，使用实际的文件路径和 `--env-file` 参数（如使用）运行 `docker compose config`，确认变量替换和服务配置有效；检查输出时避免暴露真实凭据。
- 修改小程序配置后，至少执行 TypeScript 检查或使用微信开发者工具完成编译验证。
- 修改代理规则时，应验证健康检查路径能够通过目标环境访问，并确认请求路径中的 `/api` 没有被重复添加或意外移除。

## 参考

- [Docker Compose 变量替换与环境文件](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/)
- [Docker Compose 容器环境变量注入](https://docs.docker.com/compose/how-tos/environment-variables/set-environment-variables/)
