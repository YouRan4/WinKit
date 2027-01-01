<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import MdIcon from '../components/MdIcon.vue'
import MdModal from '../components/MdModal.vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { GetCurrentVersion, CheckUpdate, GetSystemInfo, GetProxyInfo, OpenLogDir, LogDir } from '../../wailsjs/go/main/App'
import { marked } from 'marked'
import { useNotify } from '../composables/useNotify'
import { THEME_PRESETS, currentThemeColor, setThemeColor } from '../composables/useThemeColor'

const { t: i18n, locale } = useI18n()
const notify = useNotify()
const showUpdateModal = ref(false)
const updateInfo = ref<{ version: string; htmlBody: string; url: string } | null>(null)
const version = ref('')
const checking = ref(false)
const info = ref({
  os: '',
  build: '',
  cpu: '',
  gpu: '',
  ram: '',
  uptimeSeconds: 0,
  secureBoot: 'unsupported',
  tpmVersion: '',
  ipv4: '',
  ipv6: '',
})

const formattedUptime = computed(() => {
  const sec = info.value.uptimeSeconds || 0
  if (sec <= 0) return '—'
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  if (locale.value === 'zh') {
    const parts: string[] = []
    if (d > 0) parts.push(`${d} 天`)
    if (h > 0 || d > 0) parts.push(`${h} 小时`)
    parts.push(`${m} 分钟`)
    return parts.join(' ')
  }
  const parts: string[] = []
  if (d > 0) parts.push(`${d}d`)
  if (h > 0 || d > 0) parts.push(`${h}h`)
  parts.push(`${m}m`)
  return parts.join(' ')
})
const proxyInfo = ref('')
const currentLang = ref(locale.value)
const langOptions = computed(() => [
  { label: i18n('lang.zh'), value: 'zh' },
  { label: i18n('lang.en'), value: 'en' },
])

function switchLang(lang: string) {
  if (!lang || lang === currentLang.value) return
  currentLang.value = lang
  locale.value = lang
  localStorage.setItem('winkit_lang', lang)
}

onMounted(async () => {
  const [v, proxy, raw] = await Promise.all([GetCurrentVersion(), GetProxyInfo(), GetSystemInfo()])
  version.value = v
  proxyInfo.value = proxy
  try { info.value = JSON.parse(raw) } catch {}

  if (sessionStorage.getItem('winkit_checked_update')) return
  sessionStorage.setItem('winkit_checked_update', '1')
  const skipped = localStorage.getItem('winkit_skip_version')
  const result = await CheckUpdate()
  if (!result || result.startsWith('err:')) {
    notifyCheckFailed(result)
    return
  }
  if (result === 'same') return
  const r = JSON.parse(result)
  if (r.version === skipped) return
  showUpdateDialog(r)
})

function notifyCheckFailed(result: string) {
  const msg = result && result.startsWith('err:') ? result.slice(4) : i18n('home.cannotConnect')
  notify.create({ title: i18n('home.checkUpdate'), description: msg, duration: 5000, type: 'warning' })
}

function showUpdateDialog(r: { version: string; body: string; url: string }) {
  updateInfo.value = {
    version: r.version,
    htmlBody: String(marked.parse(r.body || i18n('home.noUpdateNotes'))),
    url: r.url,
  }
  showUpdateModal.value = true
}

function onDownloadUpdate() {
  if (updateInfo.value) BrowserOpenURL(updateInfo.value.url)
  showUpdateModal.value = false
}

function onSkipUpdate() {
  if (updateInfo.value) localStorage.setItem('winkit_skip_version', updateInfo.value.version)
  showUpdateModal.value = false
}

function copyText(text: string, label: string) {
  if (!text) return
  navigator.clipboard.writeText(text).then(() => {
    notify.create({ title: i18n('home.copied'), description: label, duration: 2000 })
  })
}

async function onOpenLogDir() {
  const ok = await OpenLogDir()
  if (ok) return
  const dir = await LogDir()
  notify.create({
    title: i18n('info.openLogDir'),
    description: `${i18n('info.logOpenFailed')} ${dir}`,
    type: 'error',
    duration: 8000,
  })
}

async function onCheckUpdate() {
  checking.value = true
  const result = await CheckUpdate()
  checking.value = false
  if (!result || result.startsWith('err:')) {
    notifyCheckFailed(result)
    return
  }
  if (result === 'same') {
    notify.create({ title: i18n('home.updateCheck'), description: i18n('home.alreadyLatest'), duration: 4000 })
    return
  }
  const r = JSON.parse(result)
  const skipped = localStorage.getItem('winkit_skip_version')
  if (r.version === skipped) return
  showUpdateDialog(r)
}
</script>

