export const updater = {
  chipNewVersion: "新版本 {version}",
  chipUpdateBadge: "更新",
  chipLaptopHasUpdate: "有更新",
  chipDownloadingWide: "下载中 {percent}%{speedPart}",
  chipDownloadingSpeedPart: " · {speed}",
  chipVerifyingWide: "正在校验 SHA-256…",
  chipReadyWide: "已校验 · 点击静默重启",
  chipReadyLaptop: "重启更新",
  chipInstallingWide: "正在静默更新并重启…",
  chipInstallingLaptop: "正在更新…",
  chipErrorWide: "更新异常 · 重试",
  chipErrorLaptop: "重试",
  chipTooltipAvailable: "发现新版本 {version} · 点击查看并更新",
  chipTooltipDownloading: "后台下载 {version}（{percent}%）· 点击查看详情",
  chipTooltipVerifying: "正在执行 SHA-256 完整性校验…",
  chipTooltipReady: "新版本 {version} 已通过 SHA-256 校验 · 点击静默重启升级",
  chipTooltipError: "更新失败：{error}",

  popHeading: "发现新版本",
  popCurrentLabel: "当前版本",
  popSizeLabel: "安装包大小",
  popVerifyLabel: "安全校验",
  popVerifyValue: "SHA-256 强校验",
  popHighlightsTitle: "本次更新亮点",
  popHighlightsFallback: "包含体验优化、协议稳定性增强与安全修复",
  popSilentHint:
    "点击更新后将在后台自动下载校验，随后静默升级并自动重启，无需手动点安装向导",
  popComposeHoldHint:
    "检测到正在编辑邮件草稿，下载校验完成后将等待你确认再重启",
  popSkipBtn: "跳过此版本",
  popFullNotesBtn: "完整日志",
  popSilentUpdateBtn: "一键静默更新",
  popCancelDownloadBtn: "取消下载",
  popSilentRestartBtn: "立即静默重启",
  popRetryDownloadBtn: "重新下载",
  popOpenFolderBtn: "安装包目录",
  popDownloadingStage: "正在后台下载更新包… {percent}%",
  popVerifyingStage: "正在比对 SHA256SUMS.txt 摘要…",
  popReadyStage: "SHA-256 校验通过，随时可静默覆盖并重启",
  popInstallingStage: "正在启动静默安装程序并优雅退出…",

  toastReadyAutoRestartTitle: "新版本 {version} 已校验就绪，3 秒后静默重启更新",
  toastReadyAutoRestartAction: "稍后重启",
  toastReadyDraftSafeTitle: "新版本 {version} 已下载并校验就绪",
  toastReadyDraftSafeDetail:
    "你正在撰写邮件，可在顶栏点击「已校验 · 点击静默重启」完成升级",
  toastSkippedTitle: "已跳过版本 {version} 的自动提醒",
  toastUpToDateTitle: "当前已是最新版本（{version}）",
  toastCheckFailedTitle: "检查更新失败",

  aboutHeaderSub:
    "查看当前版本、构建通道与自动更新配置，获取最新功能与安全修复",
  aboutFooterHasUpdate: "有新版本",
  aboutStatusLatest: "当前最新",
  aboutStatusHasUpdate: "可更新 {version}",
  aboutStatusDownloading: "下载更新中 {percent}%",
  aboutStatusReady: "已就绪待重启",
  aboutCheckNowBtn: "立即检查更新",
  aboutCheckingBtn: "检查中…",
  aboutLastCheckedLabel: "上次检查：{time}",
  aboutNeverCheckedLabel: "尚未检查更新",
  aboutCardBannerAvailable:
    "发现新版本 {version}，支持后台下载校验并静默覆盖重启",
  aboutCardBannerDownloading: "正在后台下载 {version}（{percent}%{speedPart}）",
  aboutCardBannerVerifying: "正在执行 SHA-256 哈希完整性校验…",
  aboutCardBannerReady:
    "新版本 {version} 已通过 SHA-256 强校验，点击即可静默升级并自动重启",
  aboutCardBannerError: "更新异常：{error}",
  aboutViewChangelogBtn: "查看更新日志",

  aboutPrefsCardTitle: "自动更新与发布通道",
  aboutAutoCheckTitle: "启动时自动检测更新",
  aboutAutoCheckDesc:
    "应用启动 10 秒后及每 12 小时在后台静默检查新版本，失败不打扰工作流",
  aboutChannelTitle: "更新接收通道偏好（GitHub Releases 订阅源）",
  aboutChannelDesc:
    "与上方当前安装包通道独立；预发布构建默认包含 Beta 测试版以便及时升级至后续 Beta 或正式版",
  aboutChannelStable: "仅稳定版",
  aboutChannelBeta: "包含 Beta 测试版",
  aboutSecurityTitle: "校验安全与静默安装说明",
  aboutSecurityDesc:
    "仅从受信任 HTTPS 源流式下载，强制比对 SHA256SUMS.txt 后执行 NSIS 静默覆盖并保留本地空间与自启配置",
  aboutSecurityBadge: "SHA-256 强校验",

  aboutLinksCardTitle: "协议、开源与诊断支持",
  aboutOfficialWebsiteBtn: "官方网站",
  aboutGithubReleasesBtn: "GitHub 发布页",
  aboutTermsCleanBtn: "查看《用户协议》",
  aboutPrivacyCleanBtn: "查看《隐私政策》",

  modalFullNotesTitle: "版本发布说明（Release Notes）",
  modalShaVerifiedLabel: "已校验 SHA-256：{hash}",
  modalManualInstallBtn: "向导模式安装",
  modalOpenDownloadDirBtn: "打开安装包目录",
  modalErrorRetryBtn: "重试检查",

  macOpenDmgBtn: "打开 DMG 安装映像",
  macRevealInFinderBtn: "在 Finder 中显示",
  macReadyStage: "SHA-256 校验通过，点击打开 DMG 拖入应用程序即可升级",
  macPopSilentHint:
    "点击下载并完成 SHA-256 校验后，将自动挂载 DMG 卷宗，拖入 Applications 覆盖即可保留全部本地数据",
  macChipReadyWide: "已校验 · 打开 DMG",
  macChipReadyLaptop: "打开 DMG",
  macChipTooltipReady:
    "新版本 {version} 已通过 SHA-256 校验 · 点击打开 DMG 安装映像",
  macToastReadyTitle: "新版本 {version} DMG 已校验就绪",
  macToastReadyDetail:
    "点击顶栏或关于页「打开 DMG 安装映像」并拖入 Applications 完成覆盖升级",
  macAboutStatusReady: "DMG 已就绪",
  macAboutCardBannerReady:
    "新版本 {version} 已通过 SHA-256 强校验，点击打开 DMG 并拖入 Applications 完成升级",
  macAboutSecurityDesc:
    "仅从受信任 HTTPS 源流式下载 Universal DMG，强制比对 SHA256SUMS.txt；覆盖升级时 100% 保留本地空间与钥匙串凭据",
  macUpgradeStepsTitle: "macOS 三步覆盖升级说明",
  macUpgradeStep1: "点击下方「打开 DMG 安装映像」自动挂载新版本磁盘卷宗；",
  macUpgradeStep2:
    "先退出当前 OmniMail（⌘Q），再将卷宗内的 OmniMail.app 拖入 Applications 文件夹选择「替换」；",
  macUpgradeStep3:
    "重新打开应用即可，位于 ~/Library/Application Support/OmniMail 的全部本地空间与缓存将无损保留。",

  linuxOpenDebBtn: "打开 DEB 安装包",
  linuxReadyStage: "SHA-256 校验通过，点击打开 DEB 或通过 apt 安装完成升级",
  linuxPopSilentHint:
    "点击下载并完成 SHA-256 校验后，可调用系统软件包安装器或 sudo apt install 覆盖升级，保留全部本地空间",
  linuxChipReadyWide: "已校验 · 打开 DEB",
  linuxChipReadyLaptop: "安装 DEB",
  linuxChipTooltipReady:
    "新版本 {version} 已通过 SHA-256 校验 · 点击打开 DEB 软件包",
  linuxToastReadyTitle: "新版本 {version} DEB 已校验就绪",
  linuxToastReadyDetail:
    "点击顶栏或关于页「打开 DEB 安装包」，或打开目录执行 sudo apt install ./OmniMail-*.deb 完成升级",
  linuxAboutStatusReady: "DEB 已就绪",
  linuxAboutCardBannerReady:
    "新版本 {version} 已通过 SHA-256 强校验，点击打开 DEB 软件包完成覆盖升级",
  linuxAboutSecurityDesc:
    "仅从受信任 HTTPS 源流式下载架构对应的 DEB 安装包，强制比对 SHA256SUMS.txt；升级时 100% 保留本地空间与钥匙串凭据",
  linuxUpgradeStepsTitle: "Linux 覆盖升级说明",
  linuxUpgradeStep1:
    "点击下方「打开 DEB 安装包」交给系统软件中心安装，或点击「打开安装包目录」；",
  linuxUpgradeStep2:
    "也可在安装包目录终端执行 sudo apt install ./OmniMail-linux-*.deb 完成覆盖安装；",
  linuxUpgradeStep3:
    "重启 OmniMail 即可，位于 ~/.local/share/OmniMail 或 ~/.cache/OmniMail 的本地数据与钥匙串凭据将无损保留。",
};
