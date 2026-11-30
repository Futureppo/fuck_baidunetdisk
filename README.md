# fuck_baidunetdisk

跨平台百度网盘客户端提速工具。通过本地代理重写百度网盘客户端的提速券接口，使客户端按指定时长进入提速状态，支持 Windows、macOS 和 Linux。

实测单张提速券超过约 5 分钟下载会降速，建议将单次张卷时长小于 300 。


## 支持平台

| 平台 | 接管方式 | 权限 | 客户端代理 |
| --- | --- | --- | --- |
| Windows | 客户端代理指向本地随机端口 | 当前用户 | 自动配置 |
| macOS | `/etc/hosts` + 本地 80/443 | `sudo` | 需设置为“不使用代理” |
| Linux | `/etc/hosts` + 本地 80/443 | `sudo` | 需设置为“不使用代理” |

> **测试状态**：Windows 版本已实机测试；macOS/Linux 版本目前仅完成交叉编译和静态检查，尚未经过实机验证。遇到问题请提交 Issue，并附上系统版本、架构、百度网盘版本和完整日志。

## 工作原理

1. 程序读取或生成本地 CA，并安装到系统信任区。
2. Windows 将客户端代理指向本地随机端口；macOS/Linux 把 `pan.baidu.com` 写入 `/etc/hosts`，由本地 80/443 端口接管。
3. 本地服务重写提速引导和提速券消费接口，返回指定时长的提速结果。
4. 退出时关闭本地服务，恢复代理或 hosts，并重启客户端。

## 环境要求

- Windows 10 / Windows 11，x64、x86 或 ARM64。
- macOS Intel 或 Apple Silicon，百度网盘 App 位于 `/Applications` 或 `~/Applications`。
- Linux x64 或 ARM64，百度网盘客户端位于 `/opt/baidunetdisk/baidunetdisk`。
- macOS/Linux 需要 `sudo`，并确保 80、443 端口未被占用。
- 从源码构建需要 Go 1.26 或更高版本。

## 使用

### Windows

1. 从 **Releases** 下载 `fuck_baidunetdisk-windows-*.exe`。
2. 确认百度网盘客户端已安装并已登录。
3. 运行程序，输入提速时长；默认 600 秒，建议 300 秒。
4. 首次运行会弹出证书安装确认，选择“是”以信任本地 CA。
5. 程序会自动搜索并重启客户端。找不到时，可输入安装目录或 `BaiduNetdisk.exe` 路径，也可以选择自己启动客户端。
6. 在客户端中点击提速入口并使用提速券。结束后在控制台按回车，程序会恢复代理配置。

### macOS

```bash
chmod +x fuck_baidunetdisk-darwin-arm64
sudo ./fuck_baidunetdisk-darwin-arm64
```

Apple Silicon 使用 `darwin-arm64`，Intel Mac 使用 `darwin-x64`。如被 Gatekeeper 拦截，请在“系统设置 → 隐私与安全性”中允许运行。

启动后请将百度网盘代理设置为“不使用代理”。结束后按回车或 `Ctrl+C`，程序会恢复 `/etc/hosts` 并重启客户端。

### Linux

```bash
chmod +x fuck_baidunetdisk-linux-x64
sudo ./fuck_baidunetdisk-linux-x64
```

ARM64 设备使用 `fuck_baidunetdisk-linux-arm64`。启动后同样请将客户端代理设置为“不使用代理”。结束后按回车或 `Ctrl+C`，程序会恢复 `/etc/hosts` 并重启客户端。

## 命令行参数

```text
fuck_baidunetdisk[.exe] [-seconds N] [-restore]
```

| 参数 | 说明 |
| --- | --- |
| `-seconds N` | 提速时长，单位为秒；不填写或小于等于 0 时运行时提示输入。 |
| `-restore` | 恢复代理配置或 `/etc/hosts`，并重启客户端；找不到客户端时只恢复配置并提示手动启动。 |

macOS/Linux 使用 `-restore` 时同样需要 `sudo`：

```bash
sudo ./fuck_baidunetdisk-linux-x64 -restore
```

## 客户端路径

- Windows：自动搜索 `%APPDATA%\baidu\BaiduNetdisk`、`%LOCALAPPDATA%` 和 `%ProgramFiles%` 下的常见安装目录；找不到时可手动输入路径。
- macOS：搜索 `/Applications/*.app` 和 `~/Applications/*.app`，匹配名称包含 `BaiduNetdisk` 或 `百度网盘` 的应用。
- Linux：固定查找 `/opt/baidunetdisk/baidunetdisk`。

## 从源码构建

```bash
go mod download
go test ./...
go build -trimpath -ldflags "-s -w" -o fuck_baidunetdisk .
```

