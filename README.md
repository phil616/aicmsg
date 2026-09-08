# aicmsg

`aicmsg` 是一个用 Go 编写的命令行工具，用于读取当前 Git 仓库的 staged diff，调用 Anthropic Messages 兼容接口，自动生成 commit message，并可直接执行 `git commit`。

## 隐私与安全提示

使用本工具时，当前已暂存的代码变更内容会作为 prompt 的一部分，以明文形式发送给你配置的大模型服务提供商。

这意味着服务提供商可能获得以下信息：

- 你的仓库代码片段
- 文件路径、模块名、函数名、变量名
- 业务逻辑、接口定义、配置示例
- issue 编号、分支名、最近一次 commit message
- diff 中包含的密钥、token、密码或内部地址

请在使用前确认：

- 不要在包含商业机密、客户数据、私有算法或敏感配置的仓库中随意使用。
- 提交前检查 staged diff，避免把 `.env`、密钥、证书、访问令牌等内容发送给第三方。
- 优先使用可信的大模型服务商，了解其数据保留、训练使用和隐私政策。
- 如果公司或组织有代码外发限制，请先获得授权。

`aicmsg` 不会主动上传整个仓库，但会发送 `git diff --cached` 得到的已暂存变更内容。使用 `--all` 时，工具会先执行 `git add .`，这可能扩大被发送给大模型的代码范围。

## 功能特性

- 根据 staged changes 自动生成 commit message
- 默认遵循 Conventional Commits 规范
- 支持单行简短 commit message
- 支持追加自定义说明，例如 `Closes #1`
- 支持生成后确认、编辑或取消
- 支持 `git add .` 后自动提交
- 支持跳过 pre-commit hooks
- 支持 Anthropic 标准 `/v1/messages` 接口

## 安装

### 从 GitHub Release 安装

Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/phil616/aicmsg/main/scripts/install.sh | sh
```

Windows PowerShell:

```powershell
iwr https://raw.githubusercontent.com/phil616/aicmsg/main/scripts/install.ps1 -UseBasicParsing | iex
```

默认 Release 仓库为 `phil616/aicmsg`。如果你 fork 了项目，也可以通过环境变量覆盖：

```bash
curl -fsSL https://raw.githubusercontent.com/phil616/aicmsg/main/scripts/install.sh | AICMSG_REPO=your-name/aicmsg sh
```

PowerShell:

```powershell
$env:AICMSG_REPO = "your-name/aicmsg"
iwr https://raw.githubusercontent.com/phil616/aicmsg/main/scripts/install.ps1 -UseBasicParsing | iex
```

安装脚本会自动识别操作系统和 CPU 架构，下载对应的 GitHub Release 构建包，校验 `checksums.txt` 中的 SHA256，然后安装到用户 PATH 目录。

自动安装只安装 `aicmsg` 可执行文件，不会自动创建 `.env` 配置文件。安装完成后，需要先写入基础配置：

```bash
aicmsg config set api-key "你的 API Key"
aicmsg config set endpoint "https://api.anthropic.com"
aicmsg config set model "your-anthropic-model-id"
aicmsg config set language "chinese"
```

这些命令会把配置持久写入 `$HOME/.aicmsg/.env`。之后就可以在任意 Git 仓库中使用：

```bash
aicmsg generate
```

当前 Release 只发布以下四个构建包：

| 系统 | 架构 | 文件 |
|---|---|---|
| Linux | amd64 | `aicmsg-linux-amd64.tar.gz` |
| Linux | arm64 | `aicmsg-linux-arm64.tar.gz` |
| Windows | amd64 | `aicmsg-windows-amd64.zip` |
| Windows | arm64 | `aicmsg-windows-arm64.zip` |

### 从源码安装

从源码编译：

```bash
go build -o aicmsg .
```

也可以直接运行：

```bash
go run . generate
```

当前项目中如果已经编译过，二进制文件通常位于：

```bash
./dist/aicmsg-linux-amd64
```

## 配置

如果你是通过自动安装脚本安装的，推荐直接使用 `aicmsg config set KEY VALUE` 写入配置：

```bash
aicmsg config set api-key "你的 API Key"
aicmsg config set endpoint "https://api.anthropic.com"
aicmsg config set model "your-anthropic-model-id"
```

也可以手动创建 `.env` 文件。

复制配置模板：

```bash
mkdir -p ~/.aicmsg
cp .env.example ~/.aicmsg/.env
```

编辑 `~/.aicmsg/.env`：

```bash
AICMSG_API_KEY=你的 API Key
AICMSG_ENDPOINT=https://api.anthropic.com
AICMSG_MODEL=your-anthropic-model-id
AICMSG_LANGUAGE=english
AICMSG_MAX_TOKENS=1024
AICMSG_MAX_CONTEXT_TOKENS=32000
AICMSG_TIMEOUT=60
```

配置项说明：

| 变量 | 必填 | 说明 |
|---|---:|---|
| `AICMSG_API_KEY` | 是 | 大模型服务商 API Key |
| `AICMSG_ENDPOINT` | 否 | Anthropic Base URL，默认 `https://api.anthropic.com` |
| `AICMSG_MODEL` | 是 | 模型名称，例如 你所使用服务支持的 Anthropic 模型 ID |
| `AICMSG_LANGUAGE` | 否 | commit message 语言，默认 `english`，可设为 `chinese` |
| `AICMSG_MAX_TOKENS` | 否 | 最大输出 token 数，默认 `1024`，只控制生成的 commit message 长度 |
| `AICMSG_MAX_CONTEXT_TOKENS` | 否 | diff 输入预算的估算 token 数，默认 `32000`，最大 `256000`，用于支持大项目和复杂 diff |
| `AICMSG_TIMEOUT` | 否 | 请求超时时间，单位秒，默认 `60` |

