# Lucky Project 后端启动指南

服务依赖 MySQL 和 Redis。启动时依次加载配置、初始化日志、连接 MySQL 并创建缺失的表、检查 Redis，全部成功后才启动 Gin。以下命令均在仓库根目录执行。

## Docker Compose 快速启动

安装 Docker 和 Compose v2，首次运行时创建本地环境文件。

```bash
cp .env.example .env
# 将 MYSQL_ROOT_PASSWORD 和 MYSQL_PASSWORD 改为不同的强密码
make docker-up
docker compose ps
docker compose logs -f app
```

也可直接运行 `docker compose up -d --build`。Compose 会读取 `.env`，等待 MySQL 8 和 Redis 7 健康后启动应用。应用通过服务名 `mysql` 和 `redis` 连接，数据库端口仅在容器网络内使用。`SERVER_PORT` 控制宿主机端口，容器内固定监听 8080。

数据库、Redis、制品（`/data`）和日志（`/app/logs`）分别使用命名卷。镜像不包含仓库内的模型或上传文件。`make docker-down` 停止服务并保留卷。MySQL 首次初始化后，修改环境变量不会自动更改已有数据库用户的密码。

## 本地快速启动

安装符合 `go.mod` 的 Go 版本，启动 MySQL 和 Redis。预先创建数据库（默认 `luckydb`），为应用账号授予所需的建表和读写权限。首次运行时复制配置模板。

```bash
cp config/config.example.yaml config/config.yaml
# 编辑 config/config.yaml，填写 MySQL 和 Redis 连接信息
make run
```

也可运行 `go run -p 2 .`。本地进程只读取 YAML 和进程环境变量。若使用环境变量，可复制 `.env.example` 为 `.env`，编辑后由启动环境导出所需变量。应用不会自动加载 `.env`。请勿提交密码、令牌或私钥。

默认启动日志为 `服务已启动，监听端口 8080...`。确认服务开始响应后再访问业务接口。

```bash
curl -fsS http://localhost:8080/health
curl -fsS "http://localhost:8080/v1/models?page=1&page_size=1"
```

公开的 `GET /health` 返回 HTTP 200 和 `{"status":"ok"}`，仅检查进程存活，不查询数据库。模型列表可验证 MySQL 查询。`./test_api.sh` 会创建记录，仅在测试环境运行。

## 配置优先级和环境变量

`LUCKEY_CONFIG_PATH` 选择 YAML 文件，默认 `config/config.yaml`。文件不存在时会记录提示并使用默认值和环境变量。文件不可读、YAML 格式错误或环境变量端口无效时启动失败。

下表中的变量均支持 `LUCKEY_` 前缀，例如 `LUCKEY_DB_HOST`、`LUCKEY_SERVER_PORT`、`LUCKEY_STORAGE_ROOT`。带前缀的变量优先，其次是无前缀变量、YAML、程序默认值。同级别按表内别名顺序选择。Compose 仅向容器传入 [docker-compose.yml](docker-compose.yml) 中列出的设置。

| YAML 字段 | 环境变量 | 默认值或用途 |
| --- | --- | --- |
| server.port | SERVER_PORT / PORT | 8080 |
| db.driver | DB_DRIVER | mysql |
| db.host / db.port | DB_HOST / MYSQL_HOST，DB_PORT / MYSQL_PORT | 127.0.0.1，3306 |
| db.user / db.password | DB_USER / MYSQL_USER，DB_PASSWORD / MYSQL_PASSWORD | lucky，空密码 |
| db.dbname | DB_NAME / DB_DATABASE / MYSQL_DATABASE / MYSQL_DB | luckydb |
| redis.host / redis.port | REDIS_HOST，REDIS_PORT | 127.0.0.1，6379 |
| redis.password / redis.db | REDIS_PASSWORD，REDIS_DB | 空密码，0 |
| storage.root | STORAGE_ROOT | 启动工作目录 `.` |
| storage.baidu_root / storage.other_local_root | STORAGE_BAIDU_ROOT，STORAGE_OTHER_LOCAL_ROOT | 均为 `/project/luckyProject` |
| cors.allowed_origins | CORS_ALLOWED_ORIGINS | YAML 数组，环境变量用英文逗号分隔 |
| ssh.known_hosts | SSH_KNOWN_HOSTS | `~/.ssh/known_hosts` |
| ssh.insecure_ignore_host_key | SSH_INSECURE_IGNORE_HOST_KEY | false |
| baidu_pan.access_token / baidu_pan.is_svip | BAIDU_ACCESS_TOKEN，BAIDU_IS_SVIP | 空令牌，false |
| baidu_pan.log_path / log.path | BAIDU_LOG_PATH，LOG_PATH | logs/baiduPanSDK.log，logs/server.log |

本地存储根目录在启动时相对工作目录解析为绝对路径。三个存储目标均在各自根目录下使用 `weights/` 和 `datasets/`。确保应用用户有写入权限。

默认跨域策略允许 HTTP 和 HTTPS 的 localhost、127.0.0.1 任意端口。配置后仅精确匹配指定来源，例如 `CORS_ALLOWED_ORIGINS=https://app.example.org,https://admin.example.org`。使用 `*` 时允许所有来源并关闭跨域凭据。

SSH 传输默认验证主机密钥。先通过可信渠道核对服务器指纹，将对应记录放入 known_hosts。文件缺失、主机未知或密钥不匹配时连接失败。容器中可将可信文件只读挂载到 `/home/lucky/.ssh/known_hosts`，或将 `SSH_KNOWN_HOSTS` 指向容器内可读的挂载路径。仅在隔离调试环境中临时设置 `SSH_INSECURE_IGNORE_HOST_KEY=true`，这会跳过验证并记录警告。

## 测试与排查

```bash
make vet
make test
# 使用独立的测试数据库、Redis 和临时制品目录
LUCKEY_RUN_INTEGRATION_TESTS=1 LUCKEY_STORAGE_ROOT="$(mktemp -d)" go test -p 2 -count=1 -timeout 90s -v ./...
```

默认运行纯单元测试。DAO 和 handler/v1 集成测试会写入数据，只有显式启用后才运行。配置或依赖初始化失败时会输出 SKIP 并以 0 退出。用 `-v` 查看跳过原因。

- 初始化失败时检查 MySQL 库名、权限和 Redis 密码、端口、数据库编号。容器部署可用 `docker compose ps` 查看各服务健康状态。
- 端口占用时调整 `SERVER_PORT`。请求返回 404 时检查业务路径的 `/v1` 前缀，健康检查使用根路径 `/health`。
- 现有业务接口未启用认证。请限制网络访问范围，避免直接暴露给公网。
