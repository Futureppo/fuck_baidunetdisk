# NetdiskSpeedup

Windows 下用于百度网盘客户端的本地提速工具。程序在本机启动一个仅针对 `pan.baidu.com` 的 HTTPS 代理，重写客户端获取提速券与消费提速券的响应，让客户端按指定时长进入提速状态。

> 本项目为私有仓库，仅供作者个人学习、研究与技术交流使用。使用前请阅读文末的免责声明。

## 功能特性

- 自动搜索百度网盘常见安装位置；仍找不到时提示手动输入路径，或由用户自行启动客户端，不会直接退出。
- 只拦截 `pan.baidu.com:443`，其他 HTTPS 流量直接隧道转发，不进行中间人解密。
- 自动生成本地 CA 证书，并安装到当前用户的 `Root` 证书存储区。
- 自动备份并修改百度网盘客户端的代理配置，退出时恢复原配置。
- 支持运行时输入新的提速秒数，在下一张提速券生效。
- 支持 `-restore` 手动恢复客户端代理配置并重新启动客户端。
- GitHub Actions 在推送 `v*` 标签后自动交叉编译 Windows 多架构版本，并发布 Release。

## 工作原理

1. 程序读取或生成本地 CA，保存在 `%LOCALAPPDATA%\NetdiskSpeedup\ca.pem`。
2. 启动本地 HTTP 代理，监听 `127.0.0.1` 的随机端口。
3. 自动查找百度网盘客户端，并把客户端代理配置指向该本地代理，同时备份原文件。
4. 把本地 CA 追加到百度网盘客户端目录下的 `cacert.pem`，使客户端信任代理签发的 `pan.baidu.com` 证书。
5. 客户端访问 `pan.baidu.com:443` 时由代理接管并重写以下响应：
   - 提速引导接口：注入可用的提速券信息。
   - 提速券消费接口：返回指定时长的提速结果。
6. 按回车退出、关闭控制台或收到中断信号时，关闭代理并恢复代理配置；自动启动模式下还会结束百度网盘进程。

## 系统要求

- Windows 10 / Windows 11，64 位或 32 位系统。
- 已安装百度网盘客户端。默认路径为 `%APPDATA%\baidu\BaiduNetdisk`，也支持手动指定其他安装位置。
- 从源码构建需要 Go 1.26 或更高版本。

## 快速开始

1. 从本仓库的 **Releases** 页面下载对应架构的 `NetdiskSpeedup-windows-*.exe`。
2. 确认百度网盘客户端已安装并已登录。
3. 双击运行程序，按提示输入提速时长（秒），直接回车使用默认的 600 秒。
4. 程序会自动搜索客户端。如果找不到，会提示输入安装目录或 `BaiduNetdisk.exe` 路径，也可以选择自己启动百度网盘。
5. 首次运行时 Windows 会弹出证书安装确认，请选择“是”以信任本地 CA。
6. 自动启动模式下程序会重启百度网盘客户端；手动模式下请自行启动客户端。如果客户端已经在运行，请完全退出后重新打开。
7. 在客户端中点击提速入口并使用提速券。使用结束后，在程序控制台直接按回车停止；程序会恢复代理配置。

如果程序异常退出导致客户端仍在使用代理，可执行：

```powershell
.\NetdiskSpeedup.exe -restore
```

## 命令行参数

```text
NetdiskSpeedup.exe [-seconds N] [-restore]
```

| 参数 | 说明 |
| --- | --- |
| `-seconds N` | 提速时长，单位为秒。不填写或小于等于 0 时运行时提示输入。 |
| `-restore` | 恢复百度网盘客户端的代理配置；找到客户端时重新启动，找不到时只恢复配置并提示手动启动。 |

## 客户端路径识别

程序启动时会依次检查以下位置：

1. `%APPDATA%\baidu\BaiduNetdisk\BaiduNetdisk.exe`
2. `%LOCALAPPDATA%\BaiduNetdisk`、`%LOCALAPPDATA%\Baidu\BaiduNetdisk`、`%LOCALAPPDATA%\baidu\BaiduNetdisk`、`%LOCALAPPDATA%\Programs\BaiduNetdisk`
3. `%ProgramFiles%`、`%ProgramFiles(x86)%`、`%ProgramW6432%` 下的 `BaiduNetdisk`、`Baidu\BaiduNetdisk` 或 `Programs\BaiduNetdisk` 目录

如果仍未找到，程序不会退出，而是提供两个选项：

