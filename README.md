# fuck_baidunetdisk

Windows、macOS、Linux 下用于百度网盘客户端的本地提速工具。程序只接管 `pan.baidu.com`，重写客户端获取提速券与消费提速券的响应，让客户端按指定时长进入提速状态。

> 本项目为私有仓库，仅供作者个人学习、研究与技术交流使用。使用前请阅读文末的免责声明。

## 功能特性

- 支持 Windows、macOS、Linux，GitHub Actions 自动构建七个平台/架构产物。
- 只接管 `pan.baidu.com`，其他流量不做中间人解密。
- 自动生成本地 CA，并安装到系统或当前用户的证书信任区。
- 自动查找百度网盘客户端并重启；退出时恢复系统配置。
- Windows 找不到客户端时会提示手动输入路径，或由用户自行启动客户端，不会直接退出。
- 支持运行时输入新的提速秒数，在下一张提速券生效。
- 支持 `-restore` 手动恢复代理、hosts 与客户端状态。

## 平台差异

| 项目 | Windows | macOS / Linux |
| --- | --- | --- |
| 接管方式 | 客户端代理指向本地随机端口 | 修改 `/etc/hosts`，本地监听 80/443 |
| 权限 | 当前用户 | 需要 `sudo` / root |
| CA 信任 | 当前用户 `Root` 证书存储区 | macOS 系统钥匙串 / Linux 系统 CA |
| 客户端代理 | 自动写入 `ProxySetting.ini` | 需要手动设置为“不使用代理” |
| 客户端查找 | 自动搜索 + 手动输入路径 | macOS `/Applications`；Linux `/opt/baidunetdisk` |
| 退出恢复 | 恢复代理配置 | 恢复 `/etc/hosts` 并重启客户端 |

## 工作原理

1. 程序读取或生成本地 CA。
2. 客户端访问 `pan.baidu.com` 时由本地服务接管。
3. 重写以下响应：
   - 提速引导接口：注入可用的提速券信息。
   - 提速券消费接口：返回指定时长的提速结果。
4. 退出时关闭本地服务并恢复系统配置。

Windows 通过客户端代理接入本地随机端口；macOS/Linux 通过 `/etc/hosts` 把 `pan.baidu.com` 指向本机，并在 80/443 端口接管请求。

## 系统要求

- Windows 10 / Windows 11，64 位或 32 位系统。
- macOS，百度网盘 App 位于 `/Applications` 或 `~/Applications`。
- Linux，百度网盘客户端位于 `/opt/baidunetdisk/baidunetdisk`。
- macOS/Linux 需要 `sudo`，并确保 80、443 端口未被占用。
- 从源码构建需要 Go 1.26 或更高版本。

## 快速开始

### Windows

1. 从 **Releases** 下载 `fuck_baidunetdisk-windows-*.exe`。
2. 确认百度网盘客户端已安装并已登录。
3. 双击运行，输入提速时长（秒），直接回车使用默认的 600 秒。
4. 程序会自动搜索客户端。如果找不到，会提示输入安装目录或 `BaiduNetdisk.exe` 路径，也可以选择自己启动百度网盘。
5. 首次运行会弹出证书安装确认，请选择“是”以信任本地 CA。
6. 自动模式下程序会重启百度网盘；手动模式下请自行启动。如果客户端已经在运行，请完全退出后重新打开。
7. 在客户端中点击提速入口并使用提速券。结束后在控制台按回车停止，程序会恢复代理配置。

### macOS

```bash
chmod +x fuck_baidunetdisk-darwin-arm64
sudo ./fuck_baidunetdisk-darwin-arm64
```

Apple Silicon 使用 `darwin-arm64`，Intel Mac 使用 `darwin-amd64`。如果被 Gatekeeper 拦截，请在“系统设置 → 隐私与安全性”中允许运行。

启动后请确认百度网盘设置中的代理为“不使用代理”。结束后按回车或 `Ctrl+C`，程序会恢复 `/etc/hosts` 并重启客户端。

### Linux

```bash
chmod +x fuck_baidunetdisk-linux-amd64
sudo ./fuck_baidunetdisk-linux-amd64
```

ARM64 设备使用 `fuck_baidunetdisk-linux-arm64`。启动后同样请确认客户端代理为“不使用代理”。结束后按回车或 `Ctrl+C`，程序会恢复 `/etc/hosts` 并重启客户端。

## 命令行参数

```text
fuck_baidunetdisk[.exe] [-seconds N] [-restore]
```

