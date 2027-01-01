<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import MdIcon from '../components/MdIcon.vue'
import {
  GetNotificationStatus, SetNotificationMode,
  GetLegacyBalloonStatus, SetLegacyBalloon,
  GetEdgeSwipeStatus, SetEdgeSwipe,
  GetNewContextMenuStatus, SetNewContextMenu,
  GetExplorerHomeStatus, SetExplorerHome,
  GetExplorerGalleryStatus, SetExplorerGallery,
  GetRemoveShortcutArrowStatus, SetRemoveShortcutArrow,
  GetRemoveShortcutTextStatus, SetRemoveShortcutText,
  GetRemoveShieldStatus, SetRemoveShield,
  GetOldTaskManagerStatus, SetOldTaskManager,
  GetWidgetsStatus, DisableWidgets, EnableWidgets,
  GetBingSearchDisabledStatus, SetBingSearchDisabled,
  GetShowFileExtStatus, SetShowFileExt,
  GetShowHiddenFilesStatus, SetShowHiddenFiles,
  GetTaskbarAlignLeftStatus, SetTaskbarAlignLeft,
  GetTaskbarCleanStatus, SetTaskbarClean,
  GetOpenThisPcStatus, SetOpenThisPc,
  GetDisableLockScreenStatus, SetDisableLockScreen,
  GetDesktopThisPcStatus, SetDesktopThisPc,
  GetHideOneDriveNavStatus, SetHideOneDriveNav,
  GetDisableSilentAppsStatus, SetDisableSilentApps,
  GetTaskbarEndTaskStatus, SetTaskbarEndTask,
  GetDisableExplorerAdsStatus, SetDisableExplorerAds,
  GetTaskbarSecondsStatus, SetTaskbarSeconds,
} from '../../wailsjs/go/main/App'

import { useBackendToggle } from '../composables/useBackendToggle'
import { useNotify } from '../composables/useNotify'
import { explorerRestartPrompt } from '../composables/useExplorerRestartPrompt'

const { t: i18n } = useI18n()
const notify = useNotify()

const notif = ref('0')

