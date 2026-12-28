<h1 align="center">fuck_baidunetdisk</h1>

<p align="center">
  <strong>Baidu Netdisk client accelerated download tool</strong><br>
  <sub>Unlimited acceleration tickets · Unlimited acceleration time</sub>
</p>

<p align="center">
  <a href="https://github.com/Futureppo/fuck_baidunetdisk">Project</a> ·
  <a href="https://github.com/Futureppo/fuck_baidunetdisk/releases">Releases</a> ·
  <a href="LICENSE">License</a>
</p>

<p align="center">
  <a href="https://github.com/Futureppo/fuck_baidunetdisk/releases"><img alt="Release" src="https://img.shields.io/github/v/release/Futureppo/fuck_baidunetdisk?display_name=tag&sort=semver"></a>
  <img alt="License" src="https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-blue">
  <img alt="Platform" src="https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white">
</p>

<p align="center">
  <a href="https://trendshift.io/repositories/392561?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-392561" target="_blank" rel="noopener noreferrer"><img src="assets/trendshift-go-daily-3.svg" alt="Futureppo%2Ffuck_baidunetdisk | Trendshift" width="250" height="55"/></a>
</p>

<p align="center">
  <a href="README.zh-CN.md">简体中文</a> | <a href="README.md">English</a> | <a href="README.ja.md">日本語</a>
</p>

---

> [!WARNING]
> **Read before use:** This tool installs a local CA certificate, modifies the client proxy or system hosts, listens on local ports, and terminates/restarts the Baidu Netdisk client process. These are high-privilege, high-risk operations. Be sure to read the full Disclaimer below; continued use means you have read and agree to it.

## Disclaimer

> Read this disclaimer in full before use. By downloading, running, or continuing to use this tool, you confirm that you understand and voluntarily accept all of the following. If you do not agree, stop using it immediately and delete this tool and related files.

1. **Unofficial nature**: This is a personal open-source project with no affiliation to Baidu or the official Baidu Netdisk team. It is not authorized, endorsed, or supported by them. Names and trademarks mentioned belong to their respective owners.
2. **Purpose**: This tool is for personal learning, research, and technical exchange only. It must not be used for commercial purposes, resale, paid downloading services, illegal profit, or any use that violates laws, regulations, or public order.
3. **Terms of service risk**: Using this tool may violate Baidu Netdisk's user agreement, terms of service, or operating rules, and may result in rate limiting, restricted features, abnormal membership benefits, warnings, or account bans.
4. **Data and account risk**: This tool uses a local proxy and an HTTPS man-in-the-middle certificate and rewrites specific requests. This mechanism may be abused, misconfigured, or leak the certificate private key, potentially causing interrupted downloads, corrupted files, data loss, privacy leakage, or exposure of account information. Do not use it on untrusted networks or devices, and back up your data.
5. **System and device risk**: The program installs a local CA certificate, modifies client proxy settings or `/etc/hosts`, listens on local ports, and terminates/restarts the Baidu Netdisk process. It may conflict with security software, firewalls, other proxies, or existing certificate environments, causing network anomalies or system instability.
6. **Legal liability**: Use this tool only where permitted by the laws of your country or region. You are solely responsible for any direct or indirect consequences, disputes, or legal liability arising from the use or inability to use this tool. The author and contributors accept no responsibility.
7. **No warranty**: This tool is provided "as is" without warranties of availability, stability, security, or fitness for any purpose, whether express or implied. No commitment is made to fix issues or provide ongoing updates.
8. **Limitation of liability**: To the maximum extent permitted by applicable law, the author and contributors are not liable for account loss, data loss, device damage, loss of profits, or any other direct or indirect loss caused by using this tool.
9. **Acceptance**: The program displays this disclaimer at startup and requires you to type `同意` or `y` to confirm; otherwise it exits. Continued use means you have read, understood, and agreed to this disclaimer.
10. **Cleanup obligation**: After you stop using the tool, follow the "Configuration and cleanup" section to run `-uninstall`, which restores runtime configuration, removes certificate trust, and deletes state to avoid leftover configuration affecting future use.

---

In practice, a single acceleration ticket slows down after about 5 minutes of downloading. Open a new ticket to continue. Keeping each session below 300 seconds is recommended.

## Supported platforms

| Platform | Interception method | Permissions | Client proxy |
| --- | --- | --- | --- |
| Windows | Client proxy points to a local random port | Current user | Configured automatically |
| macOS | `/etc/hosts` + local ports 80/443 | `sudo` | Set to "No proxy" |
| Linux | `/etc/hosts` + local ports 80/443 | `sudo` | Set to "No proxy" |

> **Note**: The Windows build has been tested on real hardware. The macOS/Linux builds have only been cross-compiled and statically checked, not verified on real devices. If you encounter problems, open an Issue with your OS version, architecture, Baidu Netdisk version, and complete logs.