配置加载优先级：

```text
系统环境变量 > aicmsg 二进制所在目录 .env > $HOME/.aicmsg/.env > 默认值
```

`aicmsg` 不会读取执行命令时所在项目目录的 `.env`。这样可以避免把项目自己的业务环境变量误当成 `aicmsg` 配置，也能降低误读敏感配置的风险。

如果要把配置文件放在二进制旁边，可以创建：

```text
/path/to/aicmsg/.env
```

其中 `/path/to/aicmsg` 是 `aicmsg` 可执行文件所在目录。

### 持久更新配置

使用 `config set` 持久写入配置，支持简短名称和完整环境变量名称：

```bash
aicmsg config set endpoint "https://api.anthropic.com"
aicmsg config set model "your-anthropic-model-id"
```

写入规则：

- 如果该配置当前来自系统环境变量，工具会拒绝写入，因为程序无法永久修改你的系统环境变量；请先删除或修改对应环境变量。
- 如果该配置已经存在于二进制所在目录的 `.env`，则更新该文件。
- 如果该配置已经存在于 `$HOME/.aicmsg/.env`，则更新该文件。
- 如果该配置还不存在，则写入 `$HOME/.aicmsg/.env`。

旧的 `-c/--config KEY=VALUE` 仍然可用并提示迁移；支持重复传入。配置错误会明确报错，不再静默忽略。配置文件通过同目录临时文件替换，避免写入中途失败导致原文件被截断。Linux 新建配置文件权限为 `0600`；Windows 使用当前用户目录的 ACL。

## 使用方法

先暂存你的变更：

```bash
git add .
```

生成 commit message，但不实际提交：

```bash
aicmsg generate
```

生成并进入确认流程：

```bash
aicmsg
```

自动执行 `git add .` 后再生成并提交：

```bash
aicmsg --all
```

生成单行简短 commit message：

```bash
aicmsg --short
```

附加说明传给大模型：

```bash
aicmsg --extra "Closes #1"
```

跳过 pre-commit hooks：

```bash
aicmsg commit --no-verify
```

组合使用：

```bash
aicmsg --all --short --extra "Closes #1"
```

## 命令参数

| 命令 / 参数 | 说明 |
|---|---|
| `aicmsg generate` | 仅输出消息到 stdout，进度信息写入 stderr，适合管道 |
| `aicmsg commit` | 生成、确认或编辑后提交；裸命令 `aicmsg` 保留此行为 |
| `aicmsg config set KEY VALUE` | 写入配置，例如 `config set language chinese` |
| `aicmsg version` / `--version` | 显示版本 |
| `--all` / `-a` | 先执行 `git add .`，范围为当前目录及子目录 |
| `--short` / `-s` | 单行消息 |
| `--extra` / `-e` | 附加模型指令 |
| `--yes` | 显式跳过提交确认，用于脚本和 CI |
| `--no-verify` | 跳过 Git pre-commit 和 commit-msg hooks |
| `--dry-run` / `-d` | 保留旧的仅生成方式 |
| `--config` / `-c` | 保留旧配置写入方式，推荐 `config set` |
| `--yolo` / `-y` | 保留旧的跳过 hooks 语义，推荐 `--no-verify` |
| `-v` | 保留版本含义，推荐 `version` / `--version` |

`--yes` 与 `--no-verify` 各自独立；旧的 `-y` 不会被重新解释为自动确认。无交互终端时，提交必须显式传入 `--yes`，否则在请求模型和暂存前报错。

```bash
aicmsg generate --short
aicmsg commit --all --extra "Closes #1"
aicmsg commit --yes
aicmsg commit --yes --no-verify
```

### 从旧版本迁移

原有 OpenAI 服务地址和模型不会自动转换。请将 endpoint、API Key、model 更新为支持 Anthropic Messages 的服务配置：

```bash
aicmsg config set endpoint https://api.anthropic.com
aicmsg config set api-key "你的 Anthropic API Key"
aicmsg config set model "服务支持的模型 ID"
```

