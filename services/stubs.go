//go:build !windows

package services

func UpdateCertificates() string { return "仅支持 Windows" }

func GetUpdateChannel() string             { return "retail" }
func SetUpdateChannel(channel string) bool { return false }
func GetPauseUpdatesStatus() bool          { return false }
func EnablePauseUpdates() bool             { return false }
func DisablePauseUpdates() bool            { return false }
func GetVisibilityStatus() bool            { return false }
func EnableVisibility() bool               { return false }
func DisableVisibility() bool              { return false }
func GetDriverUpdatesStatus() bool         { return true }
func EnableDriverUpdates() bool            { return false }
func DisableDriverUpdates() bool           { return false }
func UpdateKGL() string                    { return "仅支持 Windows" }

// KGLData 与 Windows 实现同名同字段，FetchKGL 在非 Windows 下返回 nil + 错误
func FetchKGL() (*KGLData, string) { return nil, "仅支持 Windows" }

type KGLData struct {
	Version             string
	ActivateOnUpdate    bool
	Hash                string
	URI                 string
	VersionCheckTimeout int
}

func GetUltimatePerformanceStatus() bool    { return false }
func EnableUltimatePerformance() bool       { return false }
func DisableUltimatePerformance() bool      { return false }
func GetCStateStatus() bool                 { return true }
func EnableCState() bool                    { return false }
func DisableCState() bool                   { return false }
func GetSuperfetchStatus() bool             { return true }
func EnableSuperfetch() bool                { return false }
func DisableSuperfetch() bool               { return false }
func GetFullscreenOptimizationStatus() bool { return true }
func EnableFullscreenOptimization() bool    { return false }
func DisableFullscreenOptimization() bool   { return false }
func GetWindowedOptimizationStatus() bool   { return true }
func EnableWindowedOptimization() bool      { return false }
func DisableWindowedOptimization() bool     { return false }
func GetMpoStatus() bool                    { return true }
func EnableMpo() bool                       { return false }
func DisableMpo() bool                      { return false }
func GetMemoryCompressionStatus() bool      { return true }
func EnableMemoryCompression() bool         { return false }
func DisableMemoryCompression() bool        { return false }
func ClearShaderCache() string              { return "仅支持 Windows" }
func RemoveGameBar() bool                   { return false }
func RestoreGameBar() bool                  { return false }

func GetUacStatus() bool                 { return true }
func EnableUac() bool                    { return false }
func DisableUac() bool                   { return false }
func GetTamperProtectionStatus() bool    { return false }
func GetRealtimeProtectionEnabled() bool { return true }
func OpenWindowsSecurity() bool          { return false }
func GetCoreServicesDisabled() bool      { return false }
func DisableCoreServices() bool          { return false }
func EnableCoreServices() bool           { return false }
func GetVbsStatus() bool                 { return true }
func EnableVbs() bool                    { return false }
func DisableVbs() bool                   { return false }
func GetMemoryIntegrityStatus() bool     { return true }
func EnableMemoryIntegrity() bool        { return false }
func DisableMemoryIntegrity() bool       { return false }

func GetNotificationStatus() string        { return "0" }
func SetNotificationMode(mode string) bool { return false }
func GetLegacyBalloonStatus() bool         { return false }
func SetLegacyBalloon(on bool) bool        { return false }
func GetEdgeSwipeStatus() bool             { return true }
func SetEdgeSwipe(on bool) bool            { return false }
func GetNewContextMenuStatus() bool        { return true }
func SetNewContextMenu(on bool) bool       { return false }
func GetExplorerHomeStatus() bool          { return true }
func SetExplorerHome(on bool) bool         { return false }
func GetExplorerGalleryStatus() bool       { return true }
func SetExplorerGallery(on bool) bool      { return false }
func GetRemoveShortcutArrowStatus() bool   { return false }
func SetRemoveShortcutArrow(on bool) bool  { return false }
func GetRemoveShortcutTextStatus() bool    { return false }
func SetRemoveShortcutText(on bool) bool   { return false }
func GetRemoveShieldStatus() bool          { return false }
func SetRemoveShield(on bool) bool         { return false }
func GetOldTaskManagerStatus() bool        { return false }
func SetOldTaskManager(enable bool) bool   { return false }
func GetWidgetsStatus() bool               { return true }
func DisableWidgets() bool                 { return false }
func EnableWidgets() bool                  { return false }

func GetHibernateStatus() bool     { return false }
func EnableHibernate() bool        { return false }
func DisableHibernate() bool       { return false }
func GetFastStartupStatus() bool   { return true }
func EnableFastStartup() bool      { return false }
func DisableFastStartup() bool     { return false }
func GetPhotoViewerStatus() bool   { return false }
func EnablePhotoViewer() bool      { return false }
func DisablePhotoViewer() bool     { return false }
func UninstallEdge() string        { return "仅支持 Windows" }
func InstallEdge() string          { return "仅支持 Windows" }
func GetWebView2Version() string   { return "未知" }
func InstallWebView2() string      { return "仅支持 Windows" }
func GetSafeBootMode() string      { return "normal" }
func SetSafeBoot(mode string) bool { return false }
func RebootSystem() bool           { return false }
func RebootToBios() bool           { return false }
func GetSystemInfo() string {
	return `{"os":"","build":"","cpu":"","gpu":"","ram":"","uptimeSeconds":0,"secureBoot":"unsupported","tpmVersion":"","ipv4":"","ipv6":""}`
}

func ListAppxPackages() string           { return "[]" }
func UninstallAppx(fullName string) bool { return false }

func ListIfeoEntries() string                    { return "[]" }
func AddIfeoEntry(exeName, debugger string) bool { return false }
func RemoveIfeoEntry(exeName string) bool        { return false }
func GetRunningProcesses() string                { return "[]" }