| 参数 | 说明 |
| --- | --- |
| `-seconds N` | 提速时长，单位为秒。不填写或小于等于 0 时运行时提示输入。 |
| `-restore` | 恢复代理配置或 `/etc/hosts`，并重启客户端；找不到客户端时只恢复配置并提示手动启动。 |

macOS/Linux 使用 `-restore` 时同样需要 `sudo`：

```bash
sudo ./fuck_baidunetdisk-linux-amd64 -restore
```

## 客户端路径

### Windows

程序会依次检查：

1. `%APPDATA%\baidu\BaiduNetdisk\BaiduNetdisk.exe`
2. `%LOCALAPPDATA%\BaiduNetdisk`、`%LOCALAPPDATA%\Baidu\BaiduNetdisk`、`%LOCALAPPDATA%\baidu\BaiduNetdisk`、`%LOCALAPPDATA%\Programs\BaiduNetdisk`
3. `%ProgramFiles%`、`%ProgramFiles(x86)%`、`%ProgramW6432%` 下的 `BaiduNetdisk`、`Baidu\BaiduNetdisk` 或 `Programs\BaiduNetdisk` 目录

如果仍未找到，程序不会退出，而是提供两个选项：

- **输入路径**：粘贴安装目录或 `BaiduNetdisk.exe` 的完整路径，支持带引号的路径和 `%APPDATA%` 等环境变量。
- **自己启动百度网盘**：程序只写入代理配置和证书，不自动结束或启动客户端。如果客户端使用独立的 `cacert.pem` 且 TLS 校验失败，请重新运行并选择输入路径。

### macOS / Linux

- macOS：搜索 `/Applications/*.app` 和 `~/Applications/*.app`，匹配名称包含 `BaiduNetdisk` 或 `百度网盘` 的应用。
- Linux：固定查找 `/opt/baidunetdisk/baidunetdisk`，客户端资源目录为 `/opt/baidunetdisk/resources`。

## 从源码构建

```bash
go mod download
go test ./...
go build -trimpath -ldflags "-s -w" -o fuck_baidunetdisk .
```

Windows 下输出文件建议命名为 `fuck_baidunetdisk.exe`。

## 交叉编译

程序通过构建标签区分平台：

- `main.go`：Windows 实现。
- `main_unix.go`：macOS/Linux 共用实现。
- `platform_darwin.go`：macOS 客户端、证书和 DNS 操作。
- `platform_linux.go`：Linux 客户端、证书和 DNS 操作。

在 Windows 上交叉编译全部目标：

```powershell
$env:CGO_ENABLED = "0"

$targets = @(
    @("windows", "amd64", ".exe"),
    @("windows", "arm64", ".exe"),
    @("windows", "386",   ".exe"),
    @("darwin",  "amd64", ""),
    @("darwin",  "arm64", ""),
    @("linux",   "amd64", ""),
    @("linux",   "arm64", "")
)

foreach ($t in $targets) {
    $env:GOOS = $t[0]
    $env:GOARCH = $t[1]
    $out = "fuck_baidunetdisk-$($t[0])-$($t[1])$($t[2])"
    go build -trimpath -buildvcs=false `
        -ldflags "-s -w -X main.version=dev" `
        -o $out .
}
```

## 自动发布

仓库包含 `.github/workflows/release.yml`。推送形如 `v1.0.0` 的标签后，GitHub Actions 会在 `windows-latest` 上交叉编译并发布：

| 文件 | 平台 |
| --- | --- |
| `fuck_baidunetdisk-windows-amd64.exe` | Windows x64 |
| `fuck_baidunetdisk-windows-arm64.exe` | Windows ARM64 |
| `fuck_baidunetdisk-windows-386.exe` | Windows 32 位 |
| `fuck_baidunetdisk-darwin-amd64` | macOS Intel |
| `fuck_baidunetdisk-darwin-arm64` | macOS Apple Silicon |
| `fuck_baidunetdisk-linux-amd64` | Linux x64 |
| `fuck_baidunetdisk-linux-arm64` | Linux ARM64 |
| `SHA256SUMS.txt` | 所有产物的 SHA256 校验值 |

发布新版本：

```bash
git tag -a v1.0.0 -m "v1.0.0"
git push origin v1.0.0
```

推送后在 **Actions** 页面查看构建进度，在 **Releases** 页面下载产物。私有仓库的 Release 仅对拥有仓库访问权限的成员可见。

## 文件与配置变更

### Windows