const { value: legacyBalloons, refresh: refreshLegacyBalloons, onUpdate: onLegacyBalloon, busy: legacyBalloonsBusy } = useBackendToggle(
  GetLegacyBalloonStatus, SetLegacyBalloon, () => i18n('pers.legacyBalloon'), explorerRestartPrompt.show,
)
const { value: edgeSwipe, refresh: refreshEdgeSwipe, onUpdate: onEdgeSwipe, busy: edgeSwipeBusy } = useBackendToggle(
  GetEdgeSwipeStatus, SetEdgeSwipe, () => i18n('pers.edgeSwipe'), explorerRestartPrompt.show,
)
const { value: newMenu, refresh: refreshNewMenu, onUpdate: onNewMenu, busy: newMenuBusy } = useBackendToggle(
  GetNewContextMenuStatus, SetNewContextMenu, () => i18n('pers.contextMenu'), explorerRestartPrompt.show,
)
const { value: explorerHome, refresh: refreshExplorerHome, onUpdate: onExplorerHome, busy: explorerHomeBusy } = useBackendToggle(
  GetExplorerHomeStatus, SetExplorerHome, () => i18n('pers.explorerHome'), explorerRestartPrompt.show,
)
const { value: explorerGallery, refresh: refreshExplorerGallery, onUpdate: onExplorerGallery, busy: explorerGalleryBusy } = useBackendToggle(
  GetExplorerGalleryStatus, SetExplorerGallery, () => i18n('pers.explorerGallery'), explorerRestartPrompt.show,
)
const { value: removeArrow, refresh: refreshRemoveArrow, onUpdate: onRemoveArrow, busy: removeArrowBusy } = useBackendToggle(
  GetRemoveShortcutArrowStatus, SetRemoveShortcutArrow, () => i18n('pers.removeArrow'), explorerRestartPrompt.show,
)
const { value: removeText, refresh: refreshRemoveText, onUpdate: onRemoveText, busy: removeTextBusy } = useBackendToggle(
  GetRemoveShortcutTextStatus, SetRemoveShortcutText, () => i18n('pers.removeText'), explorerRestartPrompt.show,
)
const { value: removeShield, refresh: refreshRemoveShield, onUpdate: onRemoveShield, busy: removeShieldBusy } = useBackendToggle(
  GetRemoveShieldStatus, SetRemoveShield, () => i18n('pers.removeShield'), explorerRestartPrompt.show,
)
const { value: win11TaskManager, refresh: refreshWin11TaskManager, onUpdate: onWin11TaskManager, busy: win11TaskManagerBusy } = useBackendToggle(
  GetOldTaskManagerStatus, SetOldTaskManager, () => i18n('pers.win11TaskManager'), explorerRestartPrompt.show,
)
const { value: widgets, refresh: refreshWidgets, onUpdate: onWidgets, busy: widgetsBusy } = useBackendToggle(
  GetWidgetsStatus, v => (v ? EnableWidgets() : DisableWidgets()), () => i18n('pers.widgets'),
)
const { value: bingSearchDisabled, refresh: refreshBingSearch, onUpdate: onBingSearch, busy: bingSearchBusy } = useBackendToggle(
  GetBingSearchDisabledStatus, SetBingSearchDisabled, () => i18n('pers.bingSearch'), explorerRestartPrompt.show,
)
const { value: showFileExt, refresh: refreshShowFileExt, onUpdate: onShowFileExt, busy: showFileExtBusy } = useBackendToggle(
  GetShowFileExtStatus, SetShowFileExt, () => i18n('pers.showFileExt'), explorerRestartPrompt.show,
)
const { value: showHiddenFiles, refresh: refreshShowHiddenFiles, onUpdate: onShowHiddenFiles, busy: showHiddenFilesBusy } = useBackendToggle(
  GetShowHiddenFilesStatus, SetShowHiddenFiles, () => i18n('pers.showHiddenFiles'), explorerRestartPrompt.show,
)
const { value: taskbarAlignLeft, refresh: refreshTaskbarAlignLeft, onUpdate: onTaskbarAlignLeft, busy: taskbarAlignLeftBusy } = useBackendToggle(
  GetTaskbarAlignLeftStatus, SetTaskbarAlignLeft, () => i18n('pers.taskbarAlignLeft'),
)
const { value: taskbarClean, refresh: refreshTaskbarClean, onUpdate: onTaskbarClean, busy: taskbarCleanBusy } = useBackendToggle(
  GetTaskbarCleanStatus, SetTaskbarClean, () => i18n('pers.taskbarClean'),
)
const { value: openThisPc, refresh: refreshOpenThisPc, onUpdate: onOpenThisPc, busy: openThisPcBusy } = useBackendToggle(
  GetOpenThisPcStatus, SetOpenThisPc, () => i18n('pers.openThisPc'),
)
const { value: disableLockScreen, refresh: refreshDisableLockScreen, onUpdate: onDisableLockScreen, busy: disableLockScreenBusy } = useBackendToggle(
  GetDisableLockScreenStatus, SetDisableLockScreen, () => i18n('pers.disableLockScreen'),
)
const { value: desktopThisPc, refresh: refreshDesktopThisPc, onUpdate: onDesktopThisPc, busy: desktopThisPcBusy } = useBackendToggle(
  GetDesktopThisPcStatus, SetDesktopThisPc, () => i18n('pers.desktopThisPc'), explorerRestartPrompt.show,
)
const { value: hideOneDriveNav, refresh: refreshHideOneDriveNav, onUpdate: onHideOneDriveNav, busy: hideOneDriveNavBusy } = useBackendToggle(
  GetHideOneDriveNavStatus, SetHideOneDriveNav, () => i18n('pers.hideOneDriveNav'), explorerRestartPrompt.show,
)
const { value: disableSilentApps, refresh: refreshSilentApps, onUpdate: onSilentApps, busy: silentAppsBusy } = useBackendToggle(
  GetDisableSilentAppsStatus, SetDisableSilentApps, () => i18n('pers.disableSilentApps'),
)
const { value: taskbarEndTask, refresh: refreshTaskbarEndTask, onUpdate: onTaskbarEndTask, busy: taskbarEndTaskBusy } = useBackendToggle(
  GetTaskbarEndTaskStatus, SetTaskbarEndTask, () => i18n('pers.taskbarEndTask'),
)
const { value: disableExplorerAds, refresh: refreshExplorerAds, onUpdate: onExplorerAds, busy: explorerAdsBusy } = useBackendToggle(
  GetDisableExplorerAdsStatus, SetDisableExplorerAds, () => i18n('pers.disableExplorerAds'), explorerRestartPrompt.show,
)
const { value: taskbarSeconds, refresh: refreshTaskbarSeconds, onUpdate: onTaskbarSeconds, busy: taskbarSecondsBusy } = useBackendToggle(
  GetTaskbarSecondsStatus, SetTaskbarSeconds, () => i18n('pers.taskbarSeconds'),
)

