<div align="center">
  <img src="build/appicon.png" width="84" height="84" alt="LumaIP Logo" />
  <h1>LumaIP · 棱镜</h1>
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

<table align="center">
  <tr>
    <td align="center"><img src="docs/preview-main.png" width="300" alt="LumaIP 主界面" /><br /><sub>主界面：出口 IP、评分与 AI 节点逐个返回</sub></td>
    <td align="center"><img src="docs/preview-how.png" width="300" alt="检测原理" /><br /><sub>检测原理：每项检测怎么做、本次结果</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/preview-settings.png" width="300" alt="常规设置" /><br /><sub>常规：窗口透明度、五种界面语言</sub></td>
    <td align="center"><img src="docs/preview-defense.png" width="300" alt="主动防御设置" /><br /><sub>防御：敏感度、自动断连、允许地区（国旗）</sub></td>
  </tr>
</table>

---

## 核心功能

- **出口 IP 血统与可解释评分**：实时识别出口 IP、国家旗帜、ASN、**住宅/商宽/机房 IDC** 及 **原生/广播 IP** 标签，点击健康分圆球可展开透明扣分明细。
- **AI 节点可用性**：经当前代理探测 Claude、ChatGPT、Gemini、Grok、OpenRouter，哪个先返回就先显示；慢节点等足 8 秒、快速失败自动重试一次，并标出不可达原因（超时 / 连接中断 / 解析失败等），同时识别分流一致性。
- **检测原理一目了然**：主页 ⓘ 按钮打开说明窗口，逐项解释每项检测的方法、本次各站点结果，以及受限地区（国旗 + 名称）。
- **全链路防泄露巡检**：一站式排查 DNS 泄露（可展开全部解析器）、UDP/STUN 泄露、本地宽带 IPv6 偷跑、透明代理头泄露、6 源 DNSBL 黑名单与网卡 DNS 残留。
- **主流代理零配置联动**：自动识别 Clash Verge Rev（含服务模式管道）、Sparkle / Mihomo Party、FlClash、Hiddify、ClashX 等控制器，支持**一键切线、择优节点、换线自动清 DNS 缓存**与高危自动熔断。
- **轻量原生体验**：单文件免安装、托盘常驻、窗口置顶、`Alt + L` 快捷唤出、自动检查更新。
- **通透界面**：窗口可透明（30%–100% 滑动调节），边框随实时评分变色并向外柔和发光；深浅色自适应。
- **五种界面语言**：简体中文、繁體中文、English、日本語、한국어。
- **账号（可选）**：不登录也能使用本地检测；登录后解锁云端纯净度评分、DNS 与黑名单研判，并可在个人主页编辑资料、常用 AI 标签和修改密码。

---

## 下载安装

前往 [**Releases 页面**](https://github.com/GCUSMS-AI-ProJect/ip/releases/latest) 下载对应系统版本：

| 平台 | 文件 | 说明 |
| --- | --- | --- |
| **Windows 10 / 11 (x64)** | `LumaIP-Windows-amd64.exe` | 单文件便携版，双击即用（需系统自带 WebView2） |
| **macOS (Apple Silicon / Intel)** | `LumaIP-macOS-Universal.dmg` | 通用架构，拖入 Applications 即可 |

> **首次运行提示**（开源软件未购置商业签名证书）：
> - **Windows**：若弹出 SmartScreen 蓝屏拦截，点击「更多信息 → 仍要运行」即可。
> - **macOS**：若提示“无法验证开发者”，请右键应用图标点击「打开」，或在终端执行 `xattr -cr /Applications/LumaIP.app`。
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