| 路径 | 用途 |
| --- | --- |
| `%LOCALAPPDATA%\fuck_baidunetdisk\ca.pem` | 本地 CA 证书与私钥。 |
| `%LOCALAPPDATA%\fuck_baidunetdisk\client-state.json` | 上次使用的客户端路径与代理配置备份，供 `-restore` 使用。 |
| `%APPDATA%\baidu\BaiduNetdisk\users\ProxySetting.ini` | 百度网盘客户端代理配置（自定义安装时可能位于客户端目录）。 |
| `ProxySetting.ini.speedup-backup` | 代理配置原始备份。 |
| `cacert.pem` | 客户端证书链，会追加本地 CA。 |
| `cacert.pem.speedup-backup` | 客户端证书链原始备份。 |
| 当前用户 `Root` 证书存储区 | 安装本地 CA 证书。 |

### macOS / Linux

| 路径 | 用途 |
| --- | --- |
| `/etc/hosts` | 写入 `# fuck_baidunetdisk begin/end` 标记，把 `pan.baidu.com` 指向 `127.0.0.1` 和 `::1`。 |
| `/etc/hosts.fuck_baidunetdisk.bak` | `/etc/hosts` 原始备份。 |
| `~/.fuck_baidunetdisk/ca.pem` | 本地 CA 证书与私钥；使用 `sudo` 时通常位于 `/root/.fuck_baidunetdisk`。 |
| `~/.fuck_baidunetdisk/ca-cert.pem` | macOS 安装到系统钥匙串时使用的 CA 证书文件。 |
| `/Library/Keychains/System.keychain` | macOS 系统证书信任区。 |
| `/usr/local/share/ca-certificates/fuck_baidunetdisk.crt` | Linux 系统 CA 文件。 |
| 客户端 `resources/cacert.pem` | 客户端证书链，会追加本地 CA，并保留 `.speedup-backup` 备份。 |

## 清理

Windows：

1. 执行 `fuck_baidunetdisk.exe -restore`。
2. 从“管理用户证书”中删除 `fuck_baidunetdisk Local CA`。
3. 删除 `%LOCALAPPDATA%\fuck_baidunetdisk`。

macOS：

```bash
sudo ./fuck_baidunetdisk-darwin-arm64 -restore
sudo security delete-certificate -c "fuck_baidunetdisk Local CA" /Library/Keychains/System.keychain
sudo rm -rf /root/.fuck_baidunetdisk
```

Linux：

```bash
sudo ./fuck_baidunetdisk-linux-amd64 -restore
sudo rm -f /usr/local/share/ca-certificates/fuck_baidunetdisk.crt
sudo update-ca-certificates
sudo rm -rf /root/.fuck_baidunetdisk
```

## 常见问题

**macOS/Linux 提示“请使用 sudo 运行”**

这两套实现需要修改 `/etc/hosts`、监听 80/443 并安装系统 CA，必须以 root 运行。

**提示 80 或 443 端口被占用**

先停止占用端口的服务，例如本机 Web 服务器、反向代理或 Docker 端口映射，然后重新运行。

**macOS/Linux 客户端无法联网或提速失败**

确认客户端代理设置为“不使用代理”。如果仍然失败，检查客户端资源目录下的 `cacert.pem` 是否包含本地 CA，并确认系统 CA 已安装。

**提示“未找到百度网盘客户端”**

Windows 会进入路径选择流程。macOS 请确认 App 位于 `/Applications` 或 `~/Applications`；Linux 请确认客户端位于 `/opt/baidunetdisk`。

**退出后配置没有恢复**

执行 `-restore`。Windows 会恢复 `ProxySetting.ini`；macOS/Linux 会移除 `/etc/hosts` 中的标记并重启客户端。

**杀毒软件或系统安全软件报毒**

程序会修改证书信任区、系统 hosts 或客户端代理配置，并结束/重启客户端进程，可能触发启发式告警。请自行确认来源与代码后再决定是否放行。

**是否会上传数据**

程序没有遥测或远程上报功能。除转发到 `pan.baidu.com` 的正常请求外，不会向其他服务器发送数据。

## 目录结构

```text
.
├─ .github/
│  └─ workflows/
│     └─ release.yml
├─ .gitignore
├─ go.mod
├─ go.sum
├─ main.go
├─ main_test.go
├─ main_unix.go
├─ platform_darwin.go
├─ platform_linux.go
└─ README.md
```

## 免责声明

1. 本工具仅供个人学习、研究与技术交流使用，严禁用于任何商业用途或非法用途。
2. 使用本工具可能违反相关服务条款，由此产生的一切后果由使用者自行承担。
3. 作者不对使用本工具造成的任何直接或间接损失负责，亦不提供任何形式的担保。
4. 请在下载后 24 小时内删除本工具，使用即表示您已阅读并同意本声明。

## 作者

Futureppo · <https://github.com/Futureppo>
