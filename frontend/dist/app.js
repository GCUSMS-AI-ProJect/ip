(function () {
  const $ = (id) => document.getElementById(id);
  const goApp = () => window.go?.main?.App;
  // Escape untrusted text (Clash node names, backend messages) before HTML interpolation.
  const escapeHtml = (v) =>
    String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);

  const I18N = {
    zh: {
      syncSteps: ["正在测速 AI 节点…", "正在检查 DNS 解析…", "正在检查 UDP / IPv6…", "正在获取云端研判…"],
      accountLogin: "登录",
      accountTip: "登录 / 注册",
      accountTipAuthed: (e) => `已登录：${e}`,
      scorePopLogin: "登录后查看完整评分明细",
      guardLive: "实时守护中",
      checkErr: "检测异常",
      checkedIn: (x) => `检测耗时 ${x}`,
      localSub: "本地检测",
      localLabel: "本地",
      needsLogin: "需登录",
      cloudOnly: "需云端",
      localPartial: "部分可用",
      scoreNeedsCloud: "登录后显示纯净度评分与扣分明细",
      localCtaLogin: "登录 / 注册",
      localCtaRetry: "重试",
      noticeLogin: "登录后可查看 IP 纯净度评分、DNS 泄露与黑名单检测",
      noticeCloud: "云端研判暂不可达，当前仅显示本地检测结果",
      proxySysTun: (a, i) => `系统代理 (${a}) + TUN (${i})`,
      proxySys: (a) => `系统代理 · ${a}`,
      proxyTun: (i) => `TUN 虚拟网卡 · ${i}`,
      proxyDirect: "直连（未检测到系统代理）",
      syncedAt: "同步于",
      waitSync: "等待首次同步",
      currentIp: "当前出口 IP",
      detecting: "检测中...",
      detectingGeo: "正在识别归属地...",
      detectingProxy: "正在检测本机代理环境...",
      checkFail: "检测失败",
      checkNet: "请检查网络连接",
      errLabel: "异常",
      unknownLoc: "未知地区",
      gradeGood: "健康",
      gradeOk: "良好",
      gradeWarn: "留意",
      gradeBad: "高危",
      pinIp: "固定IP",
      pinnedIp: "已固定",
      switchNode: "换条线路",
      killConn: "立即断连",
      guardSafe: "主动防御守护中",
      aiAvail: "AI 节点可用性",
      aiSplitOn: "AI 分流生效",
      aiSplitSame: "统一出口",
      unreachable: "不可达",
      restricted: "受限",
      usable: "可用",
      privacyHead: "安全与泄露防线",
      allPassed: "全部通过",
      noticeCount: (n) => `${n} 项留意`,
      riskCount: (n) => `${n} 项风险`,
      dnsLeak: "DNS 泄露",
      udpLeak: "UDP / STUN 泄露",
      ipv6Leak: "IPv6 偷跑",
      ipv6Off: "已关闭",
      ipv6Leaking: "偷跑",
      proxyHdrLeak: "代理头泄露",
      proxyHdrClean: "无泄露",
      proxyHdrBad: "存在泄露",
      dnsbl: "DNSBL 黑名单",
      domesticExit: "国内分流出口",
      leakingCross: "存在跨区泄露",
      safeText: "安全",
      noResolver: "未探测到解析器",
      leakPrefix: "泄露",
      noLeak: "未泄露",
      ipv4Only: "仅支持 IPv4",
      listedCount: (n) => `命中 ${n} 项`,
      cleanCount: (n) => `干净 (0/${n})`,
      globalProxy: "走全局代理",
      riskBannerTitle: "当前风险提示",
      back: "‹ 返回",
      settingsTitle: "偏好设置",
      navGeneral: "常规",
      navGuard: "防御",
      navNetwork: "连接",
      navSupport: "喝咖啡",
      navAbout: "关于",
      navAccount: "账号",
      betaBadge: "内测通道",
      betaActiveTitle: "已加入内测优化版",
      betaActivePill: "已激活",
      betaNoteTitle: "账号状态",
      betaNoteSub: "已开启完整云端研判；退出登录后仅保留本地检测",
      toastBetaJoined: "已登录",
      aboutVersion: "版本 v1.3.0",
      aboutTagline: "轻量跨平台代理安全与 AI 环境监测伴侣",
      aboutAuthor: "作者 GitHub",
      aboutRepo: "项目主页",
      aboutWeb: "在线官网",
      aboutFoot: "© 2026 LumaIP · 免费开源",
      aboutAccount: "当前登录邮箱",
      logoutBtn: "退出登录",
      toastLoggedOut: "已退出登录",
      authTitle: "登录 LumaIP",
      authSub: "登录后同步你的个人资料，并解锁完整的云端研判（IP 纯净度、DNS 泄露与黑名单检测）",
      authTabReg: "注册",
      authTabLogin: "登录",
      authAccountLbl: "用户名或邮箱",
      authEmailLbl: "邮箱",
      authPassLbl: "密码",
      authPassPh: "至少 6 位密码",
      authNickLbl: "用户名",
      authNickPh: "留空默认使用邮箱前缀",
      authSubmitReg: "注册",
      authSubmitLogin: "登录",
      authWorking: "正在验证...",
      acctTitle: "账号",
      acctBack: "‹ 返回",
      pfHeadInfo: "个人资料",
      pfNick: "用户名",
      pfEmail: "邮箱",
      pfEmailPh: "补充你的常用邮箱",
      pfTags: "常用 AI",
      pfTagsMeta: (n) => (n ? `已选 ${n} 个 · 仅作展示` : "点击选择，仅作展示"),
      pfSave: "保存资料",
      pfSaving: "正在保存...",
      pfSaved: "资料已保存并同步",
      pfSignedIn: "已登录",
      pfLocalOnly: "仅本机",
      pwHead: "密码",
      pwOld: "当前密码",
      pwNew: "新密码",
      pwNewPh: "至少 6 位",
      pwConfirm: "确认新密码",
      pwSave: "修改密码",
      pwSaving: "正在修改...",
      pwMismatch: "两次输入的新密码不一致",
      pwChanged: "密码已修改",
      authNeedAccount: "请输入用户名或邮箱",
      clashAutoHint: "支持自动探测",
      clashFoundHint: (api) => api.startsWith("pipe://") ? "已自动识别 Clash 管道" : api.startsWith("unix://") ? "已自动识别 Clash Socket" : `已自动识别 ${api.replace("http://", "")}`,
      clashApiPh: "留空自动扫描 9090 / 9097 等常见端口",
      autostartTitle: "开机自动启动",
      autostartSub: "静默常驻托盘，实时守护代理环境",
      intervalTitle: "自动同步间隔",
      intervalSub: "后台自动检测频率",
      themeTitle: "外观主题",
      themeSub: "实时切换深浅色",
      opacityTitle: "窗口透明度",
      opacitySub: "透过软件看到背后的屏幕",
      opacitySolid: "不透明",
      themeSystem: "跟随系统",
      themeLight: "浅色",
      themeDark: "深色",
      langTitle: "界面语言",
      langSub: "切换界面语言",
      sec15: "15 秒",
      sec30: "30 秒",
      min1: "1 分钟",
      min2: "2 分钟",
      notifyTitle: "网络有风险时弹窗提醒",
      notifySub: "线路变了、IP 不干净或泄露真实位置时提醒你，不影响正常上网",
      sensTitle: "安全敏感度",
      sensSub: "低于警戒分触发防御",
      sensStrict: "严苛 80",
      sensStd: "标准 65",
      sensRelax: "宽松 50",
      killTitle: "危险时自动断连（防 AI 封号）",
      killSub: "代理掉回国内时立刻断开连接，防止暴露真实位置（网页会短暂断一下）",
      autoSwitchTitle: "线路不安全时自动帮你换一条",
      autoSwitchSub: "当前节点被拉黑或用不了 AI 时自动切线路（需使用 Clash / Mihomo）",
      ipv6Title: "IPv6 偷跑检测",
      ipv6Sub: "防止国内宽带公网 IPv6 绕过代理裸奔，泄露真实位置",
      regionsTitle: "只允许指定安全地区",
      regionsSub: "飘出所选地区时提醒",
      regAny: "不限",
      aiSplitTitle: "AI 分流一致性检查",
      aiSplitSub: "Claude / ChatGPT / Grok 走了不同线路时提醒你",
      backupNodeTitle: "优先切换的备用线路名（选填）",
      backupNodePh: "填你最稳的节点名，不填就自动换下一条",
      clashApiTitle: "Clash / Mihomo 控制地址（可选）",
      clashSecretTitle: "Clash 控制密钥 Secret（可选）",
      clashSecretPh: "未设置密钥可留空",
      saveParams: "保存参数配置",
      coffeeTitle: "请小明喝咖啡",
      openWeb: "查看官网",
      toastCopied: "出口 IP 已复制",
      toastMaskOn: "已隐藏 IP",
      toastMaskOff: "已显示完整 IP",
      toastSaved: "参数配置已保存",
      toastSaveErr: "保存失败",
      toastSwitching: "正在帮你切换线路...",
      toastSwitched: (n) => `已切换到 ${n}`,
      toastKilled: "已断开当前所有代理连接",
      killConfirm: "再点一次确认",
      guardMore: (n) => `+${n}`,
      guardKinds: {
        ip_lock: "出口 IP 已变化",
        ip_lock_country: "出口跨国变化",
        ip_jump_country: "出口跨国跳变",
        ip_changed: "出口 IP 已切换",
        restricted_region: "出口落入受限地区",
        dns_leak: "DNS 泄露",
        udp_leak: "UDP 泄露真实 IP",
        ipv6_leak: "IPv6 偷跑",
        region_whitelist: "出口不在允许地区",
        dnsbl: "IP 命中黑名单",
        low_score: "健康分过低",
        ai_split: "AI 出口不一致",
        local_dns: "本机 DNS 有隐患",
        env_proxy: "终端可能直连",
        timezone: "时区不一致",
        proxy_header: "代理头泄露",
        strict_native: "非原生住宅 IP",
      },
      toastPinned: (ip) => `已记住当前 IP: ${ip}`,
      toastUnpinned: "已取消固定 IP",
      toastLang: "已切换为中文",
      tipMask: "隐藏 / 显示 IP",
      tipSync: "立即同步",
      tipSettings: "偏好设置",
      tipMin: "最小化",
      tipPin: "窗口置顶 (Alt+L 唤出)",
      tipClose: "隐藏到托盘",
      toastPinnedWin: "已置顶窗口",
      toastUnpinnedWin: "已取消窗口置顶",
      historyTitle: "最近变动记录",
      historyClear: "清空",
      historyEmpty: "暂无异常或线路变动记录",
      pickNode: "选择节点 ▾",
      quickSwitchHead: "快速切换 Clash 节点",
      pickPurest: "择优节点",
      pickingPurest: "正在择优…",
      toastPurestOk: (n, ms) => `已优选 ${n} (${ms}ms)`,
      hygieneHead: "环境纯净度维护（可选）",
      flushDnsBtn: "立即清 DNS",
      toastDnsFlushed: "本机 DNS 缓存已清理",
      localDnsTitle: "本机网卡 DNS 巡检",
      localDnsSub: "检测活跃网卡是否残留 114 / 223 / 本地路由器 DNS",
      autoFlushTitle: "换节点自动清 DNS 缓存",
      autoFlushSub: "切换 Clash 节点后自动刷新系统 DNS，避免旧 IP 残留",
      envProxyTitle: "终端绕过代理检测",
      envProxySub: "非 TUN 模式下提醒终端 / IDE 未配置代理环境变量",
      checkTzTitle: "时区一致性校验",
      checkTzSub: "系统时区与出口地区时区不一致时温和提醒（防强风控）",
      proxyHdrTitle: "透明代理头泄露检测",
      proxyHdrSub: "发现代理透传 Via / Forwarded 暴露真实地址时提醒",
      strictNativeTitle: "拒绝机房 / 广播 IP（高纯净）",
      strictNativeSub: "仅推荐原生住宅/商宽 IP，检测到机房或广播 IP 时提醒",
      scorePopTitle: "健康评分明细",
      scoreNoBreakdown: "暂无评分拆解明细",
      dnsDetailEmpty: "未探测到具体 DNS 解析器地址",
      typeRes: "住宅家宽",
      typeIsp: "商宽 ISP",
      typeDc: "机房 IDC",
      typeProxy: "代理节点",
      nativeIp: "原生 IP",
      broadcastIp: "广播 IP",
      noClashNodes: "未检测到 Clash 节点列表",
      updateLabel: "检查更新",
      updateClick: "点击检查 ›",
      updateChecking: "检查中...",
      updateLatest: (v) => `已是最新 ${v}`,
      updateAvail: (v) => `发现新版 ${v} · 下载 ›`,
      tipCopyIp: "点击复制 IP",
      tipLock: "记住当前好用的 IP，一旦线路偷偷变了立刻提醒你",
      tipSwitch: "通过 Clash 自动切到另一条安全线路",
      tipKill: "马上断开当前所有代理连接，防止暴露真实位置",
      tipHow: "检测规则",
      howTitle: "检测规则",
      howItemsHead: "检测项目",
      howIntro: "所有检测都从你的电脑发起，经过你当前的代理线路，模拟网站看到的你。结果反映的是检测那一刻的线路状况。",
      howItems: [
        { t: "出口 IP 与归属地", d: "通过当前代理访问 Cloudflare 的 /cdn-cgi/trace，读取 Cloudflare 看到的 IP 和国家。这就是各网站看到的你。" },
        { t: "AI 节点可用性", d: "经当前代理访问这 5 个网站：Claude、ChatGPT、Grok、OpenRouter 请求 Cloudflare 的 /cdn-cgi/trace（同时得到该站看到的出口 IP），Gemini 请求网站图标；不登录、不调用接口，哪个先返回就先显示。返回任意非 5xx 状态即为可达。延迟是包含代理转发和 TLS 握手的完整往返，超过 800 ms 标为橙色。每次请求最多等 8 秒：等满仍无响应判为超时；连接被中断这类快速失败会换新连接重试一次，两次都失败才判为不可达。" },
        { t: "为什么有时可达、有时不可达", d: "这项检测反映的是那一刻节点的状况。节点抖动、连接被掐断或高峰拥堵时，请求可能超时。所有站点同时不可达，通常是节点或网络的问题，而不是网站本身；连续多次不可达才值得换节点。" },
        { t: "AI 分流一致性", d: "分别读取 claude.ai、chatgpt.com、grok.com、openrouter.ai 看到的出口 IP。不一致说明分流规则把它们送到了不同线路。" },
        { t: "DNS 泄露", d: "经当前代理解析专用检测域名（edns.ip-api.com），查看实际发起查询的 DNS 服务器。服务器所在国家与出口不一致即视为泄露。" },
        { t: "UDP / STUN 泄露", d: "向 Cloudflare 和 Google 的公共 STUN 服务器发送 UDP 请求（与 WebRTC 相同的方式）。返回的公网 IP 与出口 IP 不同，说明 UDP 流量绕过了代理。" },
        { t: "IPv6 偷跑", d: "不经代理直接尝试 IPv6 连接。若本机的公网 IPv6 能直接上网，流量就可能绕开只代理 IPv4 的节点。" },
        { t: "国内分流出口", d: "不经代理访问国内 IP 查询服务（myip.ipip.net），显示国内网站看到的地址，用来确认国内外分流是否生效。" },
        { t: "纯净度评分、黑名单与代理头（需登录）", d: "由 LumaIP 云端结合 IP 类型库、6 个 DNSBL 黑名单和请求头检查计算，登录后显示扣分明细。上传的只有检测结果，不含浏览记录。" },
      ],
      howNowHead: "本次 AI 节点结果",
      howNowEmpty: "等待首次检测完成",
      howRegionsHead: "受限地区",
      howRegionsSub: "出口落在这些地区时判为高风险：Claude、ChatGPT、Gemini 在这里不提供服务，容易触发风控。",
      howClose: "知道了",
      reasons: { timeout: "超时", refused: "连接被拒绝", reset: "连接被中断", dns: "域名解析失败", tls: "TLS 握手失败", http_5xx: "服务器错误", error: "网络错误" },
      reachRetried: "首次失败，重试后可达",
      reachFirst: "一次成功",
      unreachTip: (r) => `不可达：${r}`,
    },
    en: {
      syncSteps: ["Testing AI endpoints…", "Checking DNS…", "Checking UDP / IPv6…", "Fetching cloud analysis…"],
      accountLogin: "Sign in",
      accountTip: "Sign in / Register",
      accountTipAuthed: (e) => `Signed in: ${e}`,
      scorePopLogin: "Sign in for the full score breakdown",
      guardLive: "Live Guard",
      checkErr: "Check Error",
      checkedIn: (x) => `checked in ${x}`,
      localSub: "Local check",
      localLabel: "Local",
      needsLogin: "Sign in",
      cloudOnly: "Cloud only",
      localPartial: "Partial",
      scoreNeedsCloud: "Sign in to see the purity score and its breakdown",
      localCtaLogin: "Sign in",
      localCtaRetry: "Retry",
      noticeLogin: "Sign in to see the IP purity score, DNS leak and blacklist checks",
      noticeCloud: "Cloud analysis is unreachable; showing local checks only",
      proxySysTun: (a, i) => `System proxy (${a}) + TUN (${i})`,
      proxySys: (a) => `System proxy · ${a}`,
      proxyTun: (i) => `TUN adapter · ${i}`,
      proxyDirect: "Direct (no system proxy)",
      syncedAt: "Synced",
      waitSync: "Waiting for sync",
      currentIp: "Current Exit IP",
      detecting: "Detecting...",
      detectingGeo: "Resolving location...",
      detectingProxy: "Detecting local proxy...",
      checkFail: "Check Failed",
      checkNet: "Please check your network",
      errLabel: "Error",
      unknownLoc: "Unknown Location",
      gradeGood: "Healthy",
      gradeOk: "Good",
      gradeWarn: "Caution",
      gradeBad: "Risk",
      pinIp: "Pin IP",
      pinnedIp: "Pinned",
      switchNode: "Switch",
      killConn: "Kill",
      guardSafe: "Active Defense Ready",
      aiAvail: "AI Availability",
      aiSplitOn: "Split Routing",
      aiSplitSame: "Single Exit",
      unreachable: "Offline",
      restricted: "Blocked",
      usable: "Ready",
      privacyHead: "Privacy & Leaks",
      allPassed: "All Passed",
      noticeCount: (n) => `${n} Notice${n > 1 ? "s" : ""}`,
      riskCount: (n) => `${n} Risk${n > 1 ? "s" : ""}`,
      dnsLeak: "DNS Leak",
      udpLeak: "UDP / STUN Leak",
      ipv6Leak: "IPv6 Leak",
      ipv6Off: "Disabled",
      ipv6Leaking: "Leaking",
      proxyHdrLeak: "Proxy Header",
      proxyHdrClean: "Clean",
      proxyHdrBad: "Leaking",
      dnsbl: "DNSBL Blacklist",
      domesticExit: "Domestic Exit",
      leakingCross: "Cross-Region Leak",
      safeText: "Safe",
      noResolver: "No Resolver",
      leakPrefix: "Leak",
      noLeak: "No Leak",
      ipv4Only: "IPv4 Only",
      listedCount: (n) => `${n} Listed`,
      cleanCount: (n) => `Clean (0/${n})`,
      globalProxy: "Global Proxy",
      riskBannerTitle: "Active Alerts",
      back: "‹ Back",
      settingsTitle: "Preferences",
      navGeneral: "General",
      navGuard: "Guard",
      navNetwork: "Proxy",
      navSupport: "Coffee",
      navAbout: "About",
      navAccount: "Account",
      betaBadge: "Beta Access",
      betaActiveTitle: "Beta Channel Active",
      betaActivePill: "Active",
      betaNoteTitle: "Account Status",
      betaNoteSub: "Full cloud analysis enabled; signing out keeps local checks only",
      toastBetaJoined: "Signed in",
      aboutVersion: "Version v1.3.0",
      aboutTagline: "Lightweight Proxy Guard & AI Network Monitor",
      aboutAuthor: "Author GitHub",
      aboutRepo: "Repository",
      aboutWeb: "Website",
      aboutFoot: "© 2026 LumaIP · Free & Open Source",
      aboutAccount: "Signed-in Email",
      logoutBtn: "Sign Out",
      toastLoggedOut: "Signed out",
      authTitle: "Sign in to LumaIP",
      authSub: "Sign in to sync your profile and unlock the full cloud analysis (IP purity, DNS leak and blacklist checks).",
      authTabReg: "Register",
      authTabLogin: "Sign In",
      authAccountLbl: "Username or email",
      authEmailLbl: "Email",
      authPassLbl: "Password",
      authPassPh: "At least 6 characters",
      authNickLbl: "Username",
      authNickPh: "Defaults to your email name",
      authSubmitReg: "Create account",
      authSubmitLogin: "Sign In",
      authWorking: "Verifying...",
      acctTitle: "Account",
      acctBack: "‹ Back",
      pfHeadInfo: "Profile",
      pfNick: "Username",
      pfEmail: "Email",
      pfEmailPh: "Add your email",
      pfTags: "Favourite AI",
      pfTagsMeta: (n) => (n ? `${n} selected · display only` : "Tap to select · display only"),
      pfSave: "Save profile",
      pfSaving: "Saving...",
      pfSaved: "Profile saved and synced",
      pfSignedIn: "Signed in",
      pfLocalOnly: "This device",
      pwHead: "Password",
      pwOld: "Current password",
      pwNew: "New password",
      pwNewPh: "At least 6 characters",
      pwConfirm: "Confirm new password",
      pwSave: "Change password",
      pwSaving: "Changing...",
      pwMismatch: "The new passwords do not match",
      pwChanged: "Password changed",
      authNeedAccount: "Please enter your username or email",
      clashAutoHint: "Auto-detect enabled",
      clashFoundHint: (api) => api.startsWith("pipe://") ? "Detected Clash Pipe" : api.startsWith("unix://") ? "Detected Clash Socket" : `Detected ${api.replace("http://", "")}`,
      clashApiPh: "Auto-scans 9090 / 9097 etc. if blank",
      autostartTitle: "Launch at Startup",
      autostartSub: "Stay silently in tray to guard your proxy",
      intervalTitle: "Sync Interval",
      intervalSub: "Background auto-check frequency",
      themeTitle: "Appearance",
      themeSub: "Switch Light / Dark mode",
      opacityTitle: "Window Opacity",
      opacitySub: "See the screen behind the app",
      opacitySolid: "Solid",
      themeSystem: "System",
      themeLight: "Light",
      themeDark: "Dark",
      langTitle: "Language",
      langSub: "Interface language",
      sec15: "15s",
      sec30: "30s",
      min1: "1m",
      min2: "2m",
      notifyTitle: "Alert on Risk or IP Change",
      notifySub: "Notify when IP drifts, leaks, or hits blacklist (no disruption)",
      sensTitle: "Defense Sensitivity",
      sensSub: "Alert below score threshold",
      sensStrict: "Strict 80",
      sensStd: "Std 65",
      sensRelax: "Relax 50",
      killTitle: "Auto Kill-Switch on Critical Risk",
      killSub: "Drop Clash connections if proxy falls back to CN (brief reconnect)",
      autoSwitchTitle: "Auto-Switch Node on Dirty IP",
      autoSwitchSub: "Switch to backup node if blacklisted or AI blocked (Clash/Mihomo)",
      ipv6Title: "IPv6 Leak Detection",
      ipv6Sub: "Detect local ISP IPv6 bypassing IPv4 proxy and exposing location",
      regionsTitle: "Allowed Safe Regions",
      regionsSub: "Alert if exit leaves selected regions",
      regAny: "Any",
      aiSplitTitle: "AI Split-Routing Consistency",
      aiSplitSub: "Alert if Claude / ChatGPT / Grok use different exit IPs",
      backupNodeTitle: "Preferred Backup Node (Optional)",
      backupNodePh: "Node name (leave blank to pick next)",
      clashApiTitle: "Clash / Mihomo Controller URL",
      clashSecretTitle: "Clash Secret (Optional)",
      clashSecretPh: "Leave blank if no secret",
      saveParams: "Save Parameters",
      coffeeTitle: "Buy Xiaoming a Coffee",
      openWeb: "Website",
      toastCopied: "Exit IP copied",
      toastMaskOn: "IP hidden",
      toastMaskOff: "IP visible",
      toastSaved: "Parameters saved",
      toastSaveErr: "Save failed",
      toastSwitching: "Switching node...",
      toastSwitched: (n) => `Switched to ${n}`,
      toastKilled: "Active connections closed",
      killConfirm: "Click again",
      guardMore: (n) => `+${n}`,
      guardKinds: {
        ip_lock: "Exit IP changed",
        ip_lock_country: "Exit moved country",
        ip_jump_country: "Cross-country IP jump",
        ip_changed: "Exit IP switched",
        restricted_region: "Restricted exit region",
        dns_leak: "DNS leak",
        udp_leak: "UDP leaks real IP",
        ipv6_leak: "IPv6 bypass leak",
        region_whitelist: "Region not allowed",
        dnsbl: "IP blacklisted",
        low_score: "Low health score",
        ai_split: "AI exits differ",
        local_dns: "Local DNS risk",
        env_proxy: "Terminal may bypass proxy",
        timezone: "Timezone mismatch",
        proxy_header: "Proxy header leak",
        strict_native: "Not native residential IP",
      },
      toastPinned: (ip) => `Pinned IP: ${ip}`,
      toastUnpinned: "IP unpinned",
      toastLang: "Switched to English",
      tipMask: "Hide / Show IP",
      tipSync: "Sync Now",
      tipSettings: "Preferences",
      tipMin: "Minimize",
      tipPin: "Always on Top (Alt+L)",
      tipClose: "Hide to Tray",
      toastPinnedWin: "Pinned on top",
      toastUnpinnedWin: "Unpinned window",
      historyTitle: "Recent Events",
      historyClear: "Clear",
      historyEmpty: "No alerts or IP changes yet",
      pickNode: "Pick Node ▾",
      quickSwitchHead: "Switch Clash Node",
      pickPurest: "Best Node",
      pickingPurest: "Testing nodes...",
      toastPurestOk: (n, ms) => `Selected ${n} (${ms}ms)`,
      hygieneHead: "IP Purity Hygiene (Optional)",
      flushDnsBtn: "Flush DNS",
      toastDnsFlushed: "Local DNS cache flushed",
      localDnsTitle: "Local NIC DNS Audit",
      localDnsSub: "Detect domestic/router DNS left on active adapters",
      autoFlushTitle: "Auto Flush DNS on Switch",
      autoFlushSub: "Clear stale OS DNS cache automatically after switching nodes",
      envProxyTitle: "Terminal Bypass Check",
      envProxySub: "Warn if CLI/IDE proxy env vars are unset in non-TUN mode",
      checkTzTitle: "Timezone Alignment Check",
      checkTzSub: "Alert if system timezone differs from exit IP timezone",
      proxyHdrTitle: "Proxy Header Leak Check",
      proxyHdrSub: "Alert if proxy leaks Via / Forwarded headers",
      strictNativeTitle: "Native Residential Only",
      strictNativeSub: "Warn if exit IP is datacenter (IDC) or broadcast IP",
      scorePopTitle: "Score Breakdown",
      scoreNoBreakdown: "No breakdown data yet",
      dnsDetailEmpty: "No DNS resolver IPs detected",
      typeRes: "Residential",
      typeIsp: "ISP",
      typeDc: "Datacenter",
      typeProxy: "Proxy",
      nativeIp: "Native IP",
      broadcastIp: "Broadcast IP",
      noClashNodes: "No Clash nodes detected",
      updateLabel: "Check Updates",
      updateClick: "Check ›",
      updateChecking: "Checking...",
      updateLatest: (v) => `Up to date ${v}`,
      updateAvail: (v) => `New ${v} · Download ›`,
      tipCopyIp: "Click to copy IP",
      tipLock: "Pin current IP and alert immediately if it drifts",
      tipSwitch: "Switch to a backup node via Clash/Mihomo",
      tipKill: "Close all active Clash connections immediately",
      tipHow: "Check rules",
      howTitle: "Check rules",
      howItemsHead: "What we check",
      howIntro: "Every check starts on your computer and goes through your current proxy route, so it sees you the way websites do. Results reflect the route at the moment of the check.",
      howItems: [
        { t: "Exit IP and location", d: "Requests Cloudflare's /cdn-cgi/trace through the current proxy and reads the IP and country Cloudflare sees. This is how websites see you." },
        { t: "AI node availability", d: "Contacts the 5 sites through the current proxy: Claude, ChatGPT, Grok and OpenRouter via Cloudflare's /cdn-cgi/trace (which also gives the exit IP each site sees), Gemini via its favicon. No sign-in, no API calls; each result shows as soon as it arrives. Any non-5xx status counts as reachable. Latency is the full round trip including the proxy hop and TLS handshake; above 800 ms it turns orange. Each request waits up to 8 s; no answer by then is a timeout. Fast failures such as a dropped connection are retried once on a fresh connection, and only two failures mark a site unreachable." },
        { t: "Why a site is sometimes unreachable", d: "This check reflects the node at that moment. Jitter, dropped connections or peak-hour congestion can make a request time out. If every site fails at once, the node or network is usually the cause, not the sites. Switch nodes only when failures repeat over several checks." },
        { t: "AI routing consistency", d: "Reads the exit IP seen by claude.ai, chatgpt.com, grok.com and openrouter.ai. Different IPs mean your routing rules send them over different lines." },
        { t: "DNS leak", d: "Resolves a dedicated test domain (edns.ip-api.com) through the current proxy to find which DNS server actually asked. A server in a different country from your exit counts as a leak." },
        { t: "UDP / STUN leak", d: "Sends UDP requests to Cloudflare's and Google's public STUN servers, the same way WebRTC does. A public IP different from your exit means UDP traffic bypasses the proxy." },
        { t: "IPv6 bypass", d: "Tries an IPv6 connection without the proxy. If your machine's public IPv6 reaches the internet directly, traffic can bypass a node that only proxies IPv4." },
        { t: "Domestic split exit", d: "Requests a China-based IP service (myip.ipip.net) without the proxy, showing the address domestic sites see, to confirm split routing works." },
        { t: "Purity score, blacklists and proxy headers (sign-in)", d: "Computed by the LumaIP cloud from an IP-type database, 6 DNSBL blacklists and header checks; the breakdown appears after sign-in. Only check results are uploaded, never browsing history." },
      ],
      howNowHead: "AI node results this round",
      howNowEmpty: "Waiting for the first check",
      howRegionsHead: "Restricted regions",
      howRegionsSub: "An exit in these regions is high risk: Claude, ChatGPT and Gemini are not offered there and accounts get flagged easily.",
      howClose: "Got it",
      reasons: { timeout: "timed out", refused: "connection refused", reset: "connection dropped", dns: "DNS lookup failed", tls: "TLS handshake failed", http_5xx: "server error", error: "network error" },
      reachRetried: "Failed once, reachable on retry",
      reachFirst: "First try",
      unreachTip: (r) => `Unreachable: ${r}`,
    },
  };

  // Traditional Chinese, Japanese and Korean live in i18n-extra.js. Each starts from a complete
  // dictionary (zh or en) so a missing key never shows up blank.
  const EXTRA = window.LUMA_I18N_EXTRA || {};
  I18N["zh-TW"] = { ...I18N.zh, ...(EXTRA["zh-TW"] || {}) };
  I18N.ja = { ...I18N.en, ...(EXTRA.ja || {}) };
  I18N.ko = { ...I18N.en, ...(EXTRA.ko || {}) };
  const LANGS = ["zh", "zh-TW", "en", "ja", "ko"];
  const LOCALES = { zh: "zh-CN", "zh-TW": "zh-TW", en: "en", ja: "ja", ko: "ko" };
  const curLang = () => (LANGS.includes(settings.language) ? settings.language : "zh");

  let settings = {
    backend_url: "https://ip.workstudioai.top",
    interval_seconds: 30,
    auto_start: false,
    notify_on_risk: true,
    mask_ip: false,
    theme: "system",
    language: "zh",
    clash_api: "http://127.0.0.1:9090",
    clash_secret: "",
    trusted_ip: "",
    auto_kill_switch: false,
    auto_switch_node: false,
    backup_node: "",
    min_health_score: 65,
    check_ipv6_leak: true,
    allowed_regions: [],
    check_ai_split: false,
    check_local_dns: true,
    auto_flush_dns: true,
    check_env_proxy: false,
    check_timezone: false,
    strict_native_ip: false,
    check_proxy_header: true,
    auth_token: "",
    user_email: "",
  };
  let authMode = "login";
  let lastReport = null;
  let lastGuard = null;
  let latestUpdateInfo = null;

  const t = () => I18N[curLang()];

  function applyLanguage() {
    const d = t();
    document.documentElement.lang = LOCALES[curLang()];

    const setText = (sel, val) => {
      const el = typeof sel === "string" && sel.startsWith("#") ? $(sel.slice(1)) : document.querySelector(sel);
      if (el) el.textContent = val;
    };
    const setTip = (id, val) => {
      const el = $(id);
      if (el) el.dataset.tip = val;
    };

    setTip("btn-mask", d.tipMask);
    setTip("btn-sync", d.tipSync);
    setTip("btn-settings", d.tipSettings);
    setTip("btn-pin", d.tipPin);
    setTip("btn-min", d.tipMin);
    setTip("btn-close", d.tipClose);
    setTip("ip-value", d.tipCopyIp);
    setTip("btn-lock-ip", d.tipLock);
    setTip("btn-switch-node", d.tipSwitch);
    setTip("btn-kill-conn", d.tipKill);

    setText(".hero-left .label-xs", d.currentIp);
    setText("#btn-switch-node", d.switchNode);
    setText("#btn-kill-conn", d.killConn);
    setText("#btn-open-web", d.openWeb);
    setText("#btn-back", d.back);
    setText(".settings-title", d.settingsTitle);
    setText("#footer-settings-lbl", d.settingsTitle);
    setText("#lbl-lang-title", d.langTitle);
    setText("#lbl-lang-sub", d.langSub);
    setText("#snav-lbl-general", d.navGeneral);
    setText("#snav-lbl-guard", d.navGuard);
    setText("#snav-lbl-network", d.navNetwork);
    setText("#snav-lbl-support", d.navSupport);
    setText("#snav-lbl-about", d.navAbout);
    setText("#snav-lbl-account", d.navAccount);
    setText("#beta-badge", d.betaBadge);
    setText("#lbl-beta-active", d.betaActiveTitle);
    setText("#pill-beta-on", d.betaActivePill);
    setText("#lbl-beta-note-title", d.betaNoteTitle);
    setText("#lbl-beta-note-sub", d.betaNoteSub);
    setText("#about-version", d.aboutVersion);
    setText("#about-tagline", d.aboutTagline);
    setText("#lbl-about-author", d.aboutAuthor);
    setText("#lbl-about-repo", d.aboutRepo);
    setText("#lbl-about-web", d.aboutWeb);
    setText("#lbl-about-update", d.updateLabel);
    if ($("val-about-update") && !latestUpdateInfo) $("val-about-update").textContent = d.updateClick;
    setText("#lbl-history-title", d.historyTitle);
    setText("#btn-clear-history", d.historyClear);
    setText("#btn-pick-backup", d.pickNode);
    setText("#node-pop-head", d.quickSwitchHead);
    setText("#pick-purest-label", d.pickPurest);
    setText("#lbl-hygiene-head", d.hygieneHead);
    setText("#btn-flush-dns", d.flushDnsBtn);
    setText("#lbl-localdns-title", d.localDnsTitle);
    setText("#lbl-localdns-sub", d.localDnsSub);
    setText("#lbl-autoflush-title", d.autoFlushTitle);
    setText("#lbl-autoflush-sub", d.autoFlushSub);
    setText("#lbl-envproxy-title", d.envProxyTitle);
    setText("#lbl-envproxy-sub", d.envProxySub);
    setText("#lbl-checktz-title", d.checkTzTitle);
    setText("#lbl-checktz-sub", d.checkTzSub);
    setText("#lbl-proxyhdr-title", d.proxyHdrTitle);
    setText("#lbl-proxyhdr-sub", d.proxyHdrSub);
    setText("#lbl-strictnative-title", d.strictNativeTitle);
    setText("#lbl-strictnative-sub", d.strictNativeSub);
    setText("#score-pop-title", d.scorePopTitle);
    setText("#about-foot", d.aboutFoot);
    setText("#lbl-about-account", d.aboutAccount);
    setText("#btn-logout", d.logoutBtn);
    setText("#auth-title", d.authTitle);
    setText("#auth-sub", d.authSub);
    setText("#auth-tab-reg", d.authTabReg);
    setText("#auth-tab-login", d.authTabLogin);
    setText("#lbl-auth-email", d.authEmailLbl);
    setText("#lbl-auth-pass", d.authPassLbl);
    setText("#lbl-auth-nick", d.authNickLbl);
    setText("#lbl-auth-account", d.authAccountLbl);
    setText("#acct-title", d.acctTitle);
    setText("#btn-account-back", d.acctBack);
    setText("#pf-head-info", d.pfHeadInfo);
    setText("#lbl-pf-nick", d.pfNick);
    setText("#lbl-pf-email", d.pfEmail);
    setText("#lbl-pf-tags", d.pfTags);
    setText("#btn-pf-save", d.pfSave);
    setText("#pf-head-pw", d.pwHead);
    setText("#lbl-pw-old", d.pwOld);
    setText("#lbl-pw-new", d.pwNew);
    setText("#lbl-pw-confirm", d.pwConfirm);
    setText("#btn-pw-save", d.pwSave);
    if ($("pf-email")) $("pf-email").placeholder = d.pfEmailPh;
    if ($("pw-new")) $("pw-new").placeholder = d.pwNewPh;
    renderAiTags();
    setAuthMode(authMode);
    if ($("auth-password")) $("auth-password").placeholder = d.authPassPh;
    if ($("auth-nickname")) $("auth-nickname").placeholder = d.authNickPh;
    if ($("btn-auth-submit")) $("btn-auth-submit").textContent = authMode === "login" ? d.authSubmitLogin : d.authSubmitReg;
    if ($("set-clash-api")) $("set-clash-api").placeholder = d.clashApiPh;
    const hintEl = $("clash-detect-hint");
    if (hintEl) {
      hintEl.textContent = lastReport?.proxy?.clash_api ? d.clashFoundHint(lastReport.proxy.clash_api) : d.clashAutoHint;
    }
    setText("#btn-save-settings", d.saveParams);
    setText(".coffee-title", d.coffeeTitle);
    setText("#risk-card .label-xs", d.riskBannerTitle);

    setText("#head-ai-title", d.aiAvail);
    setText("#head-privacy-title", d.privacyHead);

    const privTitles = document.querySelectorAll("#privacy-card .row-title");
    if (privTitles[0]) privTitles[0].textContent = d.dnsLeak;
    if (privTitles[1]) privTitles[1].textContent = d.udpLeak;
    if (privTitles[2]) privTitles[2].textContent = d.ipv6Leak;
    if (privTitles[3]) privTitles[3].textContent = d.proxyHdrLeak;
    if (privTitles[4]) privTitles[4].textContent = d.dnsbl;
    if (privTitles[5]) privTitles[5].textContent = d.domesticExit;

    // Settings view texts
    const genCard = document.querySelector("#spane-general .list-card");
    if (genCard) {
      const rows = genCard.querySelectorAll(".list-row");
      if (rows[0]) { rows[0].querySelector(".row-title").textContent = d.autostartTitle; rows[0].querySelector(".row-sub").textContent = d.autostartSub; }
      if (rows[1]) { rows[1].querySelector(".row-title").textContent = d.intervalTitle; rows[1].querySelector(".row-sub").textContent = d.intervalSub; }
      if (rows[2]) { rows[2].querySelector(".row-title").textContent = d.themeTitle; rows[2].querySelector(".row-sub").textContent = d.themeSub; }
    }
    setText("#lbl-notify-title", d.notifyTitle);
    setText("#lbl-notify-sub", d.notifySub);
    setText("#lbl-sens-title", d.sensTitle);
    setText("#lbl-sens-sub", d.sensSub);
    setText("#lbl-kill-title", d.killTitle);
    setText("#lbl-kill-sub", d.killSub);
    setText("#lbl-autoswitch-title", d.autoSwitchTitle);
    setText("#lbl-opacity-title", d.opacityTitle);
    setText("#lbl-opacity-sub", d.opacitySub);
    updateOpacityLabel();
    setText("#lbl-autoswitch-sub", d.autoSwitchSub);
    setText("#lbl-ipv6-title", d.ipv6Title);
    setText("#lbl-ipv6-sub", d.ipv6Sub);
    setText("#lbl-regions-title", d.regionsTitle);
    setText("#lbl-regions-sub", d.regionsSub);
    setText("#lbl-aisplit-title", d.aiSplitTitle);
    setText("#lbl-aisplit-sub", d.aiSplitSub);

    const sensBtns = document.querySelectorAll("#seg-sensitivity .seg-btn");
    const sensLabels = [d.sensStrict, d.sensStd, d.sensRelax];
    sensBtns.forEach((b, i) => { if (sensLabels[i]) b.textContent = sensLabels[i]; });

    // Region chips: flag + country name in the UI language ("any" has no flag).
    document.querySelectorAll("#region-chips .rchip").forEach((b) => {
      const cc = b.dataset.cc;
      b.innerHTML = cc
        ? `${renderFlagSvg(cc)}<span>${escapeHtml(countryName(cc, cc))}</span>`
        : `<span>${escapeHtml(d.regAny)}</span>`;
    });
    setText("#lbl-how-title", d.howTitle);
    const howBtn = $("btn-how");
    if (howBtn) { howBtn.title = d.tipHow; howBtn.setAttribute("aria-label", d.tipHow); }
    if (!$("how-overlay")?.classList.contains("hidden")) renderHowSheet();

    const netCard = document.querySelector("#spane-network .list-card");
    if (netCard) {
      const rows = netCard.querySelectorAll(".list-row");
      if (rows[0]) rows[0].querySelector(".row-title").textContent = d.backupNodeTitle;
      if (rows[1]) rows[1].querySelector(".row-title").textContent = d.clashApiTitle;
      if (rows[2]) rows[2].querySelector(".row-title").textContent = d.clashSecretTitle;
    }

    if ($("set-backup-node")) $("set-backup-node").placeholder = d.backupNodePh;
    if ($("set-clash-secret")) $("set-clash-secret").placeholder = d.clashSecretPh;

    const intBtns = document.querySelectorAll("#seg-interval .seg-btn");
    const intLabels = [d.sec15, d.sec30, d.min1, d.min2];
    intBtns.forEach((b, i) => { if (intLabels[i]) b.textContent = intLabels[i]; });

    const thBtns = document.querySelectorAll("#seg-theme .seg-btn");
    const thLabels = [d.themeSystem, d.themeLight, d.themeDark];
    thBtns.forEach((b, i) => { if (thLabels[i]) b.textContent = thLabels[i]; });

    if (lastReport) renderReport(lastReport);
    else {
      // Before the first report the placeholders are still the HTML defaults (Chinese).
      setText("#ip-value", d.detecting);
      setText("#geo-loc-text", d.detectingGeo);
      setText("#proxy-label", d.detectingProxy);
      setText("#footer-time", d.waitSync);
    }
    updateAuthGate(); // account pill / popover login text follow the language
    if (lastGuard) renderGuardStatus(lastGuard);
    setSegValue("seg-lang", curLang(), true);
    requestAnimationFrame(() => {
      updateSegThumb("seg-interval", true);
      updateSegThumb("seg-theme", true);
      updateSegThumb("seg-lang", true);
      updateSegThumb("seg-sensitivity", true);
    });
  }

  function showToast(msg) {
    const el = $("toast");
    if (!el) return;
    el.textContent = msg;
    el.classList.add("show");
    clearTimeout(el._t);
    el._t = setTimeout(() => el.classList.remove("show"), 1800);
  }

  function maskIp(ip) {
    if (!settings.mask_ip || !ip) return ip || "--";
    if (ip.includes(":")) {
      const p = ip.split(":");
      return p.slice(0, 2).join(":") + ":****";
    }
    const p = ip.split(".");
    return p.length === 4 ? `${p[0]}.${p[1]}.*.*` : ip;
  }

  function applyTheme(theme) {
    document.documentElement.setAttribute("data-theme", theme || "system");
  }

  // Window opacity (Preferences): the window itself is transparent, the panel and cards use this
  // alpha, so the screen behind the app shows through. 100 = solid.
  function opacityValue() {
    const v = Math.round(Number(settings.window_opacity));
    return v >= 30 && v <= 100 ? v : 85;
  }
  function updateOpacityLabel() {
    const v = opacityValue();
    const out = $("opacity-value");
    if (out) out.textContent = v >= 100 ? t().opacitySolid : `${v}%`;
    const range = $("set-opacity");
    if (range) range.style.setProperty("--pct", `${((v - 30) / 70) * 100}%`);
  }
  function applyOpacity() {
    document.documentElement.style.setProperty("--glass-a", String(opacityValue() / 100));
    updateOpacityLabel();
  }

  // Live feedback while a check runs: the shell gets .is-syncing (sliding line, scanning orb ring,
  // pulsing status dot — all CSS), and the subtitle cycles through what is being checked.
  // All probes run in parallel, so every step shown is genuinely in flight.
  let syncStepTimer = null;
  let syncStepIdx = 0;
  function setSpinning(on) {
    const btn = $("btn-sync");
    const sub = $("sync-status");
    on = Boolean(on);
    if (btn) btn.classList.toggle("is-spinning", on);
    $("shell")?.classList.toggle("is-syncing", on);
    // A new round: keep the last AI results visible but dimmed until each fresh one arrives.
    if (on) AI_SITES.forEach(([k]) => { $(`meta-${k}`)?.classList.add("is-stale"); $(`dot-${k}`)?.classList.add("is-stale"); });
    clearInterval(syncStepTimer);
    syncStepTimer = null;
    if (!on || !sub) return;
    const showStep = () => {
      const steps = t().syncSteps;
      sub.textContent = steps[syncStepIdx % steps.length];
      syncStepIdx += 1;
      sub.classList.remove("is-step");
      void sub.offsetWidth; // restart the enter animation
      sub.classList.add("is-step");
    };
    syncStepIdx = 0;
    showStep();
    syncStepTimer = setInterval(showStep, 900);
  }

  function setPill(id, text, cls) {
    const el = $(id);
    if (!el) return;
    el.textContent = text;
    el.className = `pill ${cls}`;
  }

  function renderAiTile(key, info) {
    const d = t();
    const dot = $(`dot-${key}`);
    const meta = $(`meta-${key}`);
    if (!dot || !meta) return;
    meta.classList.remove("is-stale");
    if (!info) {
      dot.className = "dot is-idle";
      meta.textContent = "--";
      return;
    }
    const reason = d.reasons?.[info.reason] || "";
    meta.title = info.reachable === false
      ? (reason ? d.unreachTip(reason) : d.unreachable)
      : info.attempts === 2 ? d.reachRetried : "";
    if (info.reachable === false) {
      dot.className = "dot is-bad";
      meta.textContent = reason ? `${d.unreachable} · ${reason}` : d.unreachable;
    } else if (info.region_supported === false) {
      dot.className = "dot is-warn";
      meta.textContent = `${info.country_code || ""} ${d.restricted}`.trim();
    } else {
      // Spec status colors: reachable but slow (>= 800 ms) is a notice, not "all good".
      const ms = Number(info.latency_ms || 0);
      dot.className = ms >= SLOW_LATENCY_MS ? "dot is-warn" : "dot is-good";
      meta.textContent = ms ? `${ms} ms` : d.usable;
    }
  }

  const SLOW_LATENCY_MS = 800;

  // Window-edge neon frame color follows the live score (spec status palette).
  const FRAME_RGB = {
    "is-good": "52, 199, 89",
    "is-ok": "10, 132, 255",
    "is-warn": "255, 159, 10",
    "is-bad": "255, 69, 58",
    local: "10, 132, 255",
  };
  function setFrameTone(tone) {
    document.documentElement.style.setProperty("--frame-rgb", FRAME_RGB[tone] || FRAME_RGB["is-ok"]);
  }

  // Country name in the UI language (backend sends Chinese names regardless of language).
  function countryName(cc, fallback) {
    const code = String(cc || "").toUpperCase();
    if (!/^[A-Z]{2}$/.test(code)) return fallback || "";
    try {
      const dn = new Intl.DisplayNames([LOCALES[curLang()]], { type: "region" });
      return dn.of(code) || fallback || code;
    } catch (_) {
      return fallback || code;
    }
  }

  // Proxy summary built from structured fields so it follows the UI language.
  function proxyLabel(p, d) {
    if (!p) return "";
    let s;
    if (p.mode === "system_proxy" && p.tun_interface) s = d.proxySysTun(p.proxy_address, p.tun_interface);
    else if (p.mode === "system_proxy") s = d.proxySys(p.proxy_address);
    else if (p.mode === "tun" || p.tun_interface) s = d.proxyTun(p.tun_interface);
    else if (p.mode === "direct") s = d.proxyDirect;
    else s = p.label || "";
    if (p.clash_node && s !== p.label) s += ` · ${p.clash_node}`;
    return s;
  }

  function formatDuration(ms) {
    const n = Number(ms || 0);
    if (n >= 1000) return `${(n / 1000).toFixed(1)}s`;
    return `${n}ms`;
  }

  function renderFlagSvg(cc) {
    const code = (cc || "").toUpperCase();
    const wrap = (inner) => `<svg class="flag-svg" viewBox="0 0 24 16" xmlns="http://www.w3.org/2000/svg">${inner}</svg>`;
    switch (code) {
      case "US":
        return wrap(`<rect width="24" height="16" fill="#fff"/><path d="M0 0h24v1.23H0zm0 2.46h24v1.23H0zm0 2.46h24v1.23H0zm0 2.46h24v1.23H0zm0 2.46h24v1.23H0zm0 2.46h24v1.23H0zm0 2.47h24V16H0z" fill="#b22234"/><rect width="10.5" height="8.6" fill="#3c3b6e"/><g fill="#fff"><circle cx="2" cy="2" r=".6"/><circle cx="4.5" cy="2" r=".6"/><circle cx="7" cy="2" r=".6"/><circle cx="9" cy="2" r=".6"/><circle cx="3.2" cy="4.3" r=".6"/><circle cx="5.8" cy="4.3" r=".6"/><circle cx="8.2" cy="4.3" r=".6"/><circle cx="2" cy="6.6" r=".6"/><circle cx="4.5" cy="6.6" r=".6"/><circle cx="7" cy="6.6" r=".6"/><circle cx="9" cy="6.6" r=".6"/></g>`);
      case "CN":
        return wrap(`<rect width="24" height="16" fill="#de2910"/><polygon points="4.5,2.2 5.1,4 7,4 5.5,5.1 6.1,6.9 4.5,5.8 2.9,6.9 3.5,5.1 2,4 3.9,4" fill="#ffde00"/><circle cx="8.6" cy="2.5" r=".55" fill="#ffde00"/><circle cx="9.6" cy="4.1" r=".55" fill="#ffde00"/><circle cx="9.6" cy="6" r=".55" fill="#ffde00"/><circle cx="8.4" cy="7.4" r=".55" fill="#ffde00"/>`);
      case "HK":
        return wrap(`<rect width="24" height="16" fill="#de2910"/><circle cx="12" cy="8" r="3.6" fill="#fff" opacity=".92"/><circle cx="12" cy="8" r="1.4" fill="#de2910"/>`);
      case "MO":
        return wrap(`<rect width="24" height="16" fill="#00785e"/><path d="M12 5.2c-1 1.2-1.4 2.6-1 4 .8-.2 1.5-.1 2 .4.5-.5 1.2-.6 2-.4.4-1.4 0-2.8-1-4-.3.7-.6 1.2-1 1.6-.4-.4-.7-.9-1-1.6z" fill="#fff"/><path d="M8 10.6c1.2.9 2.6 1.3 4 1.3s2.8-.4 4-1.3" stroke="#fff" stroke-width=".7" fill="none"/><g fill="#fbd116"><circle cx="12" cy="2.9" r=".6"/><circle cx="9.6" cy="3.6" r=".45"/><circle cx="14.4" cy="3.6" r=".45"/><circle cx="8" cy="5" r=".45"/><circle cx="16" cy="5" r=".45"/></g>`);
      case "TW":
        return wrap(`<rect width="24" height="16" fill="#fe0000"/><rect width="12" height="8.5" fill="#000095"/><circle cx="6" cy="4.25" r="2.2" fill="#fff"/>`);
      case "JP":
        return wrap(`<rect width="24" height="16" fill="#fff"/><circle cx="12" cy="8" r="4.5" fill="#bc002d"/>`);
      case "KR":
        return wrap(`<rect width="24" height="16" fill="#fff"/><circle cx="12" cy="8" r="3.8" fill="#cd2e3a"/><path d="M8.2 8a3.8 3.8 0 0 0 7.6 0 1.9 1.9 0 0 1-3.8 0 1.9 1.9 0 0 0-3.8 0z" fill="#0047a0"/>`);
      case "SG":
        return wrap(`<rect width="24" height="8" fill="#ef3340"/><rect y="8" width="24" height="8" fill="#fff"/><circle cx="5.4" cy="4" r="2.4" fill="#fff"/><circle cx="6.2" cy="4" r="2" fill="#ef3340"/><circle cx="8.2" cy="3.2" r=".5" fill="#fff"/><circle cx="8.2" cy="4.8" r=".5" fill="#fff"/><circle cx="9.5" cy="4" r=".5" fill="#fff"/>`);
      case "GB":
      case "UK":
        return wrap(`<rect width="24" height="16" fill="#012169"/><path d="M0 0l24 16M24 0L0 16" stroke="#fff" stroke-width="2.8"/><path d="M0 0l24 16M24 0L0 16" stroke="#c8102e" stroke-width="1.3"/><path d="M12 0v16M0 8h24" stroke="#fff" stroke-width="4.2"/><path d="M12 0v16M0 8h24" stroke="#c8102e" stroke-width="2.4"/>`);
      case "DE":
        return wrap(`<rect width="24" height="5.33" fill="#000"/><rect y="5.33" width="24" height="5.34" fill="#dd0000"/><rect y="10.67" width="24" height="5.33" fill="#ffce00"/>`);
      case "FR":
        return wrap(`<rect width="8" height="16" fill="#0055a4"/><rect x="8" width="8" height="16" fill="#fff"/><rect x="16" width="8" height="16" fill="#ef4135"/>`);
      case "NL":
        return wrap(`<rect width="24" height="5.33" fill="#ae1c28"/><rect y="5.33" width="24" height="5.34" fill="#fff"/><rect y="10.67" width="24" height="5.33" fill="#21468b"/>`);
      case "CA":
        return wrap(`<rect width="6" height="16" fill="#ff0000"/><rect x="6" width="12" height="16" fill="#fff"/><rect x="18" width="6" height="16" fill="#ff0000"/><polygon points="12,3.6 13,6.6 15.6,6.2 13.8,8.3 14.8,10.5 12.4,9.8 12.4,12.4 11.6,12.4 11.6,9.8 9.2,10.5 10.2,8.3 8.4,6.2 11,6.6" fill="#ff0000"/>`);
      case "AU":
        return wrap(`<rect width="24" height="16" fill="#00008b"/><rect width="11" height="7" fill="#012169"/><path d="M5.5 0v7M0 3.5h11" stroke="#fff" stroke-width="2"/><path d="M5.5 0v7M0 3.5h11" stroke="#c8102e" stroke-width="1"/><circle cx="17.5" cy="4.5" r=".9" fill="#fff"/><circle cx="19.8" cy="7.5" r=".8" fill="#fff"/><circle cx="16.5" cy="9" r=".8" fill="#fff"/><circle cx="18" cy="12" r="1" fill="#fff"/><circle cx="6" cy="11.5" r="1.4" fill="#fff"/>`);
      case "RU":
        return wrap(`<rect width="24" height="5.33" fill="#fff"/><rect y="5.33" width="24" height="5.34" fill="#0039a6"/><rect y="10.67" width="24" height="5.33" fill="#d52b1e"/>`);
      case "IT":
        return wrap(`<rect width="8" height="16" fill="#009246"/><rect x="8" width="8" height="16" fill="#fff"/><rect x="16" width="8" height="16" fill="#ce2b37"/>`);
      case "SE":
        return wrap(`<rect width="24" height="16" fill="#006aa7"/><rect x="7" width="3" height="16" fill="#fecc00"/><rect y="6.5" width="24" height="3" fill="#fecc00"/>`);
      case "CH":
        return wrap(`<rect width="24" height="16" fill="#d52b1e"/><rect x="10.2" y="3.5" width="3.6" height="9" fill="#fff"/><rect x="7.5" y="6.2" width="9" height="3.6" fill="#fff"/>`);
      case "IN":
        return wrap(`<rect width="24" height="5.33" fill="#ff9933"/><rect y="5.33" width="24" height="5.34" fill="#fff"/><rect y="10.67" width="24" height="5.33" fill="#138808"/><circle cx="12" cy="8" r="1.8" fill="none" stroke="#000080" stroke-width=".9"/>`);
      case "BR":
        return wrap(`<rect width="24" height="16" fill="#009c3b"/><polygon points="12,2 21,8 12,14 3,8" fill="#ffdf00"/><circle cx="12" cy="8" r="3" fill="#002776"/>`);
      case "TR":
        return wrap(`<rect width="24" height="16" fill="#e30a17"/><circle cx="10" cy="8" r="3.8" fill="#fff"/><circle cx="11.2" cy="8" r="3" fill="#e30a17"/><polygon points="15,6.4 15.5,7.8 17,7.8 15.8,8.7 16.2,10 15,9.2 13.8,10 14.2,8.7 13,7.8 14.5,7.8" fill="#fff"/>`);
      case "VN":
        return wrap(`<rect width="24" height="16" fill="#da251d"/><polygon points="12,3.4 13.1,6.8 16.7,6.8 13.8,8.9 14.9,12.3 12,10.2 9.1,12.3 10.2,8.9 7.3,6.8 10.9,6.8" fill="#ffff00"/>`);
      default:
        return code
          ? wrap(`<rect width="24" height="16" rx="2" fill="#334155"/><text x="12" y="11.5" text-anchor="middle" font-size="8.5" font-weight="700" fill="#f8fafc" font-family="system-ui,sans-serif">${escapeHtml(code.slice(0, 2))}</text>`)
          : "";
    }
  }

  // "How the checks work" sheet: method per check, this round's AI results, restricted regions.
  const AI_SITES = [["claude", "Claude"], ["chatgpt", "ChatGPT"], ["gemini", "Gemini"], ["grok", "Grok"], ["openrouter", "OpenRouter"]];
  // Settings-app style icon tiles for the rule rows, in howItems order: [tile colour, glyph].
  const HOW_ICONS = [
    ["#0a84ff", `<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.7 3.6 5.7 3.6 9s-1.1 6.3-3.6 9c-2.5-2.7-3.6-5.7-3.6-9S9.5 5.7 12 3z"/>`],
    ["#af52de", `<path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9z"/><path d="M19 16l.8 2.2L22 19l-2.2.8L19 22l-.8-2.2L16 19l2.2-.8z"/>`],
    ["#ff9500", `<path d="M3 12h3l3-7 4 14 3-7h5"/>`],
    ["#30b0c7", `<path d="M6 3v6a6 6 0 0 0 6 6h6"/><path d="M15 12l3 3-3 3"/><path d="M6 21v-4"/>`],
    ["#5856d6", `<rect x="4" y="4" width="16" height="6" rx="2"/><rect x="4" y="14" width="16" height="6" rx="2"/><path d="M8 7h.01M8 17h.01"/>`],
    ["#ff2d55", `<path d="M5 12a7 7 0 0 1 14 0"/><path d="M8.5 12a3.5 3.5 0 0 1 7 0"/><path d="M12 12v9"/>`],
    ["#34c759", `<path d="M4 7h16M4 12h16M4 17h10"/>`],
    ["#ff3b30", `<path d="M4 11l8-7 8 7"/><path d="M6 10v10h12V10"/>`],
    ["#8e8e93", `<path d="M12 3l8 3v6c0 4.5-3.4 8.3-8 9-4.6-.7-8-4.5-8-9V6z"/><path d="M9 12l2 2 4-4"/>`],
  ];
  function renderHowSheet() {
    const d = t();
    const body = $("how-body");
    if (!body) return;
    const items = d.howItems
      .map((x, i) => {
        const [color, glyph] = HOW_ICONS[i] || HOW_ICONS[HOW_ICONS.length - 1];
        return `<li class="how-item${i === 0 ? " open" : ""}"><button type="button" class="how-item-head" aria-expanded="${i === 0}"><span class="how-ico" style="--ico:${color}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${glyph}</svg></span><span class="how-item-t">${escapeHtml(x.t)}</span><svg class="how-chev" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M9 6l6 6-6 6"/></svg></button><div class="how-item-d"><div>${escapeHtml(x.d)}</div></div></li>`;
      })
      .join("");
    const plats = lastReport?.platforms || null;
    const now = plats
      ? AI_SITES.map(([k, name]) => {
          const p = plats[k] || {};
          const ok = p.reachable !== false;
          const reason = d.reasons?.[p.reason] || "";
          const detail = ok
            ? `${p.latency_ms ? `${p.latency_ms} ms · ` : ""}${p.attempts === 2 ? d.reachRetried : d.reachFirst}`
            : reason ? d.unreachTip(reason) : d.unreachable;
          return `<div class="how-now-row"><span class="dot ${ok ? "is-good" : "is-bad"}"></span><span class="how-now-name">${name}</span><span class="how-now-detail">${escapeHtml(detail)}</span></div>`;
        }).join("")
      : `<div class="how-now-empty">${escapeHtml(d.howNowEmpty)}</div>`;
    const regions = ["CN", "HK", "MO"]
      .map((cc) => `<span class="how-region">${renderFlagSvg(cc)}<span>${escapeHtml(countryName(cc, cc))}</span></span>`)
      .join("");
    body.innerHTML = `
      <p class="how-intro">${escapeHtml(d.howIntro)}</p>
      <div class="how-group-head">${escapeHtml(d.howItemsHead)}</div>
      <ol class="how-list how-group">${items}</ol>
      <div class="how-group-head">${escapeHtml(d.howNowHead)}</div>
      <div class="how-group how-now">${now}</div>
      <div class="how-group-head">${escapeHtml(d.howRegionsHead)}</div>
      <div class="how-group how-pad"><div class="how-regions">${regions}</div></div>
      <div class="how-group-foot">${escapeHtml(d.howRegionsSub)}</div>`;
    body.querySelectorAll(".how-item-head").forEach((b) =>
      b.addEventListener("click", () => {
        const li = b.parentElement;
        const open = !li.classList.contains("open");
        li.classList.toggle("open", open);
        b.setAttribute("aria-expanded", String(open));
      }),
    );
    $("how-title").textContent = d.howTitle;
    $("btn-how-done").textContent = d.howClose;
  }
  function openHowSheet() {
    renderHowSheet();
    $("how-overlay")?.classList.remove("hidden");
    $("how-body")?.scrollTo(0, 0);
  }
  function closeHowSheet() {
    $("how-overlay")?.classList.add("hidden");
  }

  // Guess a Clash node's country from its name so lists can show a flag: flag emoji, a leading
  // 2-letter code ("us Los Angeles"), or a country / big-city name in Chinese or English.
  const NODE_CC = [
    [/澳门|澳門|macau|macao/i, "MO"],
    [/香港|hong\s*kong|\bhk\b/i, "HK"],
    [/台湾|台灣|台北|taiwan|taipei|\btw\b/i, "TW"],
    [/日本|东京|東京|大阪|japan|tokyo|osaka|\bjp\b/i, "JP"],
    [/新加坡|狮城|獅城|singapore|\bsg\b/i, "SG"],
    [/韩国|韓國|首尔|首爾|korea|seoul|\bkr\b/i, "KR"],
    [/美国|美國|洛杉矶|洛杉磯|圣何塞|聖荷西|西雅图|纽约|紐約|硅谷|united\s*states|america|los\s*angeles|san\s*jose|seattle|new\s*york|silicon\s*valley|\busa?\b/i, "US"],
    [/英国|英國|伦敦|倫敦|united\s*kingdom|britain|london|\buk\b|\bgb\b/i, "GB"],
    [/德国|德國|法兰克福|法蘭克福|germany|frankfurt|\bde\b/i, "DE"],
    [/荷兰|荷蘭|阿姆斯特丹|netherlands|amsterdam|\bnl\b/i, "NL"],
    [/法国|法國|巴黎|france|paris|\bfr\b/i, "FR"],
    [/加拿大|canada|toronto|vancouver|\bca\b/i, "CA"],
    [/澳大利亚|澳洲|悉尼|australia|sydney|\bau\b/i, "AU"],
    [/俄罗斯|俄羅斯|莫斯科|russia|moscow|\bru\b/i, "RU"],
    [/土耳其|turkey|türkiye|istanbul|\btr\b/i, "TR"],
    [/越南|vietnam|\bvn\b/i, "VN"],
    [/印度|india|mumbai/i, "IN"],
    [/巴西|brazil|\bbr\b/i, "BR"],
    [/瑞士|switzerland|zurich|\bch\b/i, "CH"],
    [/瑞典|sweden|stockholm|\bse\b/i, "SE"],
    [/意大利|義大利|italy|milan/i, "IT"],
    [/中国|中國|china|\bcn\b/i, "CN"],
  ];
  function nodeCountry(name) {
    const s = String(name || "");
    const pair = s.match(/[\u{1F1E6}-\u{1F1FF}]{2}/u);
    if (pair) {
      const cc = [...pair[0]].map((c) => String.fromCharCode(c.codePointAt(0) - 0x1f1e6 + 65)).join("");
      return cc === "UK" ? "GB" : cc;
    }
    for (const [re, cc] of NODE_CC) if (re.test(s)) return cc;
    return "";
  }
  const GLOBE_SVG = `<svg class="node-globe" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.7 3.6 5.7 3.6 9s-1.1 6.3-3.6 9c-2.5-2.7-3.6-5.7-3.6-9S9.5 5.7 12 3z"/></svg>`;
  function nodeOptHtml(n, active) {
    const cc = nodeCountry(n);
    const mark = cc ? renderFlagSvg(cc) : GLOBE_SVG;
    const name = escapeHtml(n);
    // Windows has no flag emoji (shows "JP"); the drawn flag replaces it, the data keeps the full name.
    const shown = escapeHtml(String(n).replace(/[\u{1F1E6}-\u{1F1FF}]{2}/gu, "").trim() || n);
    return `<button type="button" class="node-opt${active ? " active" : ""}" data-node="${name}"><span class="node-opt-main"><span class="node-flag">${mark}</span><span class="node-opt-name" title="${name}">${shown}</span></span>${active ? "<span>✓</span>" : ""}</button>`;
  }

  function renderReport(r) {
    if (!r) return;
    lastReport = r;
    const d = t();

    const sub = $("sync-status");
    const footer = $("footer-time");
    const local = r.ok && r.mode === "local";
    if (r.synced_at) {
      const took = d.checkedIn(formatDuration(r.duration_ms));
      if (sub) sub.textContent = !r.ok ? `${d.checkErr} · ${took}` : `${local ? d.localSub : d.guardLive} · ${took}`;
      const dot = $("sync-dot");
      if (dot) dot.className = `sync-dot ${!r.ok ? "is-bad" : local ? "is-local" : "is-good"}`;
      if (footer) footer.textContent = `${d.syncedAt} ${r.synced_at}`;
    }
    renderLocalNotice(r, d);

    const pLabel = proxyLabel(r.proxy, d);
    if (pLabel) {
      $("proxy-label").textContent = pLabel;
      $("proxy-label").title = pLabel; // full text when truncated
    }
    const clashReady = Boolean(r.proxy?.clash_detected);
    $("proxy-node-trigger")?.classList.toggle("is-clickable", clashReady);
    $("proxy-chev")?.classList.toggle("hidden", !clashReady);
    const hintEl = $("clash-detect-hint");
    if (hintEl) {
      hintEl.textContent = r.proxy?.clash_api ? d.clashFoundHint(r.proxy.clash_api) : d.clashAutoHint;
      hintEl.title = hintEl.textContent;
    }

    if (!r.ok) {
      $("ip-value").textContent = d.checkFail;
      if ($("geo-flag")) $("geo-flag").innerHTML = "";
      if ($("geo-loc-text")) $("geo-loc-text").textContent = r.error || d.checkNet;
      if ($("geo-asn-chip")) $("geo-asn-chip").classList.add("hidden");
      const orb = $("score-orb");
      if (orb) orb.className = "score-orb is-bad";
      setFrameTone("is-bad");
      if ($("orb-num")) $("orb-num").textContent = "!";
      if ($("orb-label")) $("orb-label").textContent = d.errLabel;
      if ($("orb-ring")) $("orb-ring").setAttribute("stroke-dashoffset", "144.51");
      return;
    }

    $("ip-value").textContent = maskIp(r.exit_ip);
    const g = r.geo || {};
    const loc = [countryName(g.country_code, g.country), g.region, g.city].filter(Boolean).join(" · ") || d.unknownLoc;
    if ($("geo-flag")) $("geo-flag").innerHTML = renderFlagSvg(g.country_code);
    if ($("geo-loc-text")) $("geo-loc-text").textContent = loc;
    const asnText = [g.asn, g.isp].filter((x) => x && x !== "-" && x !== "AS-").join(" · ");
    const asnEl = $("geo-asn-chip");
    if (asnEl) {
      if (asnText) {
        asnEl.textContent = asnText;
        asnEl.title = asnText;
        asnEl.classList.remove("hidden");
      } else {
        asnEl.classList.add("hidden");
      }
    }

    // IP Type & Native/Broadcast micro-badges
    const prof = r.ip_profile || {};
    const typeEl = $("geo-type-chip");
    if (typeEl) {
      const tMap = {
        residential: [d.typeRes, "is-good"],
        isp: [d.typeIsp, "is-blue"],
        datacenter: [d.typeDc, ""],
        proxy: [d.typeProxy, "is-bad"],
      };
      const pair = tMap[prof.ip_type];
      if (pair) {
        typeEl.textContent = pair[0];
        typeEl.className = `geo-chip is-badge ${pair[1]}`.trim();
      } else {
        typeEl.classList.add("hidden");
      }
    }
    const natEl = $("geo-native-chip");
    if (natEl) {
      if (typeof prof.is_native === "boolean") {
        natEl.textContent = prof.is_native ? d.nativeIp : d.broadcastIp;
        natEl.className = `geo-chip is-badge ${prof.is_native ? "is-good" : "is-warn"}`;
      } else {
        natEl.classList.add("hidden");
      }
    }

    // Score Breakdown Popover items
    const bdList = $("score-pop-list");
    if (bdList) {
      const items = r.score_breakdown || [];
      if (items.length) {
        bdList.innerHTML = items
          .map((it) => {
            const delta = Number(it.delta || 0);
            const deltaTxt = delta < 0 ? `${delta}` : "✓";
            const cls = it.level === "bad" ? "is-bad" : it.level === "warn" ? "is-warn" : "is-good";
            return `<div class="score-pop-item"><span class="score-pop-lbl">${escapeHtml(it.label)}</span><span class="score-pop-delta tabular ${cls}">${deltaTxt}</span></div>`;
          })
          .join("");
      } else {
        bdList.innerHTML = `<div class="hist-empty">${local ? d.scoreNeedsCloud : d.scoreNoBreakdown}</div>`;
      }
    }

    const orb = $("score-orb");
    const ring = $("orb-ring");
    if (local) {
      // No purity score without the cloud verdict: neutral orb instead of a fake "0".
      if (orb) orb.className = "score-orb is-idle";
      setFrameTone("local");
      if ($("orb-num")) $("orb-num").textContent = "--";
      if ($("orb-label")) $("orb-label").textContent = d.localLabel;
      if (ring) ring.setAttribute("stroke-dashoffset", "144.51");
    } else {
      const score = Math.max(0, Math.min(100, Number(r.health_score ?? 0)));
      let cls = "is-good";
      let label = d.gradeGood;
      if (score < 40) {
        cls = "is-bad"; label = d.gradeBad;
      } else if (score < 65) {
        cls = "is-warn"; label = d.gradeWarn;
      } else if (score < 85) {
        cls = "is-ok"; label = d.gradeOk;
      }
      if (orb) orb.className = `score-orb ${cls}`;
      setFrameTone(cls);
      if ($("orb-num")) $("orb-num").textContent = String(score);
      if ($("orb-label")) $("orb-label").textContent = label;
      if (ring) {
        const circ = 144.51;
        ring.setAttribute("stroke-dashoffset", String((circ * (1 - score / 100)).toFixed(2)));
      }
    }
    const cloudOnly = r.auth_required ? d.needsLogin : d.cloudOnly;

    // AI Tiles (5 Providers)
    const pf = r.platforms || {};
    renderAiTile("claude", pf.claude);
    renderAiTile("chatgpt", pf.chatgpt);
    renderAiTile("gemini", pf.gemini);
    renderAiTile("grok", pf.grok);
    renderAiTile("openrouter", pf.openrouter);

    const claudeIp = pf.claude?.exit_ip;
    const gptIp = pf.chatgpt?.exit_ip;
    $("ai-split-meta").textContent = claudeIp && gptIp && claudeIp !== gptIp ? d.aiSplitOn : d.aiSplitSame;

    // Leaks & Security
    const leaks = r.leaks || {};
    if (local) {
      setPill("val-dns", cloudOnly, "is-idle");
    } else if (leaks.dns) {
      setPill("val-dns", d.leakingCross, "is-bad");
    } else if ((leaks.dns_resolvers || []).length > 0) {
      setPill("val-dns", `${d.safeText} (${leaks.dns_resolvers[0].country_code || "OK"})`, "is-good");
    } else {
      setPill("val-dns", d.noResolver, "is-idle");
    }

    const dnsDetail = $("dns-detail-row");
    if (dnsDetail) {
      const resolvers = leaks.dns_resolvers || [];
      if (resolvers.length) {
        dnsDetail.textContent = resolvers
          .map((x) => `${maskIp(x.ip)} (${x.country_code || "?"}${x.isp && x.isp !== "-" ? " · " + x.isp : ""})`)
          .join("  |  ");
      } else {
        dnsDetail.textContent = d.dnsDetailEmpty;
      }
    }

    if (leaks.webrtc) {
      setPill("val-udp", `${d.leakPrefix} ${(leaks.webrtc_leaked_ips || [])[0] || ""}`.trim(), "is-bad");
    } else {
      setPill("val-udp", d.noLeak, "is-good");
    }

    if (settings.check_ipv6_leak === false) {
      setPill("val-ipv6", d.ipv6Off, "is-idle");
    } else if (r.ipv6_leaking) {
      setPill("val-ipv6", `${d.ipv6Leaking} ${maskIp(r.ipv6_leak_ip)}`.trim(), "is-bad");
    } else {
      setPill("val-ipv6", d.noLeak, "is-good");
    }

    if (local) {
      setPill("val-proxyhdr", cloudOnly, "is-idle");
    } else if (prof.proxy_header_leak) {
      setPill("val-proxyhdr", d.proxyHdrBad, "is-bad");
    } else {
      setPill("val-proxyhdr", d.proxyHdrClean, "is-good");
    }

    const dnsbl = r.dnsbl || {};
    if (local) {
      setPill("val-dnsbl", cloudOnly, "is-idle");
    } else if (!dnsbl.supported) {
      setPill("val-dnsbl", d.ipv4Only, "is-idle");
    } else if (dnsbl.listed_count > 0) {
      setPill("val-dnsbl", d.listedCount(dnsbl.listed_count), "is-bad");
    } else {
      setPill("val-dnsbl", d.cleanCount(dnsbl.checked_count || 6), "is-good");
    }

    $("val-domestic").textContent = r.domestic_ip ? maskIp(r.domestic_ip) : d.globalProxy;

    // Risks
    const risks = r.risks || [];
    const riskMeta = $("risk-count-meta");
    if (riskMeta) {
      if (local) {
        // Only part of the checks ran: "all passed" would overstate it.
        riskMeta.textContent = d.localPartial;
        riskMeta.className = "section-meta";
      } else if (!risks.length) {
        riskMeta.textContent = d.allPassed;
        riskMeta.className = "section-meta is-good";
      } else if (r.safe) {
        riskMeta.textContent = d.noticeCount(risks.length);
        riskMeta.className = "section-meta is-warn";
      } else {
        riskMeta.textContent = d.riskCount(risks.length);
        riskMeta.className = "section-meta is-bad";
      }
    }
    const riskCard = $("risk-card");
    const riskList = $("risk-list");
    if (risks.length) {
      riskCard.classList.remove("hidden");
      riskList.innerHTML = risks.map((x) => `<li>• ${escapeHtml(x.message || x.code)}</li>`).join("");
    } else {
      riskCard.classList.add("hidden");
      riskList.innerHTML = "";
    }
  }

  // Local-mode notice: explains why some checks are missing and offers the next step
  // (sign in, or retry when the cloud is unreachable).
  function renderLocalNotice(r, d) {
    const box = $("local-notice");
    if (!box) return;
    const show = Boolean(r && r.ok && r.mode === "local" && r.notice);
    box.classList.toggle("hidden", !show);
    if (!show) return;
    $("local-notice-text").textContent = r.auth_required ? d.noticeLogin : d.noticeCloud;
    const btn = $("btn-local-cta");
    btn.textContent = r.auth_required ? d.localCtaLogin : d.localCtaRetry;
    btn.dataset.action = r.auth_required ? "login" : "retry";
  }

  function openAccountPane() {
    $("main-view").classList.add("hidden");
    $("settings-view").classList.add("hidden");
    $("btn-settings")?.classList.remove("is-active");
    $("account-view").classList.remove("hidden");
    $("btn-account")?.classList.add("is-open");
    updateAuthGate();
    if (settings.auth_token) loadProfile();
    else requestAnimationFrame(() => { updateSegThumb("seg-auth-mode", true); $("auth-account")?.focus(); });
  }

  function closeAccountPane() {
    $("account-view").classList.add("hidden");
    $("main-view").classList.remove("hidden");
    $("btn-account")?.classList.remove("is-open");
  }

  function updateSegThumb(containerId, instant = false) {
    const el = $(containerId);
    if (!el) return;
    const thumb = el.querySelector(".seg-thumb");
    const active = el.querySelector(".seg-btn.active");
    if (!thumb || !active) return;
    if (instant) thumb.style.transition = "none";
    thumb.style.width = `${active.offsetWidth}px`;
    thumb.style.transform = `translateX(${active.offsetLeft}px)`;
    if (instant) {
      void thumb.offsetWidth;
      thumb.style.transition = "";
    }
  }

  function setSegValue(containerId, val, instant = false) {
    const el = $(containerId);
    if (!el) return;
    el.dataset.value = String(val);
    el.querySelectorAll(".seg-btn").forEach((b) => {
      b.classList.toggle("active", b.dataset.val === String(val));
    });
    updateSegThumb(containerId, instant);
  }

  let guardExpanded = false;
  function applyGuardExpanded() {
    $("guard-bar")?.classList.toggle("is-expanded", guardExpanded);
    $("guard-detail-list")?.classList.toggle("hidden", !guardExpanded);
    $("guard-toggle")?.setAttribute("aria-expanded", String(guardExpanded));
  }

  function renderGuardStatus(g) {
    if (!g) return;
    lastGuard = g;
    const d = t();
    const bar = $("guard-bar");
    const headline = $("guard-headline");
    const logEl = $("guard-action-log");
    const lockBtn = $("btn-lock-ip");
    const lockLbl = $("lock-ip-label");
    const switchBtn = $("btn-switch-node");
    const killBtn = $("btn-kill-conn");

    if (lockBtn) {
      const locked = Boolean(settings.trusted_ip);
      if (lockLbl) lockLbl.textContent = locked ? d.pinnedIp : d.pinIp;
      lockBtn.classList.toggle("is-locked", locked);
    }

    const acts = g.actions_taken || [];
    const showAlert = g.level === "warn" || g.level === "critical" || acts.length > 0;
    if (bar) {
      bar.className = `card guard-bar is-${g.level || "safe"}${showAlert ? "" : " hidden"}`;
    }
    // Short title from the trigger kind; the full (IP-laden) sentence becomes a one-line
    // subtitle, and every trigger is listed when the bar is expanded.
    const triggers = g.triggers || [];
    const titleEl = $("guard-title");
    const moreEl = $("guard-more");
    const chevEl = $("guard-chev");
    const listEl = $("guard-detail-list");
    const toggleEl = $("guard-toggle");
    const kindTitle = (k) => (k && d.guardKinds?.[k]) || "";
    const title = kindTitle(g.primary) || g.headline || d.guardSafe;
    if (titleEl) titleEl.textContent = title;
    if (headline) {
      const sub = g.headline && g.headline !== title ? g.headline : "";
      headline.textContent = sub;
      headline.title = sub;
      headline.classList.toggle("hidden", !sub);
    }
    const extra = Math.max(0, triggers.length - 1);
    if (moreEl) {
      moreEl.textContent = extra ? d.guardMore(extra) : "";
      moreEl.classList.toggle("hidden", !extra);
    }
    const expandable = triggers.length > 1 || (triggers.length === 1 && Boolean(g.headline && g.headline !== title));
    if (chevEl) chevEl.classList.toggle("hidden", !expandable);
    if (toggleEl) toggleEl.classList.toggle("is-expandable", expandable);
    if (!expandable) guardExpanded = false;
    if (listEl) {
      const kinds = g.kinds || [];
      listEl.innerHTML = triggers
        .map((msg, i) => {
          const kt = kindTitle(kinds[i]);
          return `<li>${kt ? `<b>${escapeHtml(kt)}</b>` : ""}<span>${escapeHtml(msg)}</span></li>`;
        })
        .join("");
    }
    applyGuardExpanded();

    const showClashBtns = Boolean(g.clash_ready);
    if (switchBtn) switchBtn.classList.toggle("hidden", !showClashBtns);
    if (killBtn) killBtn.classList.toggle("hidden", !showClashBtns);

    if (logEl) {
      if (acts.length) {
        logEl.textContent = acts.join(" · ");
        logEl.classList.remove("hidden");
      } else {
        logEl.classList.add("hidden");
      }
    }
  }

  function updateSettingsNavIndicator(instant = false) {
    const nav = $("settings-nav");
    const ind = $("snav-indicator");
    const active = nav?.querySelector(".snav-btn.active");
    if (!nav || !ind || !active) return;
    if (instant) ind.style.transition = "none";
    ind.style.height = `${active.offsetHeight}px`;
    ind.style.transform = `translateY(${active.offsetTop}px)`;
    if (instant) {
      void ind.offsetHeight;
      ind.style.transition = "";
    }
  }

  function switchSettingsPane(paneKey, instant = false) {
    document.querySelectorAll("#settings-nav .snav-btn").forEach((b) => {
      b.classList.toggle("active", b.dataset.spane === paneKey);
    });
    document.querySelectorAll("#settings-view .spane").forEach((p) => {
      p.classList.toggle("active", p.id === `spane-${paneKey}`);
    });
    updateSettingsNavIndicator(instant);
    if (paneKey === "general") {
      requestAnimationFrame(() => {
        updateSegThumb("seg-interval", true);
        updateSegThumb("seg-theme", true);
        updateSegThumb("seg-lang", true);
      });
    } else if (paneKey === "guard") {
      loadDefenseHistory();
      requestAnimationFrame(() => {
        updateSegThumb("seg-sensitivity", true);
      });
    } else if (paneKey === "account") {
      requestAnimationFrame(() => {
        updateSegThumb("seg-auth-mode", true);
      });
    }
  }

  function renderRegionChips() {
    const list = Array.isArray(settings.allowed_regions) ? settings.allowed_regions : [];
    const set = new Set(list.map((x) => String(x).toUpperCase()));
    document.querySelectorAll("#region-chips .rchip").forEach((b) => {
      const cc = b.dataset.cc || "";
      if (cc === "") {
        b.classList.toggle("active", set.size === 0);
      } else {
        b.classList.toggle("active", set.has(cc));
      }
    });
  }

  function fillSettingsForm() {
    $("set-autostart").checked = Boolean(settings.auto_start);
    $("set-notify").checked = settings.notify_on_risk !== false;
    $("set-autokill").checked = Boolean(settings.auto_kill_switch);
    $("set-autoswitch").checked = Boolean(settings.auto_switch_node);
    if ($("set-ipv6leak")) $("set-ipv6leak").checked = settings.check_ipv6_leak !== false;
    if ($("set-aisplit")) $("set-aisplit").checked = Boolean(settings.check_ai_split);
    if ($("set-localdns")) $("set-localdns").checked = settings.check_local_dns !== false;
    if ($("set-autoflush")) $("set-autoflush").checked = settings.auto_flush_dns !== false;
    if ($("set-envproxy")) $("set-envproxy").checked = Boolean(settings.check_env_proxy);
    if ($("set-checktz")) $("set-checktz").checked = Boolean(settings.check_timezone);
    if ($("set-check-proxyhdr")) $("set-check-proxyhdr").checked = settings.check_proxy_header !== false;
    if ($("set-strict-native")) $("set-strict-native").checked = Boolean(settings.strict_native_ip);
    $("set-backup-node").value = settings.backup_node || "";
    $("set-backup-node").title = settings.backup_node || "";
    setSegValue("seg-interval", settings.interval_seconds || 30, true);
    setSegValue("seg-theme", settings.theme || "system", true);
    if ($("set-opacity")) $("set-opacity").value = String(opacityValue());
    updateOpacityLabel();
    setSegValue("seg-lang", curLang(), true);
    setSegValue("seg-sensitivity", settings.min_health_score || 65, true);
    renderRegionChips();
    $("set-clash-api").value = settings.clash_api || "";
    $("set-clash-secret").value = settings.clash_secret || "";
    requestAnimationFrame(() => {
      updateSettingsNavIndicator(true);
      updateSegThumb("seg-interval", true);
      updateSegThumb("seg-theme", true);
      updateSegThumb("seg-lang", true);
      updateSegThumb("seg-sensitivity", true);
    });
  }

  function syncMaskIcon() {
    const btn = $("btn-mask");
    if (!btn) return;
    btn.classList.toggle("is-active", Boolean(settings.mask_ip));
    btn.querySelector(".ic-eye-open")?.classList.toggle("hidden", Boolean(settings.mask_ip));
    btn.querySelector(".ic-eye-off")?.classList.toggle("hidden", !settings.mask_ip);
  }

  async function autoSaveSettings(patch, toastText) {
    const next = { ...settings, ...patch };
    try {
      const saved = await goApp()?.SaveSettings(next);
      settings = saved || next;
      if (toastText) showToast(toastText);
    } catch (_) {
      showToast(t().toastSaveErr);
    }
  }

  // Login: "username or email" + password. Register: username + email + password.
  function setAuthMode(mode) {
    authMode = mode === "register" ? "register" : "login";
    setSegValue("seg-auth-mode", authMode);
    const reg = authMode === "register";
    $("auth-account-wrap")?.classList.toggle("hidden", reg);
    $("auth-nick-wrap")?.classList.toggle("hidden", !reg);
    $("auth-email-wrap")?.classList.toggle("hidden", !reg);
    if ($("auth-password")) $("auth-password").autocomplete = reg ? "new-password" : "current-password";
    $("auth-error")?.classList.add("hidden");
    const d = t();
    if ($("btn-auth-submit")) $("btn-auth-submit").textContent = reg ? d.authSubmitReg : d.authSubmitLogin;
  }

  // ---- Profile ----------------------------------------------------------------
  // Favourite AI vendors (display only). Bundled logos where we have them, monograms otherwise.
  const AI_VENDORS = [
    { id: "claude", name: "Claude", icon: "./assets/claude.svg" },
    { id: "openai", name: "ChatGPT", icon: "./assets/openai.svg" },
    { id: "gemini", name: "Gemini", icon: "./assets/gemini.svg" },
    { id: "grok", name: "Grok", icon: "./assets/grok.svg" },
    { id: "openrouter", name: "OpenRouter", icon: "./assets/openrouter.svg" },
    { id: "deepseek", name: "DeepSeek", mono: "DS", color: "#4D6BFE" },
    { id: "qwen", name: "通义千问", nameEn: "Qwen", mono: "Q", color: "#615CED" },
    { id: "kimi", name: "Kimi", mono: "K", color: "#1F1F1F" },
    { id: "doubao", name: "豆包", nameEn: "Doubao", mono: "豆", color: "#3C7BFF" },
    { id: "glm", name: "智谱清言", nameEn: "GLM", mono: "智", color: "#3859FF" },
    { id: "ernie", name: "文心一言", nameEn: "ERNIE", mono: "文", color: "#2468F2" },
    { id: "copilot", name: "Copilot", mono: "Co", color: "#0B7BD4" },
    { id: "perplexity", name: "Perplexity", mono: "P", color: "#1F8A8A" },
    { id: "mistral", name: "Mistral", mono: "M", color: "#FA520F" },
    { id: "llama", name: "Llama", mono: "L", color: "#0866FF" },
  ];
  let selectedTags = new Set();
  let profileSynced = true; // last known server-sync state, kept across re-renders

  function renderAiTags() {
    const grid = $("pf-tags");
    if (!grid) return;
    const en = !curLang().startsWith("zh");
    grid.innerHTML = AI_VENDORS.map((v) => {
      const on = selectedTags.has(v.id);
      const label = escapeHtml(en && v.nameEn ? v.nameEn : v.name);
      const ic = v.icon
        ? `<span class="ai-tag-ic"><img src="${v.icon}" alt="" /></span>`
        : `<span class="ai-tag-ic is-mono" style="background:${v.color}">${escapeHtml(v.mono)}</span>`;
      return `<button type="button" class="ai-tag${on ? " is-on" : ""}" data-tag="${v.id}" aria-pressed="${on}">${ic}<span>${label}</span></button>`;
    }).join("");
    if ($("pf-tags-meta")) $("pf-tags-meta").textContent = t().pfTagsMeta(selectedTags.size);
  }

  // Deterministic avatar hue from the account name, so each user keeps the same colour.
  function avatarHue(seed) {
    let h = 0;
    for (const ch of String(seed || "")) h = (h * 31 + ch.codePointAt(0)) % 360;
    return h;
  }

  function displayName() {
    return (settings.nickname || "").trim() || (settings.user_email || "").split("@")[0] || "LumaIP";
  }

  function fillProfile(p, synced) {
    const d = t();
    if (p) {
      settings.nickname = p.nickname || "";
      settings.user_email = p.email || "";
      settings.ai_tags = p.ai_tags || [];
    }
    const name = displayName();
    const av = $("pf-avatar");
    if (av) {
      av.textContent = Array.from(name)[0] || "?";
      av.style.setProperty("--av-hue", avatarHue(settings.user_email || name));
    }
    if ($("pf-name")) $("pf-name").textContent = name;
    if ($("about-user-email")) $("about-user-email").textContent = settings.user_email || "--";
    if ($("pf-nickname")) $("pf-nickname").value = settings.nickname || "";
    if ($("pf-email")) $("pf-email").value = settings.user_email || "";
    if (typeof synced === "boolean") profileSynced = synced;
    const pill = $("pf-sync-pill");
    if (pill) {
      pill.textContent = profileSynced ? d.pfSignedIn : d.pfLocalOnly;
      pill.className = `pill ${profileSynced ? "is-good" : "is-idle"}`;
    }
    selectedTags = new Set(settings.ai_tags || []);
    renderAiTags();
  }

  async function loadProfile() {
    fillProfile(null);
    try {
      const p = await goApp()?.GetProfile();
      if (p) {
        fillProfile(p, p.synced);
        if (p.notice) showToast(p.notice);
      }
    } catch (err) {
      // 401 clears the session on the Go side: fall back to the sign-in form.
      const s = await goApp()?.GetSettings();
      if (s) settings = s;
      updateAuthGate();
      showToast(String(err || "Error"));
    }
  }

  function setFormError(id, msg) {
    const el = $(id);
    if (!el) return;
    el.textContent = msg || "";
    el.classList.toggle("hidden", !msg);
  }

  function updateAuthGate() {
    const authed = Boolean(settings.auth_token);
    const d = t();
    const acc = $("btn-account");
    if (acc) {
      acc.classList.toggle("is-authed", authed);
      const initial = (Array.from(displayName())[0] || "?").toUpperCase();
      $("account-btn-label").textContent = authed ? initial : d.accountLogin;
      acc.title = authed ? d.accountTipAuthed(settings.user_email || "") : d.accountTip;
    }
    $("score-pop-login")?.classList.toggle("hidden", authed);
    if ($("score-pop-login-text")) $("score-pop-login-text").textContent = d.scorePopLogin;
    if ($("btn-score-login")) $("btn-score-login").textContent = d.localCtaLogin;
    $("account-guest")?.classList.toggle("hidden", authed);
    $("account-logged")?.classList.toggle("hidden", !authed);
    if (authed) fillProfile(null);
    if (!authed) {
      requestAnimationFrame(() => updateSegThumb("seg-auth-mode", true));
    }
  }

  function bindUI() {
    $("seg-auth-mode")?.addEventListener("click", (e) => {
      const btn = e.target.closest(".seg-btn");
      if (!btn) return;
      setAuthMode(btn.dataset.val);
    });

    $("auth-form")?.addEventListener("submit", async (e) => {
      e.preventDefault();
      const account = $("auth-account")?.value.trim() || "";
      const email = $("auth-email")?.value.trim() || "";
      const pass = $("auth-password")?.value || "";
      const nick = $("auth-nickname")?.value.trim() || "";
      const errEl = $("auth-error");
      const subBtn = $("btn-auth-submit");
      errEl?.classList.add("hidden");
      if (authMode === "login" && !account) {
        if (errEl) { errEl.textContent = t().authNeedAccount; errEl.classList.remove("hidden"); }
        return;
      }
      if (subBtn) {
        subBtn.disabled = true;
        subBtn.textContent = t().authWorking;
      }
      try {
        const saved = authMode === "login"
          ? await goApp()?.AuthLogin(account, pass)
          : await goApp()?.AuthRegister(email, pass, nick);
        if (saved && saved.auth_token) {
          settings = saved;
          if ($("auth-password")) $("auth-password").value = "";
          updateAuthGate();
          loadProfile();
          showToast(t().toastBetaJoined);
        }
      } catch (err) {
        if (errEl) {
          errEl.textContent = String(err || "Error");
          errEl.classList.remove("hidden");
        }
      } finally {
        if (subBtn) {
          subBtn.disabled = false;
          subBtn.textContent = authMode === "login" ? t().authSubmitLogin : t().authSubmitReg;
        }
      }
    });

    $("btn-logout")?.addEventListener("click", async () => {
      try {
        settings = await goApp()?.AuthLogout();
      } catch (_) {
        settings.auth_token = "";
        settings.user_email = "";
      }
      ["pw-old", "pw-new", "pw-confirm"].forEach((id) => { if ($(id)) $(id).value = ""; });
      setFormError("pf-error", "");
      setFormError("pw-error", "");
      updateAuthGate();
      showToast(t().toastLoggedOut);
    });
    $("btn-how")?.addEventListener("click", openHowSheet);
    $("btn-how-close")?.addEventListener("click", closeHowSheet);
    $("btn-how-done")?.addEventListener("click", closeHowSheet);
    $("how-overlay")?.addEventListener("click", (e) => { if (e.target.id === "how-overlay") closeHowSheet(); });
    document.addEventListener("keydown", (e) => { if (e.key === "Escape") closeHowSheet(); });
    $("seg-lang")?.addEventListener("click", async (e) => {
      const btn = e.target.closest(".seg-btn");
      if (!btn) return;
      const nextLang = LANGS.includes(btn.dataset.val) ? btn.dataset.val : "zh";
      setSegValue("seg-lang", nextLang);
      if (nextLang !== settings.language) {
        settings.language = nextLang;
        applyLanguage();
        await autoSaveSettings({ language: nextLang }, t().toastLang);
      }
    });

    $("seg-interval")?.addEventListener("click", (e) => {
      const btn = e.target.closest(".seg-btn");
      if (!btn) return;
      const val = parseInt(btn.dataset.val, 10) || 30;
      setSegValue("seg-interval", val);
      autoSaveSettings({ interval_seconds: val }, btn.textContent);
    });

    $("seg-theme")?.addEventListener("click", (e) => {
      const btn = e.target.closest(".seg-btn");
      if (!btn) return;
      setSegValue("seg-theme", btn.dataset.val);
      applyTheme(btn.dataset.val);
      autoSaveSettings({ theme: btn.dataset.val }, btn.textContent);
    });

    $("seg-sensitivity")?.addEventListener("click", (e) => {
      const btn = e.target.closest(".seg-btn");
      if (!btn) return;
      const val = parseInt(btn.dataset.val, 10) || 65;
      setSegValue("seg-sensitivity", val);
      autoSaveSettings({ min_health_score: val }, btn.textContent);
    });

    $("region-chips")?.addEventListener("click", (e) => {
      const btn = e.target.closest(".rchip");
      if (!btn) return;
      const cc = btn.dataset.cc || "";
      let next = [];
      if (cc !== "") {
        const set = new Set((settings.allowed_regions || []).map((x) => String(x).toUpperCase()));
        if (set.has(cc)) set.delete(cc);
        else set.add(cc);
        next = Array.from(set);
      }
      settings.allowed_regions = next;
      renderRegionChips();
      autoSaveSettings({ allowed_regions: next });
    });

    $("set-autostart")?.addEventListener("change", (e) => {
      autoSaveSettings({ auto_start: Boolean(e.target.checked) });
    });
    $("set-notify")?.addEventListener("change", (e) => {
      autoSaveSettings({ notify_on_risk: Boolean(e.target.checked) });
    });
    $("set-autokill")?.addEventListener("change", (e) => {
      autoSaveSettings({ auto_kill_switch: Boolean(e.target.checked) });
    });
    $("set-autoswitch")?.addEventListener("change", (e) => {
      autoSaveSettings({ auto_switch_node: Boolean(e.target.checked) });
    });
    // Opacity slider: the window follows the thumb live; the value is saved when it is released.
    $("set-opacity")?.addEventListener("input", (e) => {
      settings.window_opacity = Number(e.target.value);
      applyOpacity();
    });
    $("set-opacity")?.addEventListener("change", (e) => {
      settings.window_opacity = Number(e.target.value);
      applyOpacity();
      autoSaveSettings({ window_opacity: settings.window_opacity });
    });
    $("set-ipv6leak")?.addEventListener("change", (e) => {
      const on = Boolean(e.target.checked);
      settings.check_ipv6_leak = on;
      if (lastReport) renderReport(lastReport);
      autoSaveSettings({ check_ipv6_leak: on });
    });
    $("set-aisplit")?.addEventListener("change", (e) => {
      autoSaveSettings({ check_ai_split: Boolean(e.target.checked) });
    });
    $("set-localdns")?.addEventListener("change", (e) => {
      autoSaveSettings({ check_local_dns: Boolean(e.target.checked) });
    });
    $("set-autoflush")?.addEventListener("change", (e) => {
      autoSaveSettings({ auto_flush_dns: Boolean(e.target.checked) });
    });
    $("set-envproxy")?.addEventListener("change", (e) => {
      autoSaveSettings({ check_env_proxy: Boolean(e.target.checked) });
    });
    $("set-checktz")?.addEventListener("change", (e) => {
      autoSaveSettings({ check_timezone: Boolean(e.target.checked) });
    });
    $("set-check-proxyhdr")?.addEventListener("change", (e) => {
      autoSaveSettings({ check_proxy_header: Boolean(e.target.checked) });
    });
    $("set-strict-native")?.addEventListener("change", (e) => {
      autoSaveSettings({ strict_native_ip: Boolean(e.target.checked) });
    });

    const scorePop = $("score-popover");
    $("score-orb")?.addEventListener("click", (e) => {
      e.stopPropagation();
      scorePop?.classList.toggle("hidden");
    });
    $("btn-score-login")?.addEventListener("click", (e) => {
      e.stopPropagation();
      scorePop?.classList.add("hidden");
      openAccountPane();
    });
    $("btn-account")?.addEventListener("click", () => {
      if (!$("account-view").classList.contains("hidden")) closeAccountPane(); // second click returns
      else openAccountPane();
    });
    $("btn-account-back")?.addEventListener("click", closeAccountPane);

    $("pf-tags")?.addEventListener("click", (e) => {
      const btn = e.target.closest(".ai-tag");
      if (!btn) return;
      const id = btn.dataset.tag;
      if (selectedTags.has(id)) selectedTags.delete(id);
      else selectedTags.add(id);
      renderAiTags();
    });

    $("btn-pf-save")?.addEventListener("click", async () => {
      const d = t();
      const btn = $("btn-pf-save");
      setFormError("pf-error", "");
      btn.disabled = true;
      btn.textContent = d.pfSaving;
      try {
        const p = await goApp()?.UpdateProfile(
          $("pf-nickname")?.value.trim() || "",
          $("pf-email")?.value.trim() || "",
          Array.from(selectedTags)
        );
        fillProfile(p, p?.synced);
        updateAuthGate();
        showToast(p?.notice || d.pfSaved);
      } catch (err) {
        setFormError("pf-error", String(err || "Error"));
        const s = await goApp()?.GetSettings();
        if (s && !s.auth_token) { settings = s; updateAuthGate(); }
      } finally {
        btn.disabled = false;
        btn.textContent = t().pfSave;
      }
    });

    $("btn-pw-save")?.addEventListener("click", async () => {
      const d = t();
      const oldPw = $("pw-old")?.value || "";
      const newPw = $("pw-new")?.value || "";
      if (newPw !== ($("pw-confirm")?.value || "")) {
        setFormError("pw-error", d.pwMismatch);
        return;
      }
      const btn = $("btn-pw-save");
      setFormError("pw-error", "");
      btn.disabled = true;
      btn.textContent = d.pwSaving;
      try {
        await goApp()?.ChangePassword(oldPw, newPw);
        ["pw-old", "pw-new", "pw-confirm"].forEach((id) => { if ($(id)) $(id).value = ""; });
        showToast(d.pwChanged);
      } catch (err) {
        setFormError("pw-error", String(err || "Error"));
        const s = await goApp()?.GetSettings();
        if (s && !s.auth_token) { settings = s; updateAuthGate(); }
      } finally {
        btn.disabled = false;
        btn.textContent = t().pwSave;
      }
    });
    $("row-dns")?.addEventListener("click", () => {
      $("dns-detail-row")?.classList.toggle("hidden");
    });
    $("btn-flush-dns")?.addEventListener("click", async () => {
      try {
        await goApp()?.FlushDNSCacheNow();
        showToast(t().toastDnsFlushed);
        loadDefenseHistory();
      } catch (err) {
        showToast(String(err || "Error"));
      }
    });

    $("btn-sync")?.addEventListener("click", () => goApp()?.SyncNow());

    $("btn-mask")?.addEventListener("click", async () => {
      settings.mask_ip = !settings.mask_ip;
      syncMaskIcon();
      if (lastReport) renderReport(lastReport);
      await goApp()?.SaveSettings(settings);
      showToast(settings.mask_ip ? t().toastMaskOn : t().toastMaskOff);
    });

    $("ip-value")?.addEventListener("click", async () => {
      if (!lastReport?.exit_ip) return;
      await goApp()?.CopyText(lastReport.exit_ip);
      showToast(t().toastCopied);
    });

    $("settings-nav")?.addEventListener("click", (e) => {
      const btn = e.target.closest(".snav-btn");
      if (!btn) return;
      switchSettingsPane(btn.dataset.spane, false);
    });

    document.querySelectorAll(".about-link-row").forEach((btn) => {
      btn.addEventListener("click", () => {
        const u = btn.dataset.url;
        if (u) goApp()?.OpenExternal(u);
      });
    });

    $("btn-settings")?.addEventListener("click", () => {
      $("account-view")?.classList.add("hidden");
      $("btn-account")?.classList.remove("is-open");
      const inSettings = !$("settings-view").classList.contains("hidden");
      if (inSettings) {
        $("settings-view").classList.add("hidden");
        $("main-view").classList.remove("hidden");
        $("btn-settings")?.classList.remove("is-active");
      } else {
        $("main-view").classList.add("hidden");
        $("settings-view").classList.remove("hidden");
        $("btn-settings")?.classList.add("is-active");
        fillSettingsForm();
      }
    });

    window.addEventListener("resize", () => {
      updateSegThumb("seg-interval", true);
      updateSegThumb("seg-theme", true);
      updateSegThumb("seg-lang", true);
      updateSegThumb("seg-sensitivity", true);
    });

    $("btn-back")?.addEventListener("click", () => {
      $("settings-view").classList.add("hidden");
      $("main-view").classList.remove("hidden");
      $("btn-settings")?.classList.remove("is-active");
    });

    $("btn-save-settings")?.addEventListener("click", async () => {
      const next = {
        ...settings,
        backup_node: $("set-backup-node").value.trim(),
        clash_api: $("set-clash-api").value.trim(),
        clash_secret: $("set-clash-secret").value.trim(),
      };
      try {
        settings = await goApp()?.SaveSettings(next);
        showToast(t().toastSaved);
        goApp()?.SyncNow();
      } catch (_) {
        showToast(t().toastSaveErr);
      }
    });

    $("btn-open-web")?.addEventListener("click", () => goApp()?.OpenWebDashboard());
    $("btn-pin")?.addEventListener("click", async () => {
      try {
        const on = await goApp()?.ToggleAlwaysOnTop();
        $("btn-pin")?.classList.toggle("is-pinned", Boolean(on));
        showToast(on ? t().toastPinnedWin : t().toastUnpinnedWin);
      } catch (_) {}
    });
    $("btn-min")?.addEventListener("click", () => goApp()?.MinimizeWindow());

    // Quick Clash Node Switcher in Hero Card
    const nodePop = $("node-popover");
    const proxyWrap = document.querySelector(".proxy-pill-wrap");
    $("proxy-node-trigger")?.addEventListener("click", async (e) => {
      if (!lastReport?.proxy?.clash_detected) return;
      e.stopPropagation();
      if (!nodePop.classList.contains("hidden")) {
        nodePop.classList.add("hidden");
        proxyWrap?.classList.remove("open");
        return;
      }
      const listEl = $("node-pop-list");
      listEl.innerHTML = `<div class="hist-empty">${t().detecting}</div>`;
      nodePop.classList.remove("hidden");
      proxyWrap?.classList.add("open");
      try {
        const res = await goApp()?.GetClashNodes();
        if (!res?.ready || !res.nodes?.length) {
          listEl.innerHTML = `<div class="hist-empty">${t().noClashNodes}</div>`;
          return;
        }
        listEl.innerHTML = res.nodes
          .map((n) => nodeOptHtml(n, n === res.now))
          .join("");
      } catch (_) {
        listEl.innerHTML = `<div class="hist-empty">${t().noClashNodes}</div>`;
      }
    });
    $("btn-pick-purest")?.addEventListener("click", async (e) => {
      e.stopPropagation();
      const btn = $("btn-pick-purest");
      if (btn) { btn.disabled = true; btn.classList.add("is-busy"); $("pick-purest-label").textContent = t().pickingPurest; }
      try {
        const res = await goApp()?.PickPurestClashNode();
        nodePop?.classList.add("hidden");
        proxyWrap?.classList.remove("open");
        if (res?.node) showToast(t().toastPurestOk(res.node, res.latency_ms || 0));
      } catch (err) {
        showToast(String(err || "Error"));
      } finally {
        if (btn) { btn.disabled = false; btn.classList.remove("is-busy"); $("pick-purest-label").textContent = t().pickPurest; }
      }
    });

    $("node-pop-list")?.addEventListener("click", async (e) => {
      const btn = e.target.closest(".node-opt");
      if (!btn) return;
      const node = btn.dataset.node;
      nodePop.classList.add("hidden");
      proxyWrap?.classList.remove("open");
      showToast(t().toastSwitching);
      try {
        await goApp()?.SelectClashNode(node);
        showToast(t().toastSwitched(node));
      } catch (err) {
        showToast(String(err || "Error"));
      }
    });

    // Backup Node Picker in Preferences -> Network
    const bPop = $("backup-node-popover");
    $("btn-pick-backup")?.addEventListener("click", async (e) => {
      e.stopPropagation();
      if (!bPop.classList.contains("hidden")) {
        bPop.classList.add("hidden");
        return;
      }
      const listEl = $("backup-node-list");
      listEl.innerHTML = `<div class="hist-empty">${t().detecting}</div>`;
      bPop.classList.remove("hidden");
      try {
        const res = await goApp()?.GetClashNodes();
        if (!res?.ready || !res.nodes?.length) {
          listEl.innerHTML = `<div class="hist-empty">${t().noClashNodes}</div>`;
          return;
        }
        const cur = $("set-backup-node")?.value.trim() || "";
        listEl.innerHTML = res.nodes
          .map((n) => nodeOptHtml(n, n === cur))
          .join("");
      } catch (_) {
        listEl.innerHTML = `<div class="hist-empty">${t().noClashNodes}</div>`;
      }
    });
    $("backup-node-list")?.addEventListener("click", (e) => {
      const btn = e.target.closest(".node-opt");
      if (!btn) return;
      const node = btn.dataset.node;
      if ($("set-backup-node")) { $("set-backup-node").value = node; $("set-backup-node").title = node; }
      bPop.classList.add("hidden");
      autoSaveSettings({ backup_node: node }, t().toastSaved);
    });

    document.addEventListener("click", (e) => {
      if (!e.target.closest(".backup-picker-row")) bPop?.classList.add("hidden");
      if (!e.target.closest(".proxy-pill-wrap")) {
        nodePop?.classList.add("hidden");
        proxyWrap?.classList.remove("open");
      }
      if (!e.target.closest(".backup-picker-row")) {
        bPop?.classList.add("hidden");
      }
      if (!e.target.closest(".score-orb-wrap")) {
        scorePop?.classList.add("hidden");
      }
    });

    document.addEventListener("keydown", (e) => {
      if (e.key !== "Escape") return;
      if (scorePop && !scorePop.classList.contains("hidden")) {
        scorePop.classList.add("hidden");
        return;
      }
      if (nodePop && !nodePop.classList.contains("hidden")) {
        nodePop.classList.add("hidden");
        proxyWrap?.classList.remove("open");
        return;
      }
      if (bPop && !bPop.classList.contains("hidden")) {
        bPop.classList.add("hidden");
        return;
      }
      if ($("settings-view") && !$("settings-view").classList.contains("hidden")) {
        $("settings-view").classList.add("hidden");
        $("main-view").classList.remove("hidden");
        $("btn-settings")?.classList.remove("is-active");
      }
    });

    // Defense History Clear
    $("btn-clear-history")?.addEventListener("click", async () => {
      try {
        await goApp()?.ClearDefenseHistory();
        renderDefenseHistory([]);
      } catch (_) {}
    });

    // Check for Update in About
    $("btn-check-update")?.addEventListener("click", async () => {
      if (latestUpdateInfo?.has_update && latestUpdateInfo.release_url) {
        goApp()?.OpenExternal(latestUpdateInfo.release_url);
        return;
      }
      await runUpdateCheck(false);
    });

    $("btn-lock-ip")?.addEventListener("click", async () => {
      try {
        settings = await goApp()?.ToggleLockTrustedIP();
        showToast(settings.trusted_ip ? t().toastPinned(settings.trusted_ip) : t().toastUnpinned);
        const st = await goApp()?.GetGuardStatus();
        renderGuardStatus(st);
      } catch (_) {}
    });

    $("btn-switch-node")?.addEventListener("click", async () => {
      showToast(t().toastSwitching);
      try {
        const node = await goApp()?.SwitchSafeNodeNow();
        showToast(t().toastSwitched(node));
      } catch (err) {
        showToast(String(err || "Error"));
      }
    });

    $("btn-local-cta")?.addEventListener("click", () => {
      if ($("btn-local-cta").dataset.action === "login") openAccountPane();
      else goApp()?.SyncNow();
    });

    $("guard-toggle")?.addEventListener("click", () => {
      if (!$("guard-toggle").classList.contains("is-expandable")) return;
      guardExpanded = !guardExpanded;
      applyGuardExpanded();
    });

    // Killing every proxy connection is disruptive: require a second click within 3s.
    let killArmTimer = null;
    const disarmKill = () => {
      const b = $("btn-kill-conn");
      clearTimeout(killArmTimer);
      killArmTimer = null;
      if (b) {
        b.classList.remove("is-armed");
        b.textContent = t().killConn;
      }
    };
    $("btn-kill-conn")?.addEventListener("click", async () => {
      const b = $("btn-kill-conn");
      if (!killArmTimer) {
        b.classList.add("is-armed");
        b.textContent = t().killConfirm;
        killArmTimer = setTimeout(disarmKill, 3000);
        return;
      }
      disarmKill();
      try {
        await goApp()?.KillConnectionsNow();
        showToast(t().toastKilled);
      } catch (err) {
        showToast(String(err || "Error"));
      }
    });

    $("btn-close")?.addEventListener("click", () => goApp()?.HideWindow());
  }

  function initAppleTooltips() {
    const tip = $("apple-tooltip");
    if (!tip) return;
    document.querySelectorAll("[title]").forEach((el) => {
      const txt = el.getAttribute("title");
      if (txt) {
        el.dataset.tip = txt;
        el.removeAttribute("title");
      }
    });

    let hoverTimer = null;
    const hide = () => {
      clearTimeout(hoverTimer);
      tip.classList.remove("show");
    };

    const showFor = (el) => {
      const text = el.dataset.tip;
      if (!text) return;
      tip.textContent = text;
      tip.classList.remove("show");
      tip.style.left = "0px";
      tip.style.top = "0px";
      const r = el.getBoundingClientRect();
      const tw = tip.offsetWidth;
      const th = tip.offsetHeight;
      const margin = 10;
      let left = r.left + r.width / 2 - tw / 2;
      left = Math.max(margin, Math.min(window.innerWidth - tw - margin, left));
      let top = r.bottom + 8;
      if (top + th > window.innerHeight - margin && r.top - th - 8 > margin) {
        top = r.top - th - 8;
      }
      tip.style.left = `${Math.round(left)}px`;
      tip.style.top = `${Math.round(top)}px`;
      tip.classList.add("show");
    };

    document.addEventListener("pointerover", (e) => {
      const el = e.target.closest("[data-tip]");
      if (!el) return;
      clearTimeout(hoverTimer);
      hoverTimer = setTimeout(() => showFor(el), 220);
    });
    document.addEventListener("pointerout", (e) => {
      if (e.target.closest("[data-tip]")) hide();
    });
    document.addEventListener("pointerdown", hide);
    document.addEventListener("scroll", hide, true);
  }

  function renderDefenseHistory(items) {
    const el = $("guard-history-list");
    if (!el) return;
    if (!items || !items.length) {
      el.innerHTML = `<div class="hist-empty">${t().historyEmpty}</div>`;
      return;
    }
    el.innerHTML = items
      .map((ev) => `<div class="hist-item"><span class="hist-dot is-${escapeHtml(ev.level || "info")}"></span><span class="hist-time tabular">${escapeHtml(ev.time)}</span><span class="hist-msg">${escapeHtml(ev.summary)}</span></div>`)
      .join("");
  }

  async function loadDefenseHistory() {
    try {
      const items = await goApp()?.GetDefenseHistory();
      renderDefenseHistory(items || []);
    } catch (_) {}
  }

  async function runUpdateCheck(silent = true) {
    const valEl = $("val-about-update");
    if (!silent && valEl) valEl.textContent = t().updateChecking;
    try {
      const info = await goApp()?.CheckForUpdate();
      if (!info) return;
      latestUpdateInfo = info;
      if (info.error) {
        if (!silent && valEl) valEl.textContent = info.error;
        return;
      }
      if (info.has_update) {
        $("btn-settings")?.classList.add("has-update");
        if (valEl) {
          valEl.textContent = t().updateAvail(info.latest_version);
          valEl.classList.add("is-update");
        }
      } else {
        $("btn-settings")?.classList.remove("has-update");
        if (valEl) {
          valEl.textContent = t().updateLatest(info.current_version);
          valEl.classList.remove("is-update");
        }
      }
    } catch (_) {
      if (!silent && valEl) valEl.textContent = t().updateClick;
    }
  }

  // iOS Settings-style icon tiles on preference rows, keyed by the control inside each row.
  const SET_ICONS = {
    "set-autostart": ["#34c759", `<path d="M12 3v8"/><path d="M6.6 6.6a8 8 0 1 0 10.8 0"/>`],
    "seg-interval": ["#0a84ff", `<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>`],
    "seg-theme": ["#5856d6", `<circle cx="12" cy="12" r="8.5"/><path d="M12 3.5a8.5 8.5 0 0 1 0 17z" fill="currentColor"/>`],
    "set-opacity": ["#30b0c7", `<rect x="3.5" y="3.5" width="12" height="12" rx="2.5"/><rect x="8.5" y="8.5" width="12" height="12" rx="2.5" fill="currentColor" fill-opacity="0.35"/>`],
    "seg-lang": ["#007aff", `<path d="M4 6h9M8.5 4v2M6 6c.5 3 2.5 5.5 5 6.5M11 6c-.6 3.5-3 6.5-6 8"/><path d="M12.5 20l3.5-8 3.5 8M13.8 17h4.4"/>`],
    "set-notify": ["#ff3b30", `<path d="M6 16V11a6 6 0 0 1 12 0v5l1.5 2h-15z"/><path d="M10 20.5a2 2 0 0 0 4 0"/>`],
    "seg-sensitivity": ["#ff9500", `<path d="M4 16a8 8 0 1 1 16 0"/><path d="M12 16l3.5-5"/>`],
    "set-autokill": ["#ff3b30", `<circle cx="12" cy="12" r="8.5"/><path d="M6 6l12 12"/>`],
    "set-autoswitch": ["#34c759", `<path d="M4 8h13l-3-3M20 16H7l3 3"/>`],
    "set-ipv6leak": ["#af52de", `<circle cx="12" cy="5.5" r="2"/><circle cx="5.5" cy="18" r="2"/><circle cx="18.5" cy="18" r="2"/><path d="M11 7.3L6.5 16.2M13 7.3l4.5 8.9M7.5 18h9"/>`],
    "region-chips": ["#0a84ff", `<path d="M12 21s-6.5-5.6-6.5-11a6.5 6.5 0 0 1 13 0C18.5 15.4 12 21 12 21z"/><circle cx="12" cy="10" r="2.3"/>`],
    "set-aisplit": ["#ff2d55", `<path d="M12 21v-7M12 14L6 6M12 14l6-8M4 6h4M16 6h4"/>`],
    "set-localdns": ["#5856d6", `<rect x="4" y="4" width="16" height="6" rx="2"/><rect x="4" y="14" width="16" height="6" rx="2"/><path d="M8 7h.01M8 17h.01"/>`],
    "set-autoflush": ["#30b0c7", `<path d="M20 12a8 8 0 1 1-2.3-5.6L20 9"/><path d="M20 4v5h-5"/>`],
    "set-envproxy": ["#8e8e93", `<rect x="3.5" y="4.5" width="17" height="15" rx="2.5"/><path d="M7.5 10l3 2.5-3 2.5M13 15h4"/>`],
    "set-checktz": ["#ff9500", `<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.3 2.4 3.3 5.2 3.3 8.5s-1 6.1-3.3 8.5"/>`],
    "set-check-proxyhdr": ["#a2845e", `<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><circle cx="12" cy="12" r="2.8"/>`],
    "set-strict-native": ["#34c759", `<path d="M4 11l8-7 8 7"/><path d="M6 10v10h12V10"/>`],
    "set-backup-node": ["#ff9500", `<path d="M12 3.5l2.6 5.3 5.9.9-4.3 4.1 1 5.8L12 16.9l-5.2 2.7 1-5.8L3.5 9.7l5.9-.9z"/>`],
    "set-clash-api": ["#0a84ff", `<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7"/><path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7"/>`],
    "set-clash-secret": ["#8e8e93", `<circle cx="8" cy="15" r="4"/><path d="M11 12l8.5-8.5M16 7l2.5 2.5M18.5 4.5L21 7"/>`],
    "btn-check-update": ["#0a84ff", `<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5v8M8.5 12.5L12 16l3.5-3.5"/>`],
  };
  const LINK_ICONS = [
    ["#8e8e93", `<circle cx="12" cy="8.5" r="3.5"/><path d="M5 20a7 7 0 0 1 14 0"/>`],
    ["#636366", `<path d="M8.5 8L4.5 12l4 4M15.5 8l4 4-4 4M13.5 5.5l-3 13"/>`],
    ["#30b0c7", `<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.3 2.4 3.3 5.2 3.3 8.5s-1 6.1-3.3 8.5c-2.3-2.4-3.3-5.2-3.3-8.5s1-6.1 3.3-8.5z"/>`],
  ];
  function setIcoHtml([color, glyph]) {
    return `<span class="how-ico set-ico" style="--ico:${color}" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${glyph}</svg></span>`;
  }
  function decorateSettingsRows() {
    const place = (row, ico) => {
      if (!row || row.querySelector(":scope > .set-ico, :scope > .row-head-inline > .set-ico")) return;
      row.classList.add("has-ico");
      let host = row;
      if (row.classList.contains("stack")) {
        host = row.querySelector(":scope > .row-head-inline");
        if (!host) {
          // Title-only stacked row: give it a header line so the tile sits beside the title.
          host = document.createElement("div");
          host.className = "row-head-inline";
          row.prepend(host);
          const title = row.querySelector(":scope > .row-title");
          if (title) host.append(title);
        }
      }
      host.insertAdjacentHTML("afterbegin", setIcoHtml(ico));
    };
    for (const [id, ico] of Object.entries(SET_ICONS)) place($(id)?.closest(".list-row"), ico);
    document.querySelectorAll("#settings-view .about-link-row[data-url]").forEach((row, i) => place(row, LINK_ICONS[i % LINK_ICONS.length]));
  }

  async function boot() {
    initAppleTooltips();
    decorateSettingsRows();
    bindUI();
    if (window.runtime?.EventsOn) {
      window.runtime.EventsOn("prism:syncing", (flag) => setSpinning(flag));
      window.runtime.EventsOn("prism:report", (rep) => renderReport(rep));
      // Each AI site reports as soon as it answers (or times out); the full report follows.
      window.runtime.EventsOn("prism:probe", (p) => {
        if (!p?.name) return;
        renderAiTile(p.name, { reachable: p.reachable, latency_ms: p.latency_ms, attempts: p.attempts, reason: p.reason });
        const tile = $(`meta-${p.name}`)?.closest(".ai-row, .ai-tile, li, .list-row");
        tile?.classList.remove("just-in"); void tile?.offsetWidth; tile?.classList.add("just-in");
      });
      window.runtime.EventsOn("prism:guard", (g) => {
        renderGuardStatus(g);
        if ($("spane-guard")?.classList.contains("active")) loadDefenseHistory();
      });
    }
    setTimeout(() => runUpdateCheck(true), 5000);
    try {
      const s = await goApp()?.GetSettings();
      if (s) {
        settings = s;
        applyTheme(settings.theme);
        applyOpacity();
        syncMaskIcon();
      }
      applyLanguage();
      updateAuthGate();
      const prev = await goApp()?.GetLastReport();
      if (prev && (prev.ok || prev.error)) renderReport(prev);
      // A finished report means the startup check is done (its "syncing" events may have fired
      // before this page subscribed); otherwise keep the live indicator running until it ends.
      setSpinning(!(prev && (prev.ok || prev.error)));
      const gs = await goApp()?.GetGuardStatus();
      if (gs) renderGuardStatus(gs);
    } catch (_) {
      applyLanguage();
      updateAuthGate();
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