平台相关代码通过构建标签分离：

- `main.go`：Windows 实现。
- `main_unix.go`：macOS/Linux 共用实现。
- `platform_darwin.go`：macOS 客户端、证书和 DNS 操作。
- `platform_linux.go`：Linux 客户端、证书和 DNS 操作。

交叉编译时设置 `GOOS`/`GOARCH`，完整构建矩阵见 `.github/workflows/release.yml`。

## 发布

推送 `v*` 标签后，GitHub Actions 会构建以下产物并创建 Release：

- Windows：`x64`、`x86`、`ARM64`
- macOS：`x64`、`ARM64`
- Linux：`x64`、`ARM64`
- `SHA256SUMS.txt`：所有产物的 SHA256 校验值

产物文件名使用 `x64`/`x86`/`arm64`；对应的 Go `GOARCH` 依次为 `amd64`/`386`/`arm64`。

```bash
git tag -a v1.0.0 -m "v1.0.0"
git push origin v1.0.0
```

## 配置与清理

### Windows

涉及以下位置：

- `%LOCALAPPDATA%\fuck_baidunetdisk\`：本地 CA 与客户端状态。
- `%APPDATA%\baidu\BaiduNetdisk\users\ProxySetting.ini`：客户端代理配置，保留 `.speedup-backup` 备份。
- 客户端目录下的 `cacert.pem`：追加本地 CA，保留 `.speedup-backup` 备份。
- 当前用户 `Root` 证书存储区：安装 `fuck_baidunetdisk Local CA`。

清理：

1. 执行 `fuck_baidunetdisk.exe -restore`。
2. 从“管理用户证书”中删除 `fuck_baidunetdisk Local CA`。
3. 删除 `%LOCALAPPDATA%\fuck_baidunetdisk`。

### macOS / Linux

涉及以下位置：

- `/etc/hosts`：写入 `# fuck_baidunetdisk begin/end` 标记。
- `/etc/hosts.fuck_baidunetdisk.bak`：hosts 原始备份。
- `~/.fuck_baidunetdisk/`：本地 CA 与证书文件；使用 `sudo` 时位于 root 用户家目录，macOS 通常为 `/var/root/.fuck_baidunetdisk`，Linux 通常为 `/root/.fuck_baidunetdisk`。
- macOS 系统钥匙串或 Linux 系统 CA 目录：安装 `fuck_baidunetdisk Local CA`。

清理：

```bash
# macOS
sudo ./fuck_baidunetdisk-darwin-arm64 -restore
sudo security delete-certificate -c "fuck_baidunetdisk Local CA" /Library/Keychains/System.keychain
sudo rm -rf /var/root/.fuck_baidunetdisk
```

```bash
# Linux
sudo ./fuck_baidunetdisk-linux-x64 -restore
sudo rm -f /usr/local/share/ca-certificates/fuck_baidunetdisk.crt
sudo update-ca-certificates
sudo rm -rf /root/.fuck_baidunetdisk
```

## 常见问题

**macOS/Linux 提示需要 `sudo`**

这两套实现需要修改 `/etc/hosts`、监听 80/443 并安装系统 CA，必须以 root 运行。

**提示 80 或 443 端口被占用**

先停止占用端口的服务，例如本机 Web 服务器、反向代理或 Docker 端口映射。

**客户端无法联网或提速失败**

确认客户端代理设置为“不使用代理”。如果仍然失败，检查客户端资源目录下的 `cacert.pem` 是否包含本地 CA，并确认系统 CA 已安装。

**提示未找到百度网盘客户端**

Windows 会进入路径选择流程。macOS 请确认 App 位于 `/Applications` 或 `~/Applications`；Linux 请确认客户端位于 `/opt/baidunetdisk`。

**退出后配置没有恢复**

执行 `-restore`。Windows 会恢复 `ProxySetting.ini`；macOS/Linux 会移除 `/etc/hosts` 中的标记并重启客户端。

**安全软件告警**

程序会修改证书信任区、系统 hosts 或客户端代理配置，并结束/重启客户端进程，可能触发启发式告警。请确认来源与代码后再决定是否放行。

## 反馈

提交 Issue 前请确认使用最新 Release，并提供操作系统、架构、百度网盘版本、程序版本和复现步骤。请勿粘贴账号、Cookie、Token 等敏感信息；涉及 macOS/Linux 的问题请注明发行版和完整终端输出。

## 免责声明

本项目仅供个人学习、研究与技术交流使用，不得用于商业用途。使用本工具可能违反百度网盘服务条款，账号限制、数据丢失等风险由使用者自行承担。

## 作者

Futureppo · <https://github.com/Futureppo>