onMounted(async () => {
  notif.value = await GetNotificationStatus()
  await Promise.all([
    refreshLegacyBalloons(),
    refreshEdgeSwipe(),
    refreshNewMenu(),
    refreshExplorerHome(),
    refreshExplorerGallery(),
    refreshRemoveArrow(),
    refreshRemoveText(),
    refreshRemoveShield(),
    refreshWin11TaskManager(),
    refreshWidgets(),
    refreshBingSearch(),
    refreshShowFileExt(),
    refreshShowHiddenFiles(),
    refreshTaskbarAlignLeft(),
    refreshTaskbarClean(),
    refreshOpenThisPc(),
    refreshDisableLockScreen(),
    refreshDesktopThisPc(),
    refreshHideOneDriveNav(),
    refreshSilentApps(),
    refreshTaskbarEndTask(),
    refreshExplorerAds(),
    refreshTaskbarSeconds(),
  ])
})

const notifOptions = computed(() => [
  { label: i18n('pers.notifOn'), value: '0' },
  { label: i18n('pers.notifOff'), value: '1' },
  { label: i18n('pers.notifAllOff'), value: '2' },
])

async function onNotifChange(v: string) {
  const prev = notif.value
  const ok = await SetNotificationMode(v)
  notif.value = await GetNotificationStatus()
  if (!ok) {
    notify.create({
      title: i18n('common.updateFailed'),
      description: `${i18n('pers.notification')}：${i18n('common.updateFailedDesc')}`,
      type: 'error',
      duration: 6000,
    })
    return
  }
  if (notif.value !== prev) {
    explorerRestartPrompt.show()
  }
}
</script>