<template>
  <div class="page">
    <!-- Material 3 Hero Banner -->
    <section class="hero-card">
      <div class="hero-left">
        <div class="hero-logo-wrap">
          <img src="../assets/logo.png" alt="WinKit" />
        </div>
        <div class="hero-meta">
          <div class="hero-title-row">
            <h2 class="hero-title">WinKit</h2>
            <span v-if="version" class="version-chip">{{ version }}</span>
          </div>
          <button class="repo-link" @click="BrowserOpenURL('https://github.com/YouRan4/WinKit')">
            <span>YouRan4/WinKit</span>
            <MdIcon name="open_in_new" :size="14" />
          </button>
        </div>
      </div>

      <div class="hero-actions">
        <md-filled-button :disabled="checking" @click="onCheckUpdate">
          <MdIcon slot="icon" name="refresh" :size="18" :class="{ spinning: checking }" />
          {{ checking ? i18n('home.checking') : i18n('home.checkUpdate') }}
        </md-filled-button>
      </div>
    </section>

    <!-- Bento Two-Column Layout -->
    <div class="home-grid">
      <!-- Left Column: System Info Card -->
      <section class="md-card">
        <div class="card-section-title">System</div>
        <div class="kv-list">
          <div class="kv-row">
            <span class="kv-label">{{ i18n('info.os') }}</span>
            <span class="kv-value">{{ info.os || '—' }}</span>
          </div>
          <div class="kv-row">
            <span class="kv-label">{{ i18n('info.build') }}</span>
            <span class="kv-value">Build {{ info.build || '—' }}</span>
          </div>
          <div class="kv-row">
            <span class="kv-label">{{ i18n('info.cpu') }}</span>
            <span class="kv-value">{{ info.cpu || '—' }}</span>
          </div>
          <div class="kv-row">
            <span class="kv-label">{{ i18n('info.gpu') }}</span>
            <span class="kv-value">{{ info.gpu || '—' }}</span>
          </div>
          <div class="kv-row">
            <span class="kv-label">{{ i18n('info.memory') }}</span>
            <span class="kv-value">{{ info.ram || '—' }}</span>
          </div>
          <div class="kv-row">
            <span class="kv-label">{{ i18n('info.uptime') }}</span>
            <span class="kv-value">{{ formattedUptime }}</span>
          </div>
          <div class="kv-row">
            <span class="kv-label">{{ i18n('info.securityStatus') }}</span>
            <div class="status-pills">
              <span class="status-pill" :class="info.tpmVersion ? 'status-pill--ok' : 'status-pill--muted'">
                {{ info.tpmVersion ? `TPM ${info.tpmVersion}` : i18n('info.tpmOff') }}
              </span>
              <span
                class="status-pill"
                :class="info.secureBoot === 'on' ? 'status-pill--ok' : 'status-pill--muted'"
              >
                {{
                  info.secureBoot === 'on'
                    ? i18n('info.secureBootOn')
                    : info.secureBoot === 'off'
                      ? i18n('info.secureBootOff')
                      : i18n('info.secureBootUnsupported')
                }}
              </span>
            </div>
          </div>
          <div class="kv-row">
            <span class="kv-label">IPv4</span>
            <button class="kv-copy" @click="copyText(info.ipv4, 'IPv4')">
              <span>{{ info.ipv4 || '—' }}</span>
              <MdIcon v-if="info.ipv4" name="content_copy" :size="14" class="copy-icon" />
            </button>
          </div>
          <div class="kv-row">
            <span class="kv-label">IPv6</span>
            <button class="kv-copy" @click="copyText(info.ipv6, 'IPv6')">
              <span>{{ info.ipv6 || '—' }}</span>
              <MdIcon v-if="info.ipv6" name="content_copy" :size="14" class="copy-icon" />
            </button>
          </div>
          <div class="kv-row">
            <span class="kv-label">{{ i18n('info.proxy') }}</span>
            <span class="kv-value">{{ proxyInfo || '—' }}</span>
          </div>
        </div>
      </section>

      <!-- Right Column: Preferences & About -->
      <div class="home-right-col">
        <section class="md-card">
          <div class="pref-row">
            <div class="pref-info">
              <MdIcon name="language" :size="20" class="pref-icon" />
              <span class="pref-title">{{ i18n('info.language') }}</span>
            </div>
            <md-outlined-select
              class="lang-select"
              :value="currentLang"
              @change="switchLang(($event.target as any).value)"
            >
              <md-select-option v-for="opt in langOptions" :key="opt.value" :value="opt.value">
                <div slot="headline">{{ opt.label }}</div>
              </md-select-option>
            </md-outlined-select>
          </div>

          <div class="pref-row">
            <div class="pref-info">
              <MdIcon name="palette" :size="20" class="pref-icon" />
              <span class="pref-title">{{ i18n('info.themeColor') }}</span>
            </div>
            <div class="theme-swatches">
              <button
                class="theme-swatch theme-swatch--system"
                :class="{ active: currentThemeColor === 'system' }"
                :title="i18n('theme.system')"
                @click="setThemeColor('system')"
              >
                <MdIcon name="desktop_windows" :size="15" />
              </button>
              <button
                v-for="preset in THEME_PRESETS.filter(p => p.id !== 'system')"
                :key="preset.id"
                class="theme-swatch"
                :class="{ active: currentThemeColor === preset.id }"
                :title="i18n(preset.labelKey)"
                :style="{ background: preset.hex }"
                @click="setThemeColor(preset.id)"
              >
                <MdIcon v-if="currentThemeColor === preset.id" name="check_circle" :size="14" class="swatch-check" />
              </button>
            </div>
          </div>

          <div class="pref-row">
            <div class="pref-info">
              <MdIcon name="folder_open" :size="20" class="pref-icon" />
              <span class="pref-title">{{ i18n('info.logs') }}</span>
            </div>
            <md-filled-tonal-button @click="onOpenLogDir">
              {{ i18n('info.openLogDir') }}
            </md-filled-tonal-button>
          </div>
        </section>

        <section class="md-card about-card">
          <div class="about-block">
            <div class="about-head">
              <MdIcon name="verified_user" :size="18" class="about-icon" />
              <span>{{ i18n('info.license') }}</span>
            </div>
            <p class="about-desc">
              {{ i18n('info.licenseDesc') }}
              <a href="javascript:void(0)" @click="BrowserOpenURL('https://github.com/the-shop/mitnc')">MITNC-1.0 License</a>
            </p>
          </div>
        </section>
      </div>
    </div>

    <MdModal
      v-model:show="showUpdateModal"
      :title="updateInfo ? `${i18n('home.newVersion')} ${updateInfo.version}` : ''"
      width="680px"
    >
      <div v-if="updateInfo" class="md-content" v-html="updateInfo.htmlBody" />
      <template #footer>
        <div style="display:flex;gap:8px;justify-content:flex-end">
          <md-text-button @click="showUpdateModal = false">{{ i18n('home.cancel') }}</md-text-button>
          <md-outlined-button @click="onSkipUpdate">{{ i18n('home.dontShowAgain') }}</md-outlined-button>
          <md-filled-button @click="onDownloadUpdate">{{ i18n('home.goToDownload') }}</md-filled-button>
        </div>
      </template>
    </MdModal>
  </div>