- **输入路径**：可以粘贴安装目录或 `BaiduNetdisk.exe` 的完整路径，支持带引号的路径、`%APPDATA%` 等环境变量。
- **自己启动百度网盘**：程序只写入代理配置和证书，不自动结束或启动客户端。此模式下如果客户端使用独立的 `cacert.pem` 且 TLS 校验失败，请重新运行并选择输入路径，以便同时更新客户端的证书链。

## 从源码构建

```powershell
go mod download
go build -trimpath -ldflags "-s -w" -o NetdiskSpeedup.exe .
```

构建完成后运行：

```powershell
go test ./...
.\NetdiskSpeedup.exe
```

## 交叉编译

程序仅支持 Windows。可在 Windows 上交叉编译其他 Windows 架构：

```powershell
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"

foreach ($arch in @("amd64", "arm64", "386")) {
    $env:GOARCH = $arch
    go build -trimpath -buildvcs=false `
        -ldflags "-s -w -X main.version=dev" `
        -o "NetdiskSpeedup-windows-$arch.exe" .
}
```

## 自动发布

仓库包含 `.github/workflows/release.yml`。推送形如 `v1.0.0` 的标签后，GitHub Actions 会：

1. 在 `windows-latest` 上运行路径处理测试，并分别构建 `windows/amd64`、`windows/arm64`、`windows/386`。
2. 生成各架构的可执行文件及 SHA256 校验值。
3. 创建对应的 GitHub Release，上传以下文件：
   - `NetdiskSpeedup-windows-amd64.exe`
   - `NetdiskSpeedup-windows-arm64.exe`
   - `NetdiskSpeedup-windows-386.exe`
   - `SHA256SUMS.txt`

发布新版本：

```powershell
git tag -a v1.0.0 -m "v1.0.0"
git push origin v1.0.0
```

推送后在仓库的 **Actions** 页面查看构建进度，在 **Releases** 页面下载构建产物。私有仓库的 Release 仅对拥有仓库访问权限的成员可见。

## 文件与配置变更

| 路径 | 用途 |
| --- | --- |
| `%LOCALAPPDATA%\NetdiskSpeedup\ca.pem` | 本地 CA 证书与私钥。 |
| `%LOCALAPPDATA%\NetdiskSpeedup\client-state.json` | 上次使用的客户端路径与代理配置备份，供 `-restore` 使用。 |
| `%APPDATA%\baidu\BaiduNetdisk\users\ProxySetting.ini` | 百度网盘客户端代理配置（自定义安装时可能位于客户端目录）。 |
| `ProxySetting.ini.speedup-backup` | 代理配置原始备份。 |
| `cacert.pem` | 客户端证书链，会追加本地 CA。 |
| `cacert.pem.speedup-backup` | 客户端证书链原始备份。 |
| 当前用户 `Root` 证书存储区 | 安装本地 CA 证书。 |

如需彻底清理，请先执行 `-restore`，再从“管理用户证书”中删除 `NetdiskSpeedup Local CA`，并删除 `%LOCALAPPDATA%\NetdiskSpeedup` 目录。

## 常见问题

**提示“未在常用位置找到百度网盘客户端”**

程序会继续运行并询问处理方式。可以输入安装目录或 `BaiduNetdisk.exe` 的完整路径，也可以选择自己启动百度网盘。若手动启动后提速失败，通常是客户端未信任本地 CA，请重新运行并输入实际安装路径。

**Windows 弹出证书安全警告**

这是安装本地 CA 的正常提示。只有确认程序来源可信时才应选择“是”。

**退出后百度网盘无法联网**

可能是程序异常退出，代理配置未恢复。运行 `NetdiskSpeedup.exe -restore`，或检查 `ProxySetting.ini` 是否仍指向 `127.0.0.1`。手动模式下程序不会结束客户端，停止后需要手动退出并重新启动百度网盘。

**杀毒软件报毒**

程序会修改系统证书存储区、客户端代理配置并结束客户端进程，可能触发启发式告警。请自行确认来源与代码后再决定是否放行。

**是否支持 macOS 或 Linux**

不支持。程序使用了 Windows 特有的证书存储、控制台与进程管理接口。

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
└─ README.md
```

## 免责声明

1. 本工具仅供个人学习、研究与技术交流使用，严禁用于任何商业用途或非法用途。
2. 使用本工具可能违反相关服务条款，由此产生的一切后果由使用者自行承担。
3. 作者不对使用本工具造成的任何直接或间接损失负责，亦不提供任何形式的担保。
4. 请在下载后 24 小时内删除本工具，使用即表示您已阅读并同意本声明。

## 作者

Futureppo · <https://github.com/Futureppo>