## Requirements

- Windows 10 / Windows 11, x64, x86, or ARM64.
- macOS on Intel or Apple Silicon, with the Baidu Netdisk app in `/Applications` or `~/Applications`.
- Linux x64 or ARM64, with the Baidu Netdisk client at `/opt/baidunetdisk/baidunetdisk`.
- macOS/Linux require `sudo`, and ports 80 and 443 must be free.
- Building from source requires Go 1.26 or newer.

## Usage

Use `-restore` to restore configuration; `-uninstall` asks for confirmation unless `-yes` is given.

> [!NOTE]
> The program logs complete request URIs and error response bodies for diagnostics. Logs may contain account identifiers, signing parameters, and file information. Redact or remove sensitive data before posting an Issue.

### Windows

1. Download `fuck_baidunetdisk-windows-*.exe` from **Releases**.
2. Make sure the Baidu Netdisk client is installed and signed in.
3. Run the program and enter the acceleration duration. The default is 600 seconds; 300 seconds is recommended.
4. On first run, a certificate installation prompt appears. Choose "Yes" to trust the local CA.
5. The program searches for and restarts the client automatically. If it cannot find the client, enter the installation directory or the `BaiduNetdisk.exe` path, or choose to start the client yourself.
6. Open the acceleration entry in the client and use an acceleration ticket. You can enter the duration for the next ticket in the console; it takes effect immediately after pressing Enter. When downloads finish, press Enter in the console to restore the proxy configuration.

### macOS

```bash
chmod +x fuck_baidunetdisk-darwin-arm64
sudo ./fuck_baidunetdisk-darwin-arm64
```

Use `darwin-arm64` for Apple Silicon and `darwin-x64` for Intel Macs. If Gatekeeper blocks the binary, allow it in "System Settings → Privacy & Security".

After launch, set the Baidu Netdisk proxy to "No proxy". When finished, press Enter or `Ctrl+C`; the program restores `/etc/hosts` and restarts the client.

### Linux

```bash
chmod +x fuck_baidunetdisk-linux-x64
sudo ./fuck_baidunetdisk-linux-x64
```

Use `fuck_baidunetdisk-linux-arm64` on ARM64 devices. After launch, also set the client proxy to "No proxy". When finished, press Enter or `Ctrl+C`; the program restores `/etc/hosts` and restarts the client.

## Command-line options

```text
fuck_baidunetdisk[.exe] [-seconds N] [-restore] [-uninstall [-yes]] [-force-hosts-backup]
```

| Option | Description |
| --- | --- |
| `-seconds N` | Acceleration duration in seconds. If omitted or less than or equal to 0, you will be prompted at runtime. |
| `-restore` | Restore the proxy configuration or `/etc/hosts` recorded for this run. The client is restarted only if it was originally running and auto-launch is enabled. |
| `-uninstall` | Full uninstall: restore runtime configuration, remove this tool's system/client certificate trust and appended blocks, then delete the CA, operation journal, and backups. |
| `-yes` | Skip the interactive confirmation with `-uninstall`, for scripts. |
| `-force-hosts-backup` | Unix only: explicitly overwrite the current hosts with `/etc/hosts.fuck_baidunetdisk.bak`, discarding later edits. Never used by default. |

`-restore` and `-uninstall` also require `sudo` on macOS/Linux:

```bash
sudo ./fuck_baidunetdisk-linux-x64 -restore
sudo ./fuck_baidunetdisk-linux-x64 -uninstall
```

Only one instance may run at a time; `-restore` and `-uninstall` share the same lock and refuse to run while another instance holds it.

Exit codes: `0` success; `1` initialization/run failure with rollback or no external changes; `2` restore/uninstall incomplete, with configuration or trust still modified; `3` configuration restored but the client failed to restart.

## Client paths

- Windows: automatically searches common installation directories under `%APPDATA%\baidu\BaiduNetdisk`, `%LOCALAPPDATA%`, and `%ProgramFiles%`. If not found, you can enter the path manually.
- macOS: searches `/Applications/*.app` and `~/Applications/*.app` for apps whose names contain `BaiduNetdisk` or `百度网盘`.
- Linux: looks only at `/opt/baidunetdisk/baidunetdisk`.

## Configuration and cleanup

### Windows

The following locations are involved:

- `%LOCALAPPDATA%\fuck_baidunetdisk\`: local CA and client state.
- `%APPDATA%\baidu\BaiduNetdisk\users\ProxySetting.ini`: client proxy configuration, with a `.speedup-backup` backup.
- `cacert.pem` in the client directory: the local CA is appended, with a `.speedup-backup` backup.
- The current user's `Root` certificate store: installs `fuck_baidunetdisk Local CA`.

Cleanup (recommended):

1. Run `fuck_baidunetdisk.exe -uninstall` and confirm; use `-uninstall -yes` in scripts.
2. It restores the proxy configuration, removes the CA block appended to the client `cacert.pem`, deletes `fuck_baidunetdisk Local CA` from the current user's `Root` store, and deletes `%LOCALAPPDATA%\fuck_baidunetdisk`.
3. Only content added by this tool is removed; settings you added later are preserved.

If the program cannot run, restore `ProxySetting.ini` manually, remove `fuck_baidunetdisk Local CA` from "Manage user certificates", and delete `%LOCALAPPDATA%\fuck_baidunetdisk`.

### macOS / Linux

The following locations are involved:

- `/etc/hosts`: writes `# fuck_baidunetdisk begin/end` markers.
- `/etc/hosts.fuck_baidunetdisk.bak`: original hosts backup.
- `~/.fuck_baidunetdisk/`: local CA and certificate files. When run with `sudo`, this is under root's home directory: usually `/var/root/.fuck_baidunetdisk` on macOS and `/root/.fuck_baidunetdisk` on Linux.
- macOS System Keychain or the Linux system CA directory: installs `fuck_baidunetdisk Local CA`.

Cleanup (full uninstall recommended):

```bash
# macOS
sudo ./fuck_baidunetdisk-darwin-arm64 -uninstall

# Linux
sudo ./fuck_baidunetdisk-linux-x64 -uninstall
```

`-uninstall` restores hosts, removes the CA block appended to the client `cacert.pem`, removes this tool's certificate from the macOS System Keychain or the Linux system CA/NSS stores, and deletes the CA, journal, and backups. On failure it keeps the journal and private key so you can retry, and exits non-zero.

If the program cannot run, restore the marker block in `/etc/hosts` and run:

```bash
# macOS
sudo security delete-certificate -c "fuck_baidunetdisk Local CA" /Library/Keychains/System.keychain
sudo rm -rf /var/root/.fuck_baidunetdisk

# Linux
sudo rm -f /usr/local/share/ca-certificates/fuck_baidunetdisk.crt
sudo update-ca-certificates
sudo rm -rf /root/.fuck_baidunetdisk
```

## FAQ

**macOS/Linux asks for `sudo`**

The macOS and Linux implementations need to modify `/etc/hosts`, listen on ports 80/443, and install a system CA, so they must run as root.

**Port 80 or 443 is already in use**

Stop the service using the port first, such as a local web server, reverse proxy, or Docker port mapping.

**The client cannot access the network or acceleration fails**

Make sure the client proxy is set to "No proxy". If it still fails, check whether `cacert.pem` in the client's resource directory contains the local CA, and confirm that the system CA is installed.

**macOS 15 reports `operation not permitted` (failed to update the client certificate bundle)**

This is caused by macOS App Management: even root cannot modify files inside the Baidu Netdisk app bundle. Open "System Settings → Privacy & Security → App Management" and allow the terminal you use (Terminal/iTerm) and `fuck_baidunetdisk`, then run again. The program checks that the app's Resources directory is writable before installing the system CA, so a failed check leaves no system CA behind.

**The Baidu Netdisk client was not found**

Windows enters a path selection flow. On macOS, make sure the app is in `/Applications` or `~/Applications`. On Linux, make sure the client is in `/opt/baidunetdisk`.

**The configuration was not restored after exit**

Run `-restore`. It reads the operation journal and restores the proxy configuration or `/etc/hosts`. On failure it never prints success, keeps the journal, and exits non-zero so you can retry. If configuration was restored but the client failed to restart, the exit code is `3`; start the client manually or run `-restore` again.

**Damaged hosts markers**

If the `begin`/`end` markers are unpaired, duplicated, or out of order, the program aborts and leaves `/etc/hosts` unchanged. Only use `-force-hosts-backup` after confirming you accept discarding later edits.

**Security software warnings**

The program modifies the certificate trust store, system hosts, or client proxy configuration, and terminates/restarts the client process, which may trigger heuristic warnings. Verify the source and code before allowing it.

## Feedback

Before opening an Issue, make sure you are using the latest Release and provide your OS, architecture, Baidu Netdisk version, program version, and reproduction steps. Do not paste account names, cookies, tokens, or other sensitive information. For macOS/Linux issues, include the distribution name and complete terminal output.

## License

This project is licensed under the [PolyForm Noncommercial License 1.0.0](LICENSE). Noncommercial use such as personal study, research, experiments, hobby projects, and use by noncommercial organizations is permitted. **Commercial use is strictly prohibited.** The license and `Required Notice` must be retained when modifying or distributing the software.

Community link to [LINUX DO](https://linux.do/).

## Star History

<a href="https://star-history.com/#Futureppo/fuck_baidunetdisk&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=Futureppo/fuck_baidunetdisk&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=Futureppo/fuck_baidunetdisk&type=Date" />
    <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=Futureppo/fuck_baidunetdisk&type=Date" />
  </picture>
</a>
