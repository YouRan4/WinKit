import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import App from './App.vue'
import router from './router'
import zh from './locales/zh.json'
import en from './locales/en.json'

// Google Material Design 3 Web Components (@material/web)
import '@material/web/switch/switch.js'
import '@material/web/button/filled-button.js'
import '@material/web/button/filled-tonal-button.js'
import '@material/web/button/outlined-button.js'
import '@material/web/button/text-button.js'
import '@material/web/textfield/outlined-text-field.js'
import '@material/web/select/outlined-select.js'
import '@material/web/select/select-option.js'
import '@material/web/progress/circular-progress.js'
import '@material/web/ripple/ripple.js'
import '@material/web/chips/chip-set.js'
import '@material/web/chips/filter-chip.js'
import '@material/web/iconbutton/icon-button.js'

import './styles/md3.css'

const saved = localStorage.getItem('winkit_lang')
const systemLang = (navigator.language || '').startsWith('zh') ? 'zh' : 'en'

const i18n = createI18n({
  locale: saved || systemLang,
  messages: { zh, en },
})

createApp(App).use(router).use(i18n).mount('#app')