</template>

<style scoped>
/* Hero Banner */
.hero-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 24px 28px;
  border-radius: 28px;
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
  margin-bottom: 24px;
}

.hero-left {
  display: flex;
  align-items: center;
  gap: 20px;
}

.hero-logo-wrap {
  width: 68px;
  height: 68px;
  border-radius: 16px;
  background: transparent;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.hero-logo-wrap img {
  width: 68px;
  height: 68px;
  object-fit: contain;
}

.hero-title-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 4px;
}

.hero-title {
  font-family: var(--md-ref-typeface-brand);
  font-size: 26px;
  font-weight: 600;
  margin: 0;
  color: var(--md-sys-color-on-primary-container);
}

.version-chip {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 10px;
  border-radius: 9999px;
  background: var(--md-sys-color-surface-container-lowest);
  color: var(--md-sys-color-primary);
}

.repo-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: none;
  background: transparent;
  padding: 0;
  font-family: inherit;
  font-size: 13px;
  font-weight: 500;
  color: var(--md-sys-color-on-primary-container);
  opacity: 0.85;
  cursor: pointer;
}

.repo-link:hover {
  opacity: 1;
  text-decoration: underline;
}

.spinning {
  animation: spin 0.9s linear infinite;
}
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* Grid */
.home-grid {
  display: grid;
  grid-template-columns: 1.15fr 0.85fr;
  gap: 20px;
  align-items: start;
}

