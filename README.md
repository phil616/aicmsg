# aicmsg

`aicmsg` 是一个用 Go 编写的命令行工具，用于读取当前 Git 仓库的 staged diff，调用 OpenAI 兼容的大模型接口，自动生成 commit message，并可直接执行 `git commit`。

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
- 支持 OpenAI 兼容 `/v1/chat/completions` 接口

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
aicmsg -c "AICMSG_API_KEY=你的 API Key"
aicmsg -c "AICMSG_ENDPOINT=https://api.openai.com/v1"
aicmsg -c "AICMSG_MODEL=gpt-4o"
aicmsg -c "AICMSG_LANGUAGE=chinese"
```

这些命令会把配置持久写入 `$HOME/.aicmsg/.env`。之后就可以在任意 Git 仓库中使用：

```bash
aicmsg --dry-run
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
go run . --dry-run
```

当前项目中如果已经编译过，二进制文件通常位于：

```bash
./dist/aicmsg-linux-amd64
```

## 配置

如果你是通过自动安装脚本安装的，推荐直接使用 `aicmsg -c "KEY=VALUE"` 写入配置：

```bash
aicmsg -c "AICMSG_API_KEY=你的 API Key"
aicmsg -c "AICMSG_ENDPOINT=https://api.openai.com/v1"
aicmsg -c "AICMSG_MODEL=gpt-4o"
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
AICMSG_ENDPOINT=https://api.openai.com/v1
AICMSG_MODEL=gpt-4o
AICMSG_LANGUAGE=english
AICMSG_MAX_TOKENS=1024
AICMSG_MAX_CONTEXT_TOKENS=256000
AICMSG_TIMEOUT=30
```

配置项说明：

| 变量 | 必填 | 说明 |
|---|---:|---|
| `AICMSG_API_KEY` | 是 | 大模型服务商 API Key |
| `AICMSG_ENDPOINT` | 是 | OpenAI 兼容 Base URL，例如 `https://api.openai.com/v1` |
| `AICMSG_MODEL` | 是 | 模型名称，例如 `gpt-4o`、`deepseek-chat` |
| `AICMSG_LANGUAGE` | 否 | commit message 语言，默认 `english`，可设为 `chinese` |
| `AICMSG_MAX_TOKENS` | 否 | 最大输出 token 数，默认 `1024`，只控制生成的 commit message 长度 |
| `AICMSG_MAX_CONTEXT_TOKENS` | 否 | 最大输入上下文 token 数，默认 `256000`，最大 `256000`，用于支持大项目和复杂 diff |
| `AICMSG_TIMEOUT` | 否 | 请求超时时间，单位秒，默认 `30` |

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

可以使用 `-c` 或 `--config` 持久写入某个配置：

```bash
aicmsg -c "AICMSG_ENDPOINT=https://api.openai.com/v1"
aicmsg --config "AICMSG_MODEL=gpt-4o"
```

写入规则：

- 如果该配置当前来自系统环境变量，工具会拒绝写入，因为程序无法永久修改你的系统环境变量；请先删除或修改对应环境变量。
- 如果该配置已经存在于二进制所在目录的 `.env`，则更新该文件。
- 如果该配置已经存在于 `$HOME/.aicmsg/.env`，则更新该文件。
- 如果该配置还不存在，则写入 `$HOME/.aicmsg/.env`。

可以一次写入多个配置：

```bash
aicmsg \
  -c "AICMSG_ENDPOINT=https://api.openai.com/v1" \
  -c "AICMSG_MODEL=gpt-4o" \
  -c "AICMSG_LANGUAGE=chinese"
```

## 使用方法

先暂存你的变更：

```bash
git add .
```

生成 commit message，但不实际提交：

```bash
aicmsg --dry-run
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
aicmsg --yolo
```

组合使用：

```bash
aicmsg --all --short --extra "Closes #1"
```

## 命令参数

| 参数 | 说明 |
|---|---|
| `-a, --all` | 自动执行 `git add .` 后再提交 |
| `-y, --yolo` | 使用 `git commit --no-verify` 跳过 pre-commit hooks |
| `-s, --short` | 生成单行简短 commit message |
| `-e, --extra string` | 附加说明，作为 prompt 的一部分传给大模型 |
| `-c, --config KEY=VALUE` | 持久写入一个配置项，写入后退出 |
| `-d, --dry-run` | 仅打印生成结果，不实际提交 |
| `-v, --version` | 显示版本信息 |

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
- diff 过大时会按 `AICMSG_MAX_CONTEXT_TOKENS` 截断。最大可配置为 `256000`，但实际能否处理取决于你选择的模型和服务商上下文窗口。
- 大模型生成结果可能不准确，提交前应人工确认。
- `--yolo` 会跳过 pre-commit hooks，可能绕过格式化、测试或安全检查。
- `--all` 会把当前目录下所有可被 Git 追踪的变更加入暂存区，使用前请确认变更范围。

## 开发

Go 版本以 `go.mod` 为准。GitHub Actions 使用 `actions/setup-go` 的 `go-version-file: go.mod`，避免本地和 CI 使用不同的主版本。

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
