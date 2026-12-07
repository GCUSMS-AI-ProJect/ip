<div align="center">
  <img src="build/appicon.png" width="84" height="84" alt="LumaIP Logo" />
  <h1>LumaIP</h1>
  <p><strong>轻量跨平台代理安全与 AI 网络环境监测伴侣</strong></p>

  <p>
    <a href="https://github.com/GCUSMS-AI-ProJect/ip/releases/latest">
      <img src="https://img.shields.io/github/v/release/GCUSMS-AI-ProJect/ip?style=flat-square&color=0a84ff&label=Release" alt="Release" />
    </a>
    <img src="https://img.shields.io/badge/Windows-10%20%2F%2011-0078D6?style=flat-square&logo=windows&logoColor=white" alt="Windows 10/11" />
    <img src="https://img.shields.io/badge/macOS-Universal-000000?style=flat-square&logo=apple&logoColor=white" alt="macOS Universal" />
    <img src="https://img.shields.io/badge/Go-Wails%20v2-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go + Wails" />
    <a href="https://ip.workstudioai.top">
      <img src="https://img.shields.io/badge/Web-ip.workstudioai.top-30d158?style=flat-square" alt="Website" />
    </a>
  </p>
</div>

---

## 界面预览

<div align="center">
  <img src="docs/preview-main.png" width="320" alt="LumaIP 主界面" />
  &nbsp;&nbsp;&nbsp;
  <img src="docs/preview-defense.png" width="320" alt="LumaIP 主动防御设置" />
</div>

---

## 核心功能

- **出口 IP 与健康评分**：实时识别出口 IP、国家旗帜、ASN 归属与健康度评分，支持一键隐藏/复制与固定可信 IP。
- **AI 节点可用性**：并发探测 Claude、ChatGPT、Gemini、Grok、OpenRouter 连通状态与延迟，识别是否分流。
- **安全与泄露防线**：一站式排查 DNS 泄露、UDP/STUN 泄露、本地宽带 IPv6 偷跑及 6 源 DNSBL 黑名单。
- **主动防御联动**：支持安全敏感度档位（严苛/标准/宽松）、安全地区白名单、AI 分流一致性检查，以及 Clash / Mihomo 自动断连与切线。
- **轻量原生体验**：单文件免安装、托盘常驻、深浅色自适应，内置中英文双语切换。

---

## 下载安装

前往 [**Releases 页面**](https://github.com/GCUSMS-AI-ProJect/ip/releases/latest) 下载对应系统版本：

| 平台 | 文件 | 说明 |
| --- | --- | --- |
| **Windows 10 / 11 (x64)** | `LumaIP-Windows-amd64.exe` | 单文件便携版，双击即用（需系统自带 WebView2） |
| **macOS (Apple Silicon / Intel)** | `LumaIP-macOS-Universal.dmg` | 通用架构，拖入 Applications 即可 |

> 在线网页版检测：https://ip.workstudioai.top