.home-right-col {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* M3 Card */
.md-card {
  background: var(--md-sys-color-surface-container);
  border: 1px solid var(--md-sys-color-outline-variant);
  border-radius: 24px;
  overflow: hidden;
}

.card-section-title {
  font-family: var(--md-ref-typeface-brand);
  font-size: 13px;
  font-weight: 600;
  color: var(--md-sys-color-primary);
  padding: 16px 20px 8px;
}

.kv-list {
  display: flex;
  flex-direction: column;
}

.kv-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 20px;
  border-top: 1px solid var(--md-sys-color-outline-variant);
}

.kv-row:first-child {
  border-top: none;
}

.kv-label {
  font-family: var(--md-ref-typeface-plain);
  font-size: 13px;
  color: var(--md-sys-color-on-surface-variant);
  white-space: nowrap;
}

.kv-value {
  font-family: var(--md-ref-typeface-plain);
  font-variant-numeric: tabular-nums;
  font-size: 13.5px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
  text-align: right;
  word-break: break-word;
}

.kv-copy {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: none;
  background: transparent;
  padding: 4px 8px;
  margin: -4px -8px;
  border-radius: 8px;
  font-family: var(--md-ref-typeface-plain);
  font-variant-numeric: tabular-nums;
  font-size: 13.5px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.kv-copy:hover {
  background: var(--md-state-hover);
  color: var(--md-sys-color-primary);
}

.copy-icon {
  opacity: 0.6;
}

.status-pills {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 6px;
}

.status-pill {
  font-family: var(--md-ref-typeface-plain);
  font-size: 12px;
  font-weight: 500;
  padding: 2px 10px;
  border-radius: 9999px;
  line-height: 1.5;
}

.status-pill--ok {
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
}

.status-pill--muted {
  background: var(--md-sys-color-surface-container-high);
  color: var(--md-sys-color-on-surface-variant);
}

/* Preferences */
.pref-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 20px;
  border-top: 1px solid var(--md-sys-color-outline-variant);
}

.pref-row:first-child {
  border-top: none;
}

.pref-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.pref-icon {
  color: var(--md-sys-color-primary);
}

.pref-title {
  font-size: 14px;
  font-weight: 500;
}

.lang-select {
  min-width: 130px;
}

.theme-swatches {
  display: flex;
  align-items: center;
  gap: 8px;
}

.theme-swatch--system {
  background: var(--md-sys-color-surface-container-highest);
  border: 1px solid var(--md-sys-color-outline-variant);
  color: var(--md-sys-color-on-surface-variant);
}

.theme-swatch--system.active {
  background: var(--md-sys-color-primary-container);
  border-color: var(--md-sys-color-primary);
  color: var(--md-sys-color-on-primary-container);
}

.theme-swatch {
  width: 26px;
  height: 26px;
  border-radius: 9999px;
  border: 2px solid transparent;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.15s ease, box-shadow 0.15s ease;
  padding: 0;
}

.theme-swatch:hover {
  transform: scale(1.12);
}

.theme-swatch.active {
  box-shadow: 0 0 0 2px var(--md-sys-color-surface-container), 0 0 0 4px var(--md-sys-color-primary);
  transform: scale(1.08);
}

.swatch-check {
  color: #ffffff;
  filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.45));
}

/* About Card */
.about-card {
  padding: 18px 20px;
}

.about-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.about-head {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--md-sys-color-on-surface);
}

.about-icon {
  color: var(--md-sys-color-primary);
}

.about-desc {
  font-size: 13px;
  color: var(--md-sys-color-on-surface-variant);
  line-height: 1.6;
}

/* Markdown Dialog Content */
.md-content {
  font-size: 13px;
  line-height: 1.7;
  color: var(--md-sys-color-on-surface);
  max-height: 60vh;
  overflow-y: auto;
}
.md-content h1, .md-content h2, .md-content h3 {
  font-size: 15px;
  font-weight: 600;
  margin: 8px 0 4px;
}
.md-content ul, .md-content ol {
  padding-left: 20px;
  margin: 4px 0;
}
.md-content li { margin: 2px 0; }
.md-content code {
  background: var(--md-sys-color-surface-container-highest);
  padding: 1px 5px;
  border-radius: 4px;
  font-size: 12px;
}
.md-content pre {
  background: var(--md-sys-color-surface-container-low);
  padding: 10px;
  border-radius: 12px;
  overflow-x: auto;
}
.md-content pre code { background: none; padding: 0; }
</style>
