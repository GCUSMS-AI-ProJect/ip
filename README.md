<div align="center">
  <img src="build/appicon.png" width="84" height="84" alt="LumaIP Logo" />
  <h1>LumaIP · 棱镜</h1>
  <p><strong>轻量跨平台代理安全与 AI 网络环境监测伴侣（全平台免安装）</strong></p>

  <p>
    <a href="https://github.com/GCUSMS-AI-ProJect/ip/releases/latest">
      <img src="https://img.shields.io/github/v/release/GCUSMS-AI-ProJect/ip?style=flat-square&color=007aff&label=Release" alt="Release" />
    </a>
    <img src="https://img.shields.io/badge/Windows-10%20%2F%2011-0078D6?style=flat-square&logo=windows&logoColor=white" alt="Windows 10/11" />
    <img src="https://img.shields.io/badge/macOS-Universal-1d1d1f?style=flat-square&logo=apple&logoColor=white" alt="macOS Universal" />
    <img src="https://img.shields.io/badge/Ubuntu-22.04%20%2F%2024.04%2B-E95420?style=flat-square&logo=ubuntu&logoColor=white" alt="Ubuntu 22.04 / 24.04+" />
    <img src="https://img.shields.io/badge/Go-Wails%20v2-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go + Wails" />
    <a href="https://ip.workstudioai.top">
      <img src="https://img.shields.io/badge/Web-ip.workstudioai.top-34c759?style=flat-square" alt="Website" />
    </a>
  </p>
</div>

---

## 界面预览

<table align="center">
  <tr>
    <td align="center"><img src="docs/preview-main.png" width="300" alt="LumaIP 主界面" /><br /><sub>主界面：出口 IP、评分与 AI 节点可用性</sub></td>
    <td align="center"><img src="docs/preview-how.png" width="300" alt="检测规则" /><br /><sub>检测规则：每项检测方法与本次结果</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/preview-settings.png" width="300" alt="常规设置" /><br /><sub>常规：浅深主题、后台频率与五种语言</sub></td>
    <td align="center"><img src="docs/preview-defense.png" width="300" alt="主动防御设置" /><br /><sub>防御：敏感度、自动切线与安全地区白名单</sub></td>
  </tr>
</table>

---

## 核心功能

- **出口 IP 血统与可解释评分**：实时识别出口 IP、国家旗帜、ASN、**住宅/商宽/机房 IDC** 及 **原生/广播 IP**，点击评分环展开透明扣分明细。
- **AI 节点可用性**：并发探测 Claude、ChatGPT、Gemini、Grok、OpenRouter，哪个先返回就先显示，同时识别 AI 分流一致性。
- **全链路防泄露巡检**：一站式排查 DNS 泄露（可展开解析器）、UDP/STUN 泄露、IPv6 偷跑、透明代理头泄露、6 源 DNSBL 黑名单与网卡 DNS 残留。
- **主流代理零配置联动**：自动识别 Windows / macOS / Ubuntu 下的系统代理、TUN 网卡与 Clash / Mihomo 控制器，支持**一键切线、择优节点、换线自动清 DNS 缓存**与高危自动熔断。
- **Apple 浅色极简 · 轻量免安装**：纯 Go + 系统原生 WebView，无 Electron 臃肿体积、无常驻重动效；支持浅色 / 深色 / 跟随系统与五种界面语言（简体、繁體、English、日本語、한국어）。

---

## 下载使用（免安装）

前往 [**Releases 页面**](https://github.com/GCUSMS-AI-ProJect/ip/releases/latest) 下载对应平台便携包，解压或双击即可运行：

| 平台 | 文件 | 使用方式 |
| --- | --- | --- |
| **macOS (Apple Silicon & Intel)** | `LumaIP-macOS-Universal.zip` | 解压后直接双击 `LumaIP.app` 运行（免安装，另提供 `.dmg`） |
| **Ubuntu 22.04 / 24.04+ (x64)** | `LumaIP-Ubuntu-amd64.tar.gz` | 解压后直接运行 `./LumaIP`（免安装，另提供单文件 `LumaIP-Ubuntu-amd64`） |
| **Windows 10 / 11 (x64)** | `LumaIP-Windows-amd64.exe` | 单文件便携版，双击即用（需系统自带 WebView2） |

> **首次运行提示**（开源项目未购置商业签名证书）：
> - **macOS**：若提示“无法验证开发者”，右键 `LumaIP.app` 点击「打开」，或在终端执行 `xattr -cr LumaIP.app`。
> - **Ubuntu**：若使用最小化系统缺少运行库，执行 `sudo apt install -y libwebkit2gtk-4.1-0` 即可直接运行（桌面版默认已自带）。
> - **Windows**：若弹出 SmartScreen 提示，点击「更多信息 → 仍要运行」即可。
> - 在线网页版检测：https://ip.workstudioai.top

---

## Star History

<a href="https://star-history.com/#GCUSMS-AI-ProJect/ip&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=GCUSMS-AI-ProJect/ip&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=GCUSMS-AI-ProJect/ip&type=Date" />
    <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=GCUSMS-AI-ProJect/ip&type=Date" />
  </picture>
</a>