endpoint 支持主机地址、以 `/v1` 结尾的 Base URL，或完整 `/v1/messages` 地址，也支持网关路径前缀。旧 `/chat/completions` 地址会明确报错。

请求遵循 [Anthropic Messages 文档](https://platform.claude.com/docs/en/api/messages/create)：使用 `x-api-key`、`anthropic-version: 2023-06-01`，顶层 `system`，必填 `max_tokens`，以及 user/assistant messages。响应读取 `content` 中的 text blocks；空内容、错误 JSON、输出截断或不支持的停止原因均报错，避免提交不完整消息。

### 错误日志

错误以非零退出码结束，在 stderr 显示时间、错误详情和日志路径；API 错误包括 HTTP 状态、错误类型、服务端消息和 `request-id`。同一份脱敏信息写入：

- Linux：`~/.aicmsg/logs/error-*.log`
- Windows：`%USERPROFILE%\.aicmsg\logs\error-*.log`

每次错误使用独立文件，避免并发写入互相覆盖。日志不会记录请求头、完整请求体或 diff；已加载 API Key 和常见密钥格式会脱敏。非 JSON 服务端错误只报告格式和状态，不倾倒 HTML。日志写入失败仍显示原错误并说明保存失败。日志不会自动清理，可按需删除旧文件。

示例（模拟认证错误）：

```text
2026-09-08T00:00:00Z ERROR Anthropic attempt 1/3: HTTP 401, request-id=req-example: authentication_error: invalid x-api-key
Error log: /home/user/.aicmsg/logs/error-20260908T000000-example.log
```

网络错误、408、409、429 和 5xx 最多尝试 3 次，采用退避并尊重 `Retry-After`（等待上限 60 秒）。`AICMSG_TIMEOUT` 是每次请求超时，范围 1–3600 秒；Ctrl+C 可以取消请求和重试等待。认证、参数和响应格式错误不会盲目重试。

## 工作流程

```text
加载配置
检查当前目录是否为 Git 仓库
可选执行 git add .
读取 git diff --cached
构建 prompt
调用大模型接口
展示生成的 commit message
确认、编辑或取消
执行 git commit
```

## 注意事项

- 工具只读取 staged diff；如果没有暂存变更，会提示先执行 `git add` 或使用 `--all`。
- diff 过大时会按 `AICMSG_MAX_CONTEXT_TOKENS × 4` 字节预算截断，并在终端提示，保留有效 UTF-8。此值是 diff 的粗略估算，不是模型精确分词，也不包含系统提示及附加说明。最大可配置为 `256000`，但实际能否处理取决于你选择的模型和服务商上下文窗口。
- 大模型生成结果可能不准确，提交前应人工确认。
- 暂存区有未解决冲突会报错；生成或审核期间暂存区发生变化时会中止提交，要求重新生成。
- `--no-verify`（旧名 `--yolo`）会跳过 pre-commit hooks，可能绕过格式化、测试或安全检查。
- `--all` 会把当前目录下所有可被 Git 追踪的变更加入暂存区，使用前请确认变更范围。

## 开发

Go 版本以 `go.mod` 为准。GitHub Actions 使用 `actions/setup-go` 的 `go-version-file: go.mod`，避免本地和 CI 使用不同的主版本。

PR 和 push 会在 GitHub Actions 的 Windows / Linux 环境运行测试；发布流程也需两平台测试通过。

运行测试：

```bash
go test ./...
```

编译：

```bash
go build -o dist/aicmsg-linux-amd64 .
```

## GitHub 与供应链安全

本仓库包含以下 GitHub 配置：

- CodeQL 工作流：`.github/workflows/codeql.yml`
- tag 自动发布工作流：`.github/workflows/release.yml`
- Dependabot 配置：`.github/dependabot.yml`
- Git 忽略规则：`.gitignore`
- Git LFS 说明：`docs/GIT_LFS.md`
- 安全说明：`SECURITY.md`
- MIT License：`LICENSE`

发布方式：

```bash
git tag v0.1.0
git push origin v0.1.0
```

推送 `v*` tag 后，GitHub Actions 会：

- 使用 `go.mod` 指定的 Go 版本运行测试
- 交叉编译 Linux/Windows 的 amd64/arm64 四个包
- 为所有发布包生成 `checksums.txt`
- 创建 GitHub Release 并上传构建产物
- 生成 GitHub Artifact Attestation，提供构建来源证明

可信构建机制：

- GitHub Actions 权限使用最小化配置
- Release 工作流启用 `id-token: write` 和 `attestations: write`
- 关键 GitHub Actions 固定到 commit SHA，而不是只使用可变 tag
- `go mod verify` 校验模块缓存
- Dependabot 定期检查 Go 依赖和 GitHub Actions 更新
- CodeQL 定期扫描 Go 代码
- 安装脚本下载后校验 SHA256

发布包来自 GitHub Actions 自动构建，不建议手工上传或提交本地 `dist/` 产物。
