import { ref } from 'vue'
import { GetSystemAccentColor } from '../../wailsjs/go/main/App'

export type ThemePresetId = 'system' | 'blue' | 'green' | 'purple' | 'amber'

export interface ThemePreset {
  id: ThemePresetId
  hex: string
  labelKey: string
}

export const THEME_PRESETS: ThemePreset[] = [
  { id: 'system', hex: '#1A73E8', labelKey: 'theme.system' },
  { id: 'blue', hex: '#1A73E8', labelKey: 'theme.blue' },
  { id: 'green', hex: '#188038', labelKey: 'theme.green' },
  { id: 'purple', hex: '#7E57C2', labelKey: 'theme.purple' },
  { id: 'amber', hex: '#D97706', labelKey: 'theme.amber' },
]

const STORAGE_KEY = 'winkit_theme_color'
export const currentThemeColor = ref<ThemePresetId>(
  (localStorage.getItem(STORAGE_KEY) as ThemePresetId) || 'blue',
)

let cachedSystemHex = '#1A73E8'

function hexToHsl(hex: string): [number, number, number] {
  const clean = hex.replace('#', '').trim()
  const full = clean.length === 3
    ? clean.split('').map(c => c + c).join('')
    : clean
  const n = parseInt(full, 16)
  if (Number.isNaN(n)) return [217, 89, 51]
  const r = ((n >> 16) & 255) / 255
  const g = ((n >> 8) & 255) / 255
  const b = (n & 255) / 255
  const max = Math.max(r, g, b)
  const min = Math.min(r, g, b)
  let h = 0
  let s = 0
  const l = (max + min) / 2
  if (max !== min) {
    const d = max - min
    s = l > 0.5 ? d / (2 - max - min) : d / (max + min)
    switch (max) {
      case r: h = (g - b) / d + (g < b ? 6 : 0); break
      case g: h = (b - r) / d + 2; break
      case b: h = (r - g) / d + 4; break
    }
    h *= 60
  }
  return [Math.round(h), Math.round(s * 100), Math.round(l * 100)]
}

function hsl(h: number, s: number, l: number): string {
  return `hsl(${h}, ${Math.min(100, Math.max(0, s))}%, ${Math.min(100, Math.max(0, l))}%)`
}

function applySeedToDom(seedHex: string, dark: boolean) {
  const [h, s] = hexToHsl(seedHex)
  const sat = Math.max(38, Math.min(88, s))
  const root = document.documentElement.style

  if (dark) {
    root.setProperty('--md-sys-color-primary', hsl(h, sat, 78))
    root.setProperty('--md-sys-color-on-primary', hsl(h, sat, 18))
    root.setProperty('--md-sys-color-primary-container', hsl(h, Math.max(30, sat - 12), 28))
    root.setProperty('--md-sys-color-on-primary-container', hsl(h, sat, 92))
    root.setProperty('--md-sys-color-secondary-container', hsl(h, Math.max(22, sat - 28), 24))
    root.setProperty('--md-sys-color-on-secondary-container', hsl(h, sat, 90))
    root.setProperty('--md-sys-color-inverse-primary', hsl(h, sat, 45))
    root.setProperty('--accent', hsl(h, sat, 78))
  } else {
    root.setProperty('--md-sys-color-primary', hsl(h, sat, 45))
    root.setProperty('--md-sys-color-on-primary', '#FFFFFF')
    root.setProperty('--md-sys-color-primary-container', hsl(h, Math.min(92, sat + 5), 90))
    root.setProperty('--md-sys-color-on-primary-container', hsl(h, sat, 16))
    root.setProperty('--md-sys-color-secondary-container', hsl(h, Math.max(25, sat - 20), 91))
    root.setProperty('--md-sys-color-on-secondary-container', hsl(h, sat, 18))
    root.setProperty('--md-sys-color-inverse-primary', hsl(h, sat, 78))
    root.setProperty('--accent', hsl(h, sat, 45))
  }
}

export async function refreshSystemAccent(): Promise<string> {
  try {
    const raw = (await GetSystemAccentColor())?.trim()
    if (raw && /^#[0-9a-fA-F]{6}$/.test(raw)) {
      cachedSystemHex = raw
    }
  } catch {
    // Fallback to Google Blue in pure browser preview
  }
  return cachedSystemHex
}

export function getActiveSeedHex(id: ThemePresetId = currentThemeColor.value): string {
  if (id === 'system') return cachedSystemHex
  return THEME_PRESETS.find(p => p.id === id)?.hex || '#1A73E8'
}

export function applyThemeColor(dark?: boolean) {
  const isDark = dark ?? (document.documentElement.getAttribute('data-theme') !== 'light')
  applySeedToDom(getActiveSeedHex(currentThemeColor.value), isDark)
}

export async function setThemeColor(id: ThemePresetId) {
  currentThemeColor.value = id
  localStorage.setItem(STORAGE_KEY, id)
  if (id === 'system') {
    await refreshSystemAccent()
  }
  applyThemeColor()
}

export async function initThemeColor(isDark: boolean) {
  if (currentThemeColor.value === 'system') {
    await refreshSystemAccent()
  }
  applyThemeColor(isDark)
}
