# acking lab


```shell
go work init services/blog services/identity services/online-judge 
```

前端环境配置与构建

三个应用分别从自己的目录加载 `.env`。首次开发时，在仓库根目录执行：

```shell
cd web
pnpm install --frozen-lockfile
cp apps/sso-login/.env.example apps/sso-login/.env
cp apps/online-judge/.env.example apps/online-judge/.env
cp apps/blog/.env.example apps/blog/.env
```

`.env` 是个人配置，不提交 Git；已有配置时不要覆盖。`.env.example` 仅作为模板，启动和构建不会自动加载它。

| 应用 | 开发命令（在 `web` 中运行） | 默认开发端口 |
| --- | --- | --- |
| 登录页 | `pnpm dev:sso` | 5173 |
| OJ | `pnpm dev:oj` | 5174 |
| 博客 | `pnpm dev:blog` | 5175 |

端口占用时 Vite 会报错，避免自动切换端口后与代理或 CORS 配置不一致。

- `VITE_API_BASE_URL` 必填，支持 `/api` 或以 `/api` 结尾的完整 HTTP(S) 地址；配置会去除首尾空白和末尾 `/`。正式部署的完整地址应使用 HTTPS。
- `DEV_API_PROXY_TARGET` 仅在开发服务器使用 `/api` 时必填，只能填写 origin，例如 `http://127.0.0.1:6656`，不能带 `/api`、查询参数或凭据。它不会注入浏览器代码。
- 示例暂时指向已有的 Identity 服务；Blog/OJ 后端接入后，修改各自 `.env` 中的目标。代理保留 `/api`，例如 `/api/health/ping` 会原样转发给后端。
- 各应用的 `src/config.ts` 是客户端环境变量的集中读取入口，并在应用启动时加载。后续统一请求层从中读取 `config.apiBaseUrl`，页面通过请求层调用后端。
- 缺少 API 地址或地址格式错误时，Vite 启动和构建会立即报错；仅在使用开发代理时校验代理目标。

验证与构建（在 `web` 中运行）：

```shell
pnpm -r type-check
pnpm build
```

构建环境可以显式覆盖 `.env`，例如：

```shell
VITE_API_BASE_URL=https://api.example.com/api pnpm --filter @acking/sso-login build
```

Vite 开发代理不属于构建产物，`vite preview` 也不提供本项目的开发代理。构建时使用 `/api`，部署环境必须提供对应反向代理；修改 `VITE_API_BASE_URL` 后需要重新构建。

各应用的 `.env.docker` 只保存共享的本地容器构建配置。目前 Compose 尚未接入 Web；后续需通过 Compose `--env-file`、`build.args` 和 Dockerfile 构建步骤显式传入其中的值，不新增 `docker` mode，也不依赖 Vite 自动加载该文件。