func GetCopilotDisabledStatus() bool        { return false }
func SetCopilotDisabled(disable bool) bool  { return false }
func GetTelemetryPolicyDisabledStatus() bool { return false }
func SetTelemetryPolicyDisabled(d bool) bool { return false }
func GetDisableAdsStatus() bool             { return false }
func SetDisableAds(disable bool) bool       { return false }
func GetBackgroundAppsDisabledStatus() bool { return false }
func SetBackgroundAppsDisabled(d bool) bool { return false }
func GetHagsStatus() bool                   { return false }
func SetHags(enable bool) bool              { return false }
func ClearTempFiles() string                { return "仅支持 Windows" }
func GetBingSearchDisabledStatus() bool     { return false }
func SetBingSearchDisabled(d bool) bool     { return false }
func GetShowFileExtStatus() bool            { return false }
func SetShowFileExt(show bool) bool         { return false }
func GetShowHiddenFilesStatus() bool        { return false }
func SetShowHiddenFiles(show bool) bool     { return false }
func GetTaskbarAlignLeftStatus() bool       { return false }
func SetTaskbarAlignLeft(left bool) bool    { return false }
func GetTaskbarCleanStatus() bool           { return false }
func SetTaskbarClean(clean bool) bool       { return false }
func FlushDnsCache() bool                   { return false }
func ResetWinsock() bool                    { return false }
func OpenSystemTool(tool string) bool       { return false }
func GetOpenThisPcStatus() bool             { return false }
func SetOpenThisPc(enable bool) bool        { return false }
func GetDisableLockScreenStatus() bool      { return false }
func SetDisableLockScreen(disable bool) bool { return false }
func GetDisableMouseAccelStatus() bool      { return false }
func SetDisableMouseAccel(disable bool) bool { return false }
func GetPreventSleepStatus() bool            { return false }
func SetPreventSleep(prevent bool) bool      { return false }
func GetDisableStickyKeysStatus() bool       { return false }
func SetDisableStickyKeys(disable bool) bool { return false }
func GetLongPathsStatus() bool               { return false }
func SetLongPaths(enable bool) bool          { return false }
func RebuildIconCache() bool               { return false }
func GetDesktopThisPcStatus() bool         { return false }
func SetDesktopThisPc(show bool) bool      { return false }
func GetHideOneDriveNavStatus() bool       { return false }
func SetHideOneDriveNav(hide bool) bool    { return false }
func GetUtcTimeStatus() bool                   { return false }
func SetUtcTime(enable bool) bool              { return false }
func GetDisableSilentAppsStatus() bool         { return false }
func SetDisableSilentApps(disable bool) bool   { return false }
func GetDisableDeliveryOptStatus() bool        { return false }
func SetDisableDeliveryOpt(disable bool) bool  { return false }
func GetUacNoDimStatus() bool                  { return false }
func SetUacNoDim(noDim bool) bool              { return false }
func GetNoAutoRebootStatus() bool              { return false }
func SetNoAutoReboot(enable bool) bool         { return false }
func GetDisablePowerThrottlingStatus() bool    { return false }
func SetDisablePowerThrottling(d bool) bool    { return false }
func HasAmdGpu() bool                          { return false }
func GetDisableAmdUlpsStatus() bool            { return false }
func SetDisableAmdUlps(disable bool) bool      { return false }
func HasUcpdService() bool                     { return false }
func GetUcpdStatus() bool                      { return false }
func SetUcpdEnabled(enable bool) bool          { return false }

func ListContextMenuItems() string { return "[]" }
func SetContextMenuItemEnabled(kind, regPath, clsid string, enable bool) bool {
	return false
}
func ListAllStartupItems() string                        { return "[]" }
func ToggleStartupItem(itemJSON string, enable bool) bool { return false }
func DeleteStartupItem(itemJSON string) bool             { return false }
func AnalyzeWinSxS() string                              { return `{"error":"仅支持 Windows"}` }
func CleanWinSxS() string                                { return "err:仅支持 Windows" }

func EnsureInitialRestorePoint() string         { return `{"status":"skipped"}` }
func ListRestorePoints() string                 { return "[]" }
func CreateRestorePoint(description string) string {
	return `{"ok":false,"error":"仅支持 Windows"}`
}
func OpenSystemRestoreUI() bool { return false }

func ResetWindowsUpdateCache() string                { return `{"ok":false,"error":"仅支持 Windows"}` }
func ResetStoreCache() bool                          { return false }
func OpenTargetLocation(rawPath string) bool         { return false }
func GetHostsData() string                           { return `{"entries":[],"groups":[]}` }
func SaveHostsEntries(entriesJSON string) string     { return `{"ok":false,"error":"仅支持 Windows"}` }
func GetPreventDeviceEncryptionStatus() bool         { return false }
func SetPreventDeviceEncryption(prevent bool) bool   { return false }
func ListBitLockerVolumes() string                   { return "[]" }
func DisableBitLockerVolume(mountPoint string) string { return `{"ok":false,"error":"仅支持 Windows"}` }

func GetLockFeatureUpdateStatus() bool          { return false }
func SetLockFeatureUpdate(lock bool) bool       { return false }
func GetTaskbarEndTaskStatus() bool             { return false }
func SetTaskbarEndTask(enable bool) bool        { return false }
func GetDisableExplorerAdsStatus() bool         { return false }
func SetDisableExplorerAds(disable bool) bool   { return false }
func GetDisableStartupDelayStatus() bool        { return false }
func SetDisableStartupDelay(disable bool) bool  { return false }
func GetTaskbarSecondsStatus() bool             { return false }
func SetTaskbarSeconds(show bool) bool          { return false }
func AnalyzeBsodLogs() string                   { return "[]" }
