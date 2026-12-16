import { ref, computed } from 'vue'
import zhCN from './zh-CN'
import enUS from './en-US'

export type LocaleKey = 'zh-CN' | 'en-US'

const messages: Record<LocaleKey, any> = {
  'zh-CN': zhCN,
  'en-US': enUS
}

const STORAGE_LANG_KEY = 'zlib_gui_language'

// 读取本地持久化语言，默认中文
const savedLocale = (localStorage.getItem(STORAGE_LANG_KEY) as LocaleKey) || 'zh-CN'
export const currentLocale = ref<LocaleKey>(savedLocale in messages ? savedLocale : 'zh-CN')

export const setLocale = (lang: LocaleKey) => {
  if (messages[lang]) {
    currentLocale.value = lang
    localStorage.setItem(STORAGE_LANG_KEY, lang)
  }
}

/**
 * 极简 i18n 辅助函数 t('header.currentServer', { total: 10 })
 */
export const t = (path: string, params?: Record<string, any>): string => {
  const keys = path.split('.')
  let res = messages[currentLocale.value]
  for (const k of keys) {
    if (res && res[k] !== undefined) {
      res = res[k]
    } else {
      // 找不到时 fallback 到 zh-CN
      let fallback = messages['zh-CN']
      for (const fk of keys) {
        if (fallback && fallback[fk] !== undefined) {
          fallback = fallback[fk]
        } else {
          return path
        }
      }
      res = fallback
      break
    }
  }

  if (typeof res === 'string') {
    if (params) {
      let formatted = res
      for (const pKey in params) {
        formatted = formatted.replace(new RegExp(`\\{${pKey}\\}`, 'g'), String(params[pKey]))
      }
      return formatted
    }
    return res
  }

  return path
}