<template>
  <div class="page">
    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat"><span class="header-title">{{ i18n('pers.desktop') }}</span></div>
      <div class="setting-row">
        <MdIcon name="notifications" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.notification') }}</div><div class="row-desc">{{ i18n('pers.notificationDesc') }}</div></div>
        <md-outlined-select :value="notif" style="min-width:150px" @change="onNotifChange(($event.target as any).value)">
          <md-select-option v-for="opt in notifOptions" :key="opt.value" :value="opt.value">
            <div slot="headline">{{ opt.label }}</div>
          </md-select-option>
        </md-outlined-select>
      </div>
      <div class="setting-row">
        <MdIcon name="chat_bubble" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.legacyBalloon') }}</div><div class="row-desc">{{ i18n('pers.legacyBalloonDesc') }}</div></div>
        <md-switch :selected="legacyBalloons" :disabled="legacyBalloonsBusy" @change="onLegacyBalloon(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="swipe" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.edgeSwipe') }}</div><div class="row-desc">{{ i18n('pers.edgeSwipeDesc') }}</div></div>
        <md-switch :selected="edgeSwipe" :disabled="edgeSwipeBusy" @change="onEdgeSwipe(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="menu" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.contextMenu') }}</div><div class="row-desc">{{ i18n('pers.contextMenuDesc') }}</div></div>
        <md-switch :selected="newMenu" :disabled="newMenuBusy" @change="onNewMenu(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="monitoring" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.win11TaskManager') }}</div><div class="row-desc">{{ i18n('pers.win11TaskManagerDesc') }}</div></div>
        <md-switch :selected="win11TaskManager" :disabled="win11TaskManagerBusy" @change="onWin11TaskManager(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="widgets" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.widgets') }}</div><div class="row-desc">{{ i18n('pers.widgetsDesc') }}</div></div>
        <md-switch :selected="widgets" :disabled="widgetsBusy" @change="onWidgets(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="home" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.explorerHome') }}</div><div class="row-desc">{{ i18n('pers.explorerHomeDesc') }}</div></div>
        <md-switch :selected="explorerHome" :disabled="explorerHomeBusy" @change="onExplorerHome(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="photo_library" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.explorerGallery') }}</div><div class="row-desc">{{ i18n('pers.explorerGalleryDesc') }}</div></div>
        <md-switch :selected="explorerGallery" :disabled="explorerGalleryBusy" @change="onExplorerGallery(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="search" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.bingSearch') }}</div><div class="row-desc">{{ i18n('pers.bingSearchDesc') }}</div></div>
        <md-switch :selected="bingSearchDisabled" :disabled="bingSearchBusy" @change="onBingSearch(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="title" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.showFileExt') }}</div><div class="row-desc">{{ i18n('pers.showFileExtDesc') }}</div></div>
        <md-switch :selected="showFileExt" :disabled="showFileExtBusy" @change="onShowFileExt(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="visibility_off" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.showHiddenFiles') }}</div><div class="row-desc">{{ i18n('pers.showHiddenFilesDesc') }}</div></div>
        <md-switch :selected="showHiddenFiles" :disabled="showHiddenFilesBusy" @change="onShowHiddenFiles(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="web_asset" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.taskbarAlignLeft') }}</div><div class="row-desc">{{ i18n('pers.taskbarAlignLeftDesc') }}</div></div>
        <md-switch :selected="taskbarAlignLeft" :disabled="taskbarAlignLeftBusy" @change="onTaskbarAlignLeft(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="widgets" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.taskbarClean') }}</div><div class="row-desc">{{ i18n('pers.taskbarCleanDesc') }}</div></div>
        <md-switch :selected="taskbarClean" :disabled="taskbarCleanBusy" @change="onTaskbarClean(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="desktop_windows" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.openThisPc') }}</div><div class="row-desc">{{ i18n('pers.openThisPcDesc') }}</div></div>
        <md-switch :selected="openThisPc" :disabled="openThisPcBusy" @change="onOpenThisPc(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="lock" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.disableLockScreen') }}</div><div class="row-desc">{{ i18n('pers.disableLockScreenDesc') }}</div></div>
        <md-switch :selected="disableLockScreen" :disabled="disableLockScreenBusy" @change="onDisableLockScreen(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="desktop_windows" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.desktopThisPc') }}</div><div class="row-desc">{{ i18n('pers.desktopThisPcDesc') }}</div></div>
        <md-switch :selected="desktopThisPc" :disabled="desktopThisPcBusy" @change="onDesktopThisPc(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="visibility_off" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.hideOneDriveNav') }}</div><div class="row-desc">{{ i18n('pers.hideOneDriveNavDesc') }}</div></div>
        <md-switch :selected="hideOneDriveNav" :disabled="hideOneDriveNavBusy" @change="onHideOneDriveNav(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="remove_moderator" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.disableSilentApps') }}</div><div class="row-desc">{{ i18n('pers.disableSilentAppsDesc') }}</div></div>
        <md-switch :selected="disableSilentApps" :disabled="silentAppsBusy" @change="onSilentApps(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="close" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.taskbarEndTask') }}</div><div class="row-desc">{{ i18n('pers.taskbarEndTaskDesc') }}</div></div>
        <md-switch :selected="taskbarEndTask" :disabled="taskbarEndTaskBusy" @change="onTaskbarEndTask(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="visibility_off" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.disableExplorerAds') }}</div><div class="row-desc">{{ i18n('pers.disableExplorerAdsDesc') }}</div></div>
        <md-switch :selected="disableExplorerAds" :disabled="explorerAdsBusy" @change="onExplorerAds(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="monitoring" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.taskbarSeconds') }}</div><div class="row-desc">{{ i18n('pers.taskbarSecondsDesc') }}</div></div>
        <md-switch :selected="taskbarSeconds" :disabled="taskbarSecondsBusy" @change="onTaskbarSeconds(($event.target as any).selected)" />
      </div>
    </div>
    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat"><span class="header-title">{{ i18n('pers.appearance') }}</span></div>
      <div class="setting-row">
        <MdIcon name="north_east" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.removeArrow') }}</div><div class="row-desc">{{ i18n('pers.removeArrowDesc') }}</div></div>
        <md-switch :selected="removeArrow" :disabled="removeArrowBusy" @change="onRemoveArrow(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="title" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.removeText') }}</div><div class="row-desc">{{ i18n('pers.removeTextDesc') }}</div></div>
        <md-switch :selected="removeText" :disabled="removeTextBusy" @change="onRemoveText(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="remove_moderator" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('pers.removeShield') }}</div><div class="row-desc">{{ i18n('pers.removeShieldDesc') }}</div></div>
        <md-switch :selected="removeShield" :disabled="removeShieldBusy" @change="onRemoveShield(($event.target as any).selected)" />
      </div>
    </div>
  </div>
</template>
