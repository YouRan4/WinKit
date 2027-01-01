export interface SearchEntry {
  path: string
  page: string
  group: string
  label: string
  desc?: string
}

export const searchIndex: SearchEntry[] = [
  // 性能与游戏
  { path: "/performance", page: "nav.performance", group: "perf.powerPlan", label: "perf.ultimatePerf", desc: "perf.ultimatePerfDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.powerPlan", label: "perf.cState", desc: "perf.cStateDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.powerPlan", label: "perf.preventSleep", desc: "perf.preventSleepDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.powerPlan", label: "perf.powerThrottling", desc: "perf.powerThrottlingDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.powerPlan", label: "perf.disableStartupDelay", desc: "perf.disableStartupDelayDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.memory", label: "perf.superfetch", desc: "perf.superfetchDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.memory", label: "perf.memCompress", desc: "perf.memCompressDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.memory", label: "perf.bgApps", desc: "perf.bgAppsDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.memory", label: "perf.clearTemp", desc: "perf.clearTempDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.memory", label: "perf.longPaths", desc: "perf.longPathsDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.display", label: "perf.fullscreen", desc: "perf.fullscreenDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.display", label: "perf.windowed", desc: "perf.windowedDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.display", label: "perf.mpo", desc: "perf.mpoDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.display", label: "perf.hags", desc: "perf.hagsDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.display", label: "perf.clearShader", desc: "perf.clearShaderDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.display", label: "perf.disableMouseAccel", desc: "perf.disableMouseAccelDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.display", label: "perf.disableStickyKeys", desc: "perf.disableStickyKeysDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.display", label: "perf.amdUlps", desc: "perf.amdUlpsDesc" },
  { path: "/performance", page: "nav.performance", group: "perf.xboxServices", label: "perf.gameBar", desc: "perf.gameBarDesc" },

  // 个性化
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.notification", desc: "pers.notificationDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.legacyBalloon", desc: "pers.legacyBalloonDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.edgeSwipe", desc: "pers.edgeSwipeDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.contextMenu", desc: "pers.contextMenuDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.win11TaskManager", desc: "pers.win11TaskManagerDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.widgets", desc: "pers.widgetsDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.bingSearch", desc: "pers.bingSearchDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.showFileExt", desc: "pers.showFileExtDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.showHiddenFiles", desc: "pers.showHiddenFilesDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.taskbarAlignLeft", desc: "pers.taskbarAlignLeftDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.taskbarClean", desc: "pers.taskbarCleanDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.openThisPc", desc: "pers.openThisPcDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.disableLockScreen", desc: "pers.disableLockScreenDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.desktopThisPc", desc: "pers.desktopThisPcDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.hideOneDriveNav", desc: "pers.hideOneDriveNavDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.disableSilentApps", desc: "pers.disableSilentAppsDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.taskbarEndTask", desc: "pers.taskbarEndTaskDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.disableExplorerAds", desc: "pers.disableExplorerAdsDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.taskbarSeconds", desc: "pers.taskbarSecondsDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.explorerHome", desc: "pers.explorerHomeDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.desktop", label: "pers.explorerGallery", desc: "pers.explorerGalleryDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.appearance", label: "pers.removeArrow", desc: "pers.removeArrowDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.appearance", label: "pers.removeText", desc: "pers.removeTextDesc" },
  { path: "/personalization", page: "nav.personalization", group: "pers.appearance", label: "pers.removeShield", desc: "pers.removeShieldDesc" },

  // 安全与隐私
  { path: "/security", page: "nav.security", group: "sec.defenderModule", label: "sec.defenderTitle" },
  { path: "/security", page: "nav.security", group: "sec.defenderModule", label: "sec.defenderTpTitle" },
  { path: "/security", page: "nav.security", group: "sec.systemProtection", label: "sec.uac", desc: "sec.uacDesc" },
  { path: "/security", page: "nav.security", group: "sec.systemProtection", label: "sec.uacNoDim", desc: "sec.uacNoDimDesc" },
  { path: "/security", page: "nav.security", group: "sec.systemProtection", label: "sec.vbs", desc: "sec.vbsDesc" },
  { path: "/security", page: "nav.security", group: "sec.systemProtection", label: "sec.memIntegrity", desc: "sec.memIntegrityDesc" },
  { path: "/security", page: "nav.security", group: "sec.systemProtection", label: "sec.ucpd", desc: "sec.ucpdDesc" },
  { path: "/security", page: "nav.security", group: "sec.systemProtection", label: "sec.bitlockerPrevent", desc: "sec.bitlockerPreventDesc" },
  { path: "/security", page: "nav.security", group: "sec.systemProtection", label: "sec.bitlockerTitle" },
  { path: "/security", page: "nav.security", group: "sec.privacy", label: "sec.telemetryTitle", desc: "sec.telemetryDesc" },
  { path: "/security", page: "nav.security", group: "sec.privacy", label: "sec.copilotTitle", desc: "sec.copilotDesc" },
  { path: "/security", page: "nav.security", group: "sec.privacy", label: "sec.adsTitle", desc: "sec.adsDesc" },
  { path: "/security", page: "nav.security", group: "sec.ifeoTitle", label: "sec.ifeoDesc" },

  // Windows 更新
  { path: "/updates", page: "nav.updates", group: "upd.components", label: "upd.certs", desc: "upd.certsDesc" },
  { path: "/updates", page: "nav.updates", group: "upd.components", label: "upd.kgl", desc: "upd.kglDesc" },
  { path: "/updates", page: "nav.updates", group: "upd.windowsUpdate", label: "upd.pause", desc: "upd.pauseDesc" },
  { path: "/updates", page: "nav.updates", group: "upd.windowsUpdate", label: "upd.hidePage", desc: "upd.hidePageDesc" },
  { path: "/updates", page: "nav.updates", group: "upd.windowsUpdate", label: "upd.drivers", desc: "upd.driversDesc" },
  { path: "/updates", page: "nav.updates", group: "upd.windowsUpdate", label: "upd.deliveryOpt", desc: "upd.deliveryOptDesc" },
  { path: "/updates", page: "nav.updates", group: "upd.windowsUpdate", label: "upd.noAutoReboot", desc: "upd.noAutoRebootDesc" },
  { path: "/updates", page: "nav.updates", group: "upd.windowsUpdate", label: "upd.lockFeatureUpdate", desc: "upd.lockFeatureUpdateDesc" },
  { path: "/updates", page: "nav.updates", group: "upd.windowsUpdate", label: "upd.channel", desc: "upd.channelDesc" },

  // 实用工具
  { path: "/utilities", page: "nav.utilities", group: "util.powerManagement", label: "util.hibernate", desc: "util.hibernateDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.powerManagement", label: "util.fastStartup", desc: "util.fastStartupDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.powerManagement", label: "util.utcTime", desc: "util.utcTimeDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.apps", label: "util.photoViewer", desc: "util.photoViewerDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.apps", label: "util.edgeLabel" },
  { path: "/utilities", page: "nav.utilities", group: "util.apps", label: "util.currentVersion" },
  { path: "/utilities", page: "nav.utilities", group: "util.apps", label: "util.flushDns", desc: "util.flushDnsDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.apps", label: "util.resetWinsock", desc: "util.resetWinsockDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.apps", label: "util.rebuildIconCache", desc: "util.rebuildIconCacheDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.networkTools", label: "util.resetWuCache", desc: "util.resetWuCacheDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.networkTools", label: "util.resetStoreCache", desc: "util.resetStoreCacheDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.networkTools", label: "util.bsodTitle", desc: "util.bsodDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.networkTools", label: "util.hostsTitle", desc: "util.hostsDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.deepCleanup", label: "util.winsxsTitle", desc: "util.winsxsDesc" },
  { path: "/utilities", page: "nav.utilities", group: "util.restorePointSection", label: "util.restorePointTitle", desc: "util.restorePointDesc" },

  // 启动项与右键菜单
  { path: "/startup", page: "nav.startup", group: "startup.title", label: "startup.subtitle", desc: "startup.desc" },
  { path: "/context-menu", page: "nav.contextMenu", group: "contextMenu.title", label: "contextMenu.subtitle", desc: "contextMenu.desc" },
]
