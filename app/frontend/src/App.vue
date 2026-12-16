<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import {
  Search,
  Download,
  Settings,
  User,
  Moon,
  Sun,
  BookOpen,
  Activity,
  CheckCircle2,
  AlertCircle,
  Loader2,
  FileText,
  X,
  RefreshCw,
  LogOut,
  Folder,
  Globe2,
  Server,
  Sliders,
  ExternalLink,
  FolderOpen,
  Send,
  ChevronsLeft,
  ChevronsRight,
  ChevronLeft,
  ChevronRight,
  ArrowRight,
  Trash2,
  AlertTriangle,
  Info,
  Mail,
  Copy,
  Check
} from 'lucide-vue-next'
import logoImg from './assets/logo.png'
import subLogoImg from './assets/zlib-sublogo.png'
import { t, currentLocale, setLocale, LocaleKey } from './locales/i18n'
import {
  SearchBook,
  GetBookDetails,
  DownloadBook,
  CancelDownload,
  OpenFile,
  OpenFolder,
  Login,
  ImportCookies,
  Logout,
  GetProfile,
  GetConfig,
  SetProxy,
  SetDomain,
  SetDownloadPath,
  ChooseDirectory,
  ProbeDomains,
  CheckSessionStatus,
  TestProxy,
  SaveKindleConfig,
  SendBookToKindle
} from '../wailsjs/go/main/App'
import { EventsOn, BrowserOpenURL, WindowSetTitle } from '../wailsjs/runtime/runtime'

const APP_VERSION = 'v0.3.1'
const GITHUB_REPO_URL = 'https://github.com/siknet/zlib-GUI'

const openExternalURL = (url: string) => {
  if (url) {
    try {
      BrowserOpenURL(url)
    } catch (e) {
      window.open(url, '_blank')
    }
  }
}

// 关于弹窗状态
const showAboutModal = ref(false)

// 注册账号指引弹窗状态
const showRegistrationModal = ref(false)
const copiedEmail = ref('')
const copyEmailToClipboard = async (email: string) => {
  try {
    if (navigator.clipboard) {
      await navigator.clipboard.writeText(email)
    } else {
      const textarea = document.createElement('textarea')
      textarea.value = email
      document.body.appendChild(textarea)
      textarea.select()
      document.execCommand('copy')
      document.body.removeChild(textarea)
    }
    copiedEmail.value = email
    setTimeout(() => {
      if (copiedEmail.value === email) copiedEmail.value = ''
    }, 2000)
  } catch (e) {
    console.error('Copy failed:', e)
  }
}

// 基础状态
const isDark = ref(false)
const searchQuery = ref('')
const isSearching = ref(false)
const searchResults = ref<any[]>([])
const currentPage = ref(1)
const totalPages = ref(1)
const jumpPageInput = ref<number | string>('')

// 过滤选项
const selectedExtension = ref('ALL')
const extensions = ['ALL', 'EPUB', 'PDF', 'MOBI', 'AZW3', 'TXT']
const selectedLanguage = ref('ALL')
const languages = computed(() => [
  { label: t('search.allLanguages'), value: 'ALL' },
  { label: '中文', value: 'chinese' },
  { label: 'English', value: 'english' },
  { label: '日本語', value: 'japanese' },
  { label: 'Français', value: 'french' }
])

// 登录与用户信息
const userProfile = ref<any>(null)
const showLoginModal = ref(false)
const loginMode = ref<'account' | 'cookie'>('account')
const loginEmail = ref('')
const loginPassword = ref('')
const cookieRaw = ref('')
const isLoggingIn = ref(false)
const loginError = ref('')

// 节点与引导弹窗状态
const showProbeModal = ref(false)
const isFirstLaunch = ref(false)
const isDoctorProbing = ref(false)
const doctorResults = ref<any[]>([])

// 系统设置弹窗 (设置图标唤起)
const showSettingsModal = ref(false)
const settingsTab = ref<'general' | 'kindle'>('general')

// Kindle 配置状态
const kindleTo = ref('')
const kindleFrom = ref('')
const kindleSMTPHost = ref('smtp.qq.com')
const kindleSMTPPort = ref(465)
const kindleSMTPPassword = ref('')
const isSendingKindle = ref<Record<string, boolean>>({})

// 代理设置与连通性测试
const showProxyModal = ref(false)
const proxyProtocol = ref<'http' | 'https' | 'socks5'>('http')
const proxyHost = ref('127.0.0.1')
const proxyPort = ref('7890')
const proxyUser = ref('')
const proxyPass = ref('')
const isTestingProxy = ref(false)
const proxyTestMsg = ref('')
const proxyTestSuccess = ref<boolean | null>(null)
const currentProxy = ref('')

// 主域名与存储
const currentDomain = ref('')
const downloadDir = ref('')

// 下载抽屉
const showDownloadsDrawer = ref(false)
const downloadTasks = ref<Record<string, any>>({})
const activeDownloadsCount = computed(() => {
  return Object.values(downloadTasks.value).filter((t: any) => t.status === 'downloading').length
})

// 额度用尽拦截 Warning 弹窗状态与倒计时
const showQuotaWarning = ref(false)
let quotaTimer: any = null

const triggerQuotaWarning = () => {
  showQuotaWarning.value = true
  if (quotaTimer) clearTimeout(quotaTimer)
  quotaTimer = setTimeout(() => {
    showQuotaWarning.value = false
    quotaTimer = null
  }, 3000)
}

const closeQuotaWarning = () => {
  if (quotaTimer) clearTimeout(quotaTimer)
  quotaTimer = null
  showQuotaWarning.value = false
}

// 检查是否为配额拦截错误
const isQuotaExceededError = (errStr: string) => {
  if (!errStr) return false
  return (
    errStr.includes('额度已用尽') ||
    errStr.includes('下载被限制') ||
    errStr.includes('allowDownload') ||
    errStr.includes('limit reached') ||
    errStr.includes('DisallowDownload') ||
    errStr.includes('HEY, we app') ||
    errStr.includes('下载被拦截')
  )
}

// 下载记录持久化
const TASKS_STORAGE_KEY = 'zlib_gui_download_tasks'
const saveTasksToStorage = () => {
  try {
    localStorage.setItem(TASKS_STORAGE_KEY, JSON.stringify(downloadTasks.value))
  } catch (e) {
    console.error('Failed to save download tasks:', e)
  }
}

const loadTasksFromStorage = () => {
  try {
    const raw = localStorage.getItem(TASKS_STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw)
      // 若上次处于 downloading 状态且程序重启，将其标为已中断/已取消
      for (const k in parsed) {
        if (parsed[k]?.status === 'downloading') {
          parsed[k].status = 'cancelled'
          parsed[k].error = '已中断'
        }
      }
      downloadTasks.value = parsed
    }
  } catch (e) {
    console.error('Failed to load download tasks:', e)
  }
}

// 清除下载记录 (保留正在下载的任务)
const handleClearTasks = () => {
  const current = { ...downloadTasks.value }
  for (const k in current) {
    if (current[k]?.status !== 'downloading') {
      delete current[k]
    }
  }
  downloadTasks.value = current
  saveTasksToStorage()
}

// 当前服务器显示名
const displayDomain = computed(() => {
  if (!currentDomain.value) return '自动选优中'
  try {
    const u = new URL(currentDomain.value)
    return u.hostname || currentDomain.value
  } catch (e) {
    return currentDomain.value.replace(/^https?:\/\//, '')
  }
})

// 组合代理地址
const composedProxyURL = computed(() => {
  if (!proxyHost.value.trim() || !proxyPort.value.trim()) return ''
  let auth = ''
  if (proxyUser.value.trim() && proxyPass.value.trim()) {
    auth = `${encodeURIComponent(proxyUser.value.trim())}:${encodeURIComponent(proxyPass.value.trim())}@`
  }
  return `${proxyProtocol.value}://${auth}${proxyHost.value.trim()}:${proxyPort.value.trim()}`
})

const canTestProxy = computed(() => {
  return proxyHost.value.trim() !== '' && proxyPort.value.trim() !== ''
})

const parseProxyToForm = (proxyStr: string) => {
  if (!proxyStr) return
  try {
    const u = new URL(proxyStr)
    if (u.protocol.startsWith('socks5')) proxyProtocol.value = 'socks5'
    else if (u.protocol.startsWith('https')) proxyProtocol.value = 'https'
    else proxyProtocol.value = 'http'
    proxyHost.value = u.hostname || '127.0.0.1'
    proxyPort.value = u.port || ''
    proxyUser.value = u.username || ''
    proxyPass.value = u.password || ''
  } catch (e) {
    proxyHost.value = '127.0.0.1'
    proxyPort.value = '7890'
  }
}

// 切换暗黑模式
const toggleDark = () => {
  isDark.value = !isDark.value
  if (isDark.value) {
    document.documentElement.classList.add('dark')
  } else {
    document.documentElement.classList.remove('dark')
  }
}

// 快速格式筛选
const selectExt = (ext: string) => {
  selectedExtension.value = ext
  if (searchQuery.value) {
    handleSearch(1)
  }
}

// 执行搜索
const handleSearch = async (page = 1) => {
  if (!searchQuery.value.trim()) return
  isSearching.value = true
  currentPage.value = page
  jumpPageInput.value = page
  try {
    const res = await SearchBook(
      searchQuery.value.trim(),
      page,
      20,
      false,
      0,
      0,
      selectedExtension.value,
      selectedLanguage.value
    )
    searchResults.value = res.books || []
    totalPages.value = res.total_pages || 1
  } catch (err: any) {
    alert('搜索出错: ' + (err?.message || err))
  } finally {
    isSearching.value = false
  }
}

// 页码直接跳转
const handleJumpPage = () => {
  const p = Number(jumpPageInput.value)
  if (!p || isNaN(p) || p < 1 || p > totalPages.value) {
    alert(`请输入 1 到 ${totalPages.value} 之间的有效页码`)
    return
  }
  handleSearch(p)
}

// 开始下载书籍
const handleDownload = async (book: any) => {
  const taskId = book.id ? `${book.id}-${Date.now()}` : String(Date.now())
  downloadTasks.value[taskId] = {
    id: taskId,
    book_name: book.name,
    percentage: 0,
    speed_str: '准备中...',
    status: 'downloading',
    written: 0,
    total: 0
  }
  saveTasksToStorage()
  showDownloadsDrawer.value = true

  try {
    let dlUrl = book.download_url
    if (!dlUrl) {
      const details = await GetBookDetails(book)
      dlUrl = details.download_url
    }
    await DownloadBook(taskId, book.name, book.id || '', book.hash || '', dlUrl || '')
  } catch (err: any) {
    const errMsg = err?.message || String(err)
    downloadTasks.value[taskId].status = 'error'
    if (isQuotaExceededError(errMsg)) {
      downloadTasks.value[taskId].error = '下载错误，额度用尽'
      triggerQuotaWarning()
    } else {
      downloadTasks.value[taskId].error = errMsg
    }
    saveTasksToStorage()
  }
}

// 取消下载
const handleCancelDownload = async (taskId: string) => {
  await CancelDownload(taskId)
  if (downloadTasks.value[taskId]) {
    downloadTasks.value[taskId].status = 'cancelled'
    downloadTasks.value[taskId].error = '已取消下载'
    saveTasksToStorage()
  }
}

// 打开文件与文件夹
const handleOpenFile = async (filePath: string) => {
  if (!filePath) return
  await OpenFile(filePath)
}

const handleOpenFolder = async (filePath: string) => {
  await OpenFolder(filePath || downloadDir.value)
}

// 一键发送到 Kindle
const handleSendToKindle = async (filePath: string, taskKey?: string) => {
  if (!kindleTo.value.trim()) {
    alert('请先在偏好设置中配置 Kindle 接收邮箱与发件 SMTP 信息')
    showDownloadsDrawer.value = false
    settingsTab.value = 'kindle'
    showSettingsModal.value = true
    return
  }
  const key = taskKey || filePath
  isSendingKindle.value[key] = true
  try {
    await SendBookToKindle(filePath)
    alert('已成功投递到 Kindle！请稍候在设备上同步。')
  } catch (err: any) {
    alert('Kindle 投递失败: ' + (err?.message || err))
  } finally {
    isSendingKindle.value[key] = false
  }
}

// 保存 Kindle 配置
const handleSaveKindle = async () => {
  try {
    await SaveKindleConfig(
      {
        to: kindleTo.value.trim(),
        from: kindleFrom.value.trim(),
        smtp_host: kindleSMTPHost.value.trim(),
        smtp_port: Number(kindleSMTPPort.value)
      },
      kindleSMTPPassword.value.trim()
    )
    alert('Kindle 投递配置已保存！')
  } catch (e: any) {
    alert('保存失败: ' + e)
  }
}

// 用户登录
const handleLogin = async () => {
  isLoggingIn.value = true
  loginError.value = ''
  try {
    if (loginMode.value === 'account') {
      const profile = await Login(loginEmail.value, loginPassword.value)
      userProfile.value = profile
    } else {
      const cookiesMap: Record<string, string> = {}
      const pairs = cookieRaw.value.split(/;|\n/)
      for (const pair of pairs) {
        const [k, v] = pair.split('=')
        if (k && v) {
          cookiesMap[k.trim()] = v.trim()
        }
      }
      const profile = await ImportCookies(cookiesMap)
      userProfile.value = profile
    }
    showLoginModal.value = false
    showProbeModal.value = false
  } catch (err: any) {
    loginError.value = err?.message || String(err)
  } finally {
    isLoggingIn.value = false
  }
}

// 退出登录
const handleLogout = async () => {
  await Logout()
  userProfile.value = null
}

// 执行普通检测 (检查首页，默认排第一) 或 深度检测 (--eapi 检查 /eapi/info/domains)
const handleRunDoctor = async (deepEAPI = false) => {
  isDoctorProbing.value = true
  try {
    const list = await ProbeDomains(deepEAPI)
    doctorResults.value = list
    const selected = list.find((d: any) => d.is_selected)
    if (selected) {
      currentDomain.value = selected.domain
    }
  } catch (e: any) {
    console.error(e)
  } finally {
    isDoctorProbing.value = false
  }
}

// 选择特定服务器节点
const selectDomainNode = async (domain: string) => {
  currentDomain.value = domain
  await SetDomain(domain)
  for (const item of doctorResults.value) {
    item.is_selected = (item.domain === domain)
  }
}

// 打开服务器切换与连通性界面
const openServerModal = () => {
  isFirstLaunch.value = false
  showProbeModal.value = true
  if (!doctorResults.value.length) {
    handleRunDoctor(false)
  }
}

// 测试代理连通性
const handleTestProxy = async () => {
  if (!composedProxyURL.value) return
  isTestingProxy.value = true
  proxyTestMsg.value = '正在测试连通性...'
  proxyTestSuccess.value = null
  try {
    const res = await TestProxy(composedProxyURL.value)
    proxyTestSuccess.value = res.success
    proxyTestMsg.value = res.message
  } catch (e: any) {
    proxyTestSuccess.value = false
    proxyTestMsg.value = '测试失败: ' + (e?.message || e)
  } finally {
    isTestingProxy.value = false
  }
}

// 保存代理设置
const handleSaveProxy = async () => {
  const pUrl = composedProxyURL.value
  try {
    await SetProxy(pUrl)
    currentProxy.value = pUrl
    showProxyModal.value = false
    refreshProfile()
    if (showProbeModal.value) {
      handleRunDoctor(true)
    }
  } catch (e: any) {
    alert('保存代理失败: ' + e)
  }
}

// 清除代理
const handleClearProxy = async () => {
  try {
    await SetProxy('')
    currentProxy.value = ''
    proxyProtocol.value = 'http'
    proxyHost.value = '127.0.0.1'
    proxyPort.value = '7890'
    proxyUser.value = ''
    proxyPass.value = ''
    showProxyModal.value = false
    if (showProbeModal.value) {
      handleRunDoctor(true)
    }
  } catch (e: any) {
    alert('清除代理失败: ' + e)
  }
}

// 浏览选择目录
const handleChooseDir = async () => {
  try {
    const dir = await ChooseDirectory()
    if (dir) downloadDir.value = dir
  } catch (e) {
    console.error(e)
  }
}

// 刷新状态与额度
const refreshProfile = async () => {
  try {
    const profile = await GetProfile()
    userProfile.value = profile
  } catch (e) {
    console.error(e)
  }
}

onMounted(async () => {
  try {
    WindowSetTitle(`Zlib GUI ${APP_VERSION}`)
    document.title = `Zlib GUI ${APP_VERSION}`
  } catch (e) {
    // ignore
  }

  try {
    const config = await GetConfig()
    currentDomain.value = config.domain
    currentProxy.value = config.proxy
    downloadDir.value = config.download_path
    if (config.proxy) {
      parseProxyToForm(config.proxy)
    }
    if (config.kindle) {
      kindleTo.value = config.kindle.to || ''
      kindleFrom.value = config.kindle.from || ''
      kindleSMTPHost.value = config.kindle.smtp_host || 'smtp.qq.com'
      kindleSMTPPort.value = config.kindle.smtp_port || 465
    }
    if (config.smtp_password) {
      kindleSMTPPassword.value = config.smtp_password
    }

    // 检查原版 ~/.config/zlib/session.json 和 .env
    const sessStatus = await CheckSessionStatus()
    if (!sessStatus.has_session) {
      isFirstLaunch.value = true
      showProbeModal.value = true
      handleRunDoctor(false)
    } else {
      refreshProfile()
    }
  } catch (e) {
    console.error(e)
  }

  // 初始化时恢复本地历史下载记录
  loadTasksFromStorage()

  // 监听后端广播的下载进度
  EventsOn('download_progress', (data: any) => {
    if (data && data.id) {
      const task = {
        ...downloadTasks.value[data.id],
        ...data
      }
      if (task.status === 'error' && isQuotaExceededError(task.error)) {
        task.error = '下载错误，额度用尽'
        triggerQuotaWarning()
      }
      downloadTasks.value[data.id] = task
      saveTasksToStorage()
    }
  })

  // 监听后端下载完成后的额度即时更新广播
  EventsOn('profile_updated', () => {
    refreshProfile()
  })
})

// 监听下载任务变化以保持本地持久化
watch(
  downloadTasks,
  () => {
    saveTasksToStorage()
  },
  { deep: true }
)
</script>

<template>
  <div class="h-screen w-screen flex flex-col overflow-hidden bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 transition-colors">
    <!-- 顶部极简磨砂导航栏 -->
    <header class="h-16 px-6 glass flex items-center justify-between z-20 shrink-0 shadow-sm">
      <div class="flex items-center space-x-3">
        <!-- 主 Logo: 裁剪后的小狸/土拨鼠吉祥物 -->
        <div class="w-10 h-10 rounded-2xl bg-amber-50 dark:bg-slate-800/80 flex items-center justify-center p-1 border border-amber-200/60 dark:border-slate-700 shadow-sm shrink-0 overflow-hidden">
          <img :src="logoImg" alt="Z-Library Logo" class="w-full h-full object-contain transform hover:scale-110 transition duration-300" />
        </div>
        <!-- 副 Logo: Z-LIB GUI 图片标志 -->
        <div class="flex items-center">
          <img :src="subLogoImg" alt="Z-LIB GUI" class="h-7 w-auto object-contain select-none" />
        </div>
      </div>

      <!-- 右侧操作区 -->
      <div class="flex items-center space-x-2.5">
        <!-- 当前服务器文字按钮 -->
        <button
          @click="openServerModal"
          class="px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800/80 hover:bg-slate-200 dark:hover:bg-slate-700/80 text-xs font-semibold text-teal-600 dark:text-teal-400 border border-slate-200/80 dark:border-slate-700/80 transition flex items-center space-x-1.5"
          :title="t('header.serverTooltip')"
        >
          <Server class="w-3.5 h-3.5" />
          <span>{{ t('header.currentServer') }}: {{ displayDomain }}</span>
        </button>

        <!-- 代理指示状态 -->
        <button
          @click="showProxyModal = true"
          :class="[
            'px-2.5 py-1.5 rounded-xl text-xs font-medium flex items-center space-x-1.5 transition border',
            currentProxy
              ? 'bg-emerald-50 dark:bg-emerald-950/40 text-emerald-600 dark:text-emerald-400 border-emerald-200 dark:border-emerald-800/40'
              : 'text-slate-500 hover:bg-slate-200/60 dark:hover:bg-slate-800/60 border-transparent'
          ]"
          :title="t('header.proxyTooltip')"
        >
          <Globe2 class="w-3.5 h-3.5" />
          <span>{{ currentProxy ? t('header.proxyConnected') : t('header.directMode') }}</span>
        </button>

        <!-- 下载抽屉入口 -->
        <button
          @click="showDownloadsDrawer = true"
          class="relative p-2.5 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800/60 transition"
          :title="t('header.downloadsTooltip')"
        >
          <Download class="w-5 h-5" />
          <span
            v-if="activeDownloadsCount > 0"
            class="absolute top-1.5 right-1.5 w-2 h-2 rounded-full bg-teal-500 animate-ping"
          />
        </button>

        <!-- 暗黑模式切换 -->
        <button
          @click="toggleDark"
          class="p-2.5 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800/60 transition"
          :title="t('header.themeTooltip')"
        >
          <Sun v-if="isDark" class="w-5 h-5 text-amber-400" />
          <Moon v-else class="w-5 h-5 text-slate-600" />
        </button>

        <!-- 设置图标 (常规设置、账号信息、Kindle、默认下载目录、语言) -->
        <button
          @click="showSettingsModal = true"
          class="p-2.5 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800/60 transition"
          :title="t('header.settingsTooltip')"
        >
          <Sliders class="w-5 h-5" />
        </button>

        <!-- 关于图标 (新增在设置图标右侧) -->
        <button
          @click="showAboutModal = true"
          class="p-2.5 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800/60 transition"
          :title="t('header.aboutTooltip')"
        >
          <Info class="w-5 h-5 text-teal-600 dark:text-teal-400" />
        </button>

        <!-- 用户登录与额度 -->
        <div class="h-6 w-px bg-slate-300 dark:bg-slate-800 mx-1" />

        <template v-if="userProfile?.is_logged_in">
          <div class="flex items-center space-x-3 bg-white/70 dark:bg-slate-900/70 py-1.5 px-3.5 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm text-sm">
            <div class="flex flex-col text-right">
              <span class="text-xs text-slate-400">{{ t('header.dailyRemaining') }}</span>
              <span class="text-xs font-semibold text-teal-600 dark:text-teal-400">
                {{ userProfile.download_limit?.daily_remaining ?? '--' }} / {{ userProfile.download_limit?.daily_allowed ?? '--' }}
              </span>
            </div>
            <button @click="handleLogout" :title="t('header.logout')" class="text-slate-400 hover:text-rose-500 transition">
              <LogOut class="w-4 h-4" />
            </button>
          </div>
        </template>
        <template v-else>
          <button
            @click="showLoginModal = true"
            class="flex items-center space-x-1.5 px-4 py-2 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-sm font-medium shadow-md shadow-teal-600/20 transition active:scale-95"
          >
            <User class="w-4 h-4" />
            <span>{{ t('header.login') }}</span>
          </button>
        </template>
      </div>
    </header>

    <!-- 中间主体区域 -->
    <main class="flex-1 flex flex-col overflow-hidden relative">
      <!-- 搜索与筛选控制栏 -->
      <div class="p-6 pb-4 max-w-5xl w-full mx-auto flex flex-col space-y-4 shrink-0">
        <!-- 搜索输入框 -->
        <div class="relative flex items-center shadow-sm">
          <Search class="w-5 h-5 absolute left-4 text-slate-400" />
          <input
            v-model="searchQuery"
            @keyup.enter="handleSearch(1)"
            type="text"
            :placeholder="t('search.placeholder')"
            class="w-full pl-12 pr-28 py-3.5 bg-white dark:bg-slate-900/90 rounded-2xl border border-slate-200 dark:border-slate-800/80 focus:outline-none focus:ring-2 focus:ring-teal-500/40 text-base transition shadow-sm"
          />
          <button
            @click="handleSearch(1)"
            :disabled="isSearching"
            class="absolute right-2 px-5 py-2 bg-teal-600 hover:bg-teal-500 text-white rounded-xl text-sm font-medium transition flex items-center space-x-1.5 shadow-sm active:scale-95 disabled:opacity-50"
          >
            <Loader2 v-if="isSearching" class="w-4 h-4 animate-spin" />
            <span v-else>{{ t('search.searchBtn') }}</span>
          </button>
        </div>

        <!-- 格式过滤与语言 -->
        <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400 pt-1">
          <div class="flex items-center space-x-2 overflow-x-auto py-1">
            <span class="font-medium mr-1 text-slate-400">{{ t('search.formatFilter') }}:</span>
            <button
              v-for="ext in extensions"
              :key="ext"
              @click="selectExt(ext)"
              :class="[
                'px-3 py-1.5 rounded-lg font-medium transition cursor-pointer',
                selectedExtension === ext
                  ? 'bg-teal-600 text-white shadow-sm shadow-teal-600/20'
                  : 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200/60 dark:border-slate-800'
              ]"
            >
              {{ ext }}
            </button>
          </div>

          <div class="flex items-center space-x-2 shrink-0 ml-4">
            <select
              v-model="selectedLanguage"
              @change="handleSearch(1)"
              class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-lg px-2.5 py-1.5 text-xs text-slate-700 dark:text-slate-300 focus:outline-none cursor-pointer"
            >
              <option v-for="lang in languages" :key="lang.value" :value="lang.value">
                {{ lang.label }}
              </option>
            </select>
          </div>
        </div>
      </div>

      <!-- 书籍列表/卡片滚动流 -->
      <div class="flex-1 overflow-y-auto px-6 pb-8">
        <div class="max-w-5xl mx-auto">
          <!-- 空状态 (两行大3号感叹，当前服务器文字与金黄色域名) -->
          <div v-if="!searchResults.length && !isSearching" class="h-96 flex flex-col items-center justify-center text-center text-slate-400">
            <div class="w-20 h-20 rounded-3xl bg-slate-100 dark:bg-slate-900/60 flex items-center justify-center mb-4 border border-slate-200/50 dark:border-slate-800">
              <BookOpen class="w-10 h-10 text-slate-400/60" />
            </div>
            <p class="text-lg sm:text-xl font-extrabold text-slate-800 dark:text-slate-100 tracking-wide">
              {{ t('aboutModal.sloganLine1') }}
            </p>
            <p class="text-lg sm:text-xl font-extrabold text-slate-800 dark:text-slate-100 tracking-wide mt-1">
              {{ t('aboutModal.sloganLine2') }}
            </p>
            <p class="text-xs text-slate-400 mt-3 font-medium">
              <span>{{ t('search.currentServerLabel') }}：</span>
              <span class="text-amber-500 font-semibold font-mono">{{ displayDomain }}</span>
            </p>
          </div>

          <!-- 搜索加载中 -->
          <div v-if="isSearching" class="h-96 flex flex-col items-center justify-center text-slate-400">
            <Loader2 class="w-8 h-8 text-teal-500 animate-spin mb-3" />
            <p class="text-sm font-medium">{{ t('search.searching') }}</p>
          </div>

          <!-- 书籍卡片 -->
          <div v-if="searchResults.length && !isSearching" class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div
              v-for="book in searchResults"
              :key="book.id"
              class="group bg-white dark:bg-slate-900/70 border border-slate-200/80 dark:border-slate-800/80 rounded-2xl p-4 flex space-x-4 hover:shadow-lg hover:border-teal-500/30 transition-all duration-200"
            >
              <div class="w-20 h-28 shrink-0 bg-slate-100 dark:bg-slate-800 rounded-xl overflow-hidden shadow-inner flex items-center justify-center border border-slate-200/50 dark:border-slate-800">
                <img
                  v-if="book.cover"
                  :src="book.cover"
                  :alt="book.name"
                  class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
                  loading="lazy"
                />
                <FileText v-else class="w-8 h-8 text-slate-400" />
              </div>

              <div class="flex-1 flex flex-col justify-between overflow-hidden">
                <div>
                  <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100 line-clamp-2" :title="book.name">
                    {{ book.name }}
                  </h3>
                  <p class="text-xs text-slate-500 dark:text-slate-400 mt-1 truncate" :title="(book.authors || []).join(', ')">
                    {{ (book.authors && book.authors.length) ? book.authors.join(', ') : t('book.unknownAuthor') }}
                  </p>
                  <div class="flex flex-wrap items-center gap-1.5 mt-2">
                    <span v-if="book.extension" class="px-2 py-0.5 rounded-md bg-teal-50 dark:bg-teal-950/50 text-teal-700 dark:text-teal-300 text-[10px] font-semibold border border-teal-200/50 dark:border-teal-800/40">
                      {{ book.extension }}
                    </span>
                    <span v-if="book.size" class="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 text-[10px]">
                      {{ book.size }}
                    </span>
                    <span v-if="book.year" class="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 text-[10px]">
                      {{ book.year }}
                    </span>
                  </div>
                </div>

                <!-- 底部操作按钮 -->
                <div class="flex items-center justify-end space-x-2 pt-2 border-t border-slate-100 dark:border-slate-800/60 mt-2">
                  <button
                    @click="handleDownload(book)"
                    class="px-3.5 py-1.5 rounded-xl bg-teal-50 dark:bg-teal-950/40 text-teal-600 dark:text-teal-400 hover:bg-teal-600 hover:text-white text-xs font-semibold flex items-center space-x-1.5 transition active:scale-95 border border-teal-200/40 dark:border-teal-800/40"
                  >
                    <Download class="w-3.5 h-3.5" />
                    <span>{{ t('book.download') }}</span>
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- 分页器：首页、上一页、页码、下一页、尾页、页码直达 -->
          <div v-if="searchResults.length && totalPages > 1" class="flex flex-wrap items-center justify-center gap-2.5 mt-8 pb-4">
            <!-- 首页按钮 (当前不是第一页才显示) -->
            <button
              v-if="currentPage > 1"
              @click="handleSearch(1)"
              :disabled="isSearching"
              class="px-3 py-1.5 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 text-xs font-medium hover:bg-slate-100 dark:hover:bg-slate-800 transition flex items-center space-x-1"
              :title="t('pagination.firstPage')"
            >
              <ChevronsLeft class="w-3.5 h-3.5" />
              <span>{{ t('pagination.firstPage') }}</span>
            </button>

            <!-- 上一页 -->
            <button
              :disabled="currentPage <= 1 || isSearching"
              @click="handleSearch(currentPage - 1)"
              class="px-3.5 py-1.5 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 text-xs font-medium disabled:opacity-40 hover:bg-slate-100 dark:hover:bg-slate-800 transition flex items-center space-x-1"
            >
              <ChevronLeft class="w-3.5 h-3.5" />
              <span>{{ t('pagination.prevPage') }}</span>
            </button>

            <!-- 页码信息 -->
            <span class="text-xs font-semibold text-slate-500 px-2">
              {{ t('pagination.pageInfo', { current: currentPage, total: totalPages }) }}
            </span>

            <!-- 下一页 -->
            <button
              :disabled="currentPage >= totalPages || isSearching"
              @click="handleSearch(currentPage + 1)"
              class="px-3.5 py-1.5 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 text-xs font-medium disabled:opacity-40 hover:bg-slate-100 dark:hover:bg-slate-800 transition flex items-center space-x-1"
            >
              <span>{{ t('pagination.nextPage') }}</span>
              <ChevronRight class="w-3.5 h-3.5" />
            </button>

            <!-- 尾页按钮 (当前不是尾页才显示) -->
            <button
              v-if="currentPage < totalPages"
              @click="handleSearch(totalPages)"
              :disabled="isSearching"
              class="px-3 py-1.5 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 text-xs font-medium hover:bg-slate-100 dark:hover:bg-slate-800 transition flex items-center space-x-1"
              :title="t('pagination.lastPage')"
            >
              <span>{{ t('pagination.lastPage') }}</span>
              <ChevronsRight class="w-3.5 h-3.5" />
            </button>

            <!-- 页码输入直达 -->
            <div class="flex items-center space-x-1 ml-2">
              <input
                v-model="jumpPageInput"
                @keyup.enter="handleJumpPage"
                type="number"
                min="1"
                :max="totalPages"
                :placeholder="t('pagination.pageInputPlaceholder')"
                class="w-16 px-2.5 py-1 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-lg text-xs text-center focus:outline-none focus:ring-1 focus:ring-teal-500 font-mono"
              />
              <button
                @click="handleJumpPage"
                class="p-1.5 rounded-lg bg-teal-600 hover:bg-teal-500 text-white shadow-sm transition active:scale-95"
                :title="t('pagination.jumpTooltip')"
              >
                <ArrowRight class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- 弹窗 1: 服务器可用性测试与更换服务器 -->
    <div
      v-if="showProbeModal"
      class="fixed inset-0 z-50 bg-black/50 backdrop-blur-md flex items-center justify-center p-4"
    >
      <div class="w-full max-w-2xl bg-white dark:bg-slate-900 rounded-3xl shadow-2xl p-6 border border-slate-200 dark:border-slate-800 flex flex-col max-h-[90vh]">
        <!-- 头部 -->
        <div class="flex items-center justify-between pb-4 border-b border-slate-200 dark:border-slate-800 shrink-0">
          <div class="flex items-center space-x-2.5">
            <Server class="w-6 h-6 text-teal-500" />
            <div>
              <template v-if="isFirstLaunch">
                <h2 class="font-bold text-base text-slate-900 dark:text-slate-100">{{ t('serverModal.titleFirstLaunch') }}</h2>
                <p class="text-xs text-slate-400 mt-0.5">{{ t('serverModal.subtitleFirstLaunch') }}</p>
              </template>
              <template v-else>
                <h2 class="font-bold text-base text-slate-900 dark:text-slate-100">{{ t('serverModal.titleNormal') }}</h2>
                <p class="text-xs text-slate-400 mt-0.5">{{ t('serverModal.subtitleNormal') }}</p>
              </template>
            </div>
          </div>
          <button @click="showProbeModal = false" class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200">
            <X class="w-5 h-5" />
          </button>
        </div>

        <!-- 顶部操作条：常规首页检测排第一、深度检测排第二、设置代理服务器排第三 -->
        <div class="flex items-center justify-between py-3.5 border-b border-slate-100 dark:border-slate-800/80 shrink-0">
          <div class="flex items-center space-x-2">
            <!-- 1. 常规首页检测 (默认排第一) -->
            <button
              @click="handleRunDoctor(false)"
              :disabled="isDoctorProbing"
              class="px-3.5 py-2 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold shadow-sm transition flex items-center space-x-1.5 disabled:opacity-50"
              :title="t('serverModal.standardDoctorTip')"
            >
              <RefreshCw :class="['w-3.5 h-3.5', isDoctorProbing ? 'animate-spin' : '']" />
              <span>{{ t('serverModal.standardDoctor') }}</span>
            </button>

            <!-- 2. 深度检测 (--eapi 排第二) -->
            <button
              @click="handleRunDoctor(true)"
              :disabled="isDoctorProbing"
              class="px-3 py-2 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-300 text-xs font-semibold transition flex items-center space-x-1.5 disabled:opacity-50"
              :title="t('serverModal.deepDoctorTip')"
            >
              <span>{{ t('serverModal.deepDoctor') }}</span>
            </button>

            <!-- 3. 设置代理服务器 (排第三) -->
            <button
              @click="showProxyModal = true"
              class="px-3 py-2 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-300 text-xs font-semibold transition flex items-center space-x-1.5"
            >
              <Settings class="w-3.5 h-3.5 text-slate-500" />
              <span>{{ t('serverModal.setProxy') }}</span>
            </button>
          </div>

          <!-- 当前已使用代理提示 (图标 + 文字) -->
          <div v-if="currentProxy" class="flex items-center space-x-1.5 text-xs text-emerald-600 dark:text-emerald-400 bg-emerald-50 dark:bg-emerald-950/40 px-3 py-1.5 rounded-xl border border-emerald-200/60 dark:border-emerald-800/40 font-medium">
            <CheckCircle2 class="w-4 h-4 text-emerald-500" />
            <span class="truncate max-w-[160px]" :title="currentProxy">{{ t('serverModal.currentProxyActive', { proxy: currentProxy }) }}</span>
          </div>
          <div v-else class="text-xs text-slate-400">
            {{ t('serverModal.directModeNotice') }}
          </div>
        </div>

        <!-- 节点列表 -->
        <div class="flex-1 overflow-y-auto my-3 pr-1">
          <div v-if="isDoctorProbing" class="py-12 flex flex-col items-center justify-center text-slate-400">
            <Loader2 class="w-7 h-7 text-teal-500 animate-spin mb-2" />
            <span class="text-xs">{{ t('serverModal.probing') }}</span>
          </div>

          <div v-else-if="doctorResults.length" class="space-y-1.5">
            <div
              v-for="item in doctorResults"
              :key="item.domain"
              @click="selectDomainNode(item.domain)"
              :class="[
                'p-3 rounded-xl border text-xs flex items-center justify-between cursor-pointer transition',
                item.is_selected
                  ? 'border-teal-500 bg-teal-50/50 dark:bg-teal-950/30 shadow-sm'
                  : 'border-slate-200 dark:border-slate-800 hover:bg-slate-50 dark:hover:bg-slate-800/40'
              ]"
            >
              <div class="flex items-center space-x-2.5">
                <span v-if="item.status === 'healthy' || item.status === 'challenged'" class="text-emerald-500 text-sm font-bold">
                  ✔️
                </span>
                <span v-else class="text-rose-500 text-sm font-bold">
                  ❌
                </span>

                <div>
                  <div class="font-semibold text-slate-800 dark:text-slate-200 flex items-center space-x-2">
                    <span>{{ item.domain }}</span>
                    <span v-if="item.is_selected" class="text-[10px] bg-teal-600 text-white px-1.5 py-0.2 rounded font-normal">{{ t('serverModal.currentNodeTag') }}</span>
                  </div>
                  <div v-if="item.detail" class="text-[11px] text-slate-400 mt-0.5 truncate max-w-sm">{{ item.detail }}</div>
                </div>
              </div>

              <div class="flex items-center space-x-2.5">
                <span
                  :class="[
                    'text-[10px] px-2 py-0.5 rounded font-medium',
                    (item.status === 'healthy' || item.status === 'challenged')
                      ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
                      : 'bg-rose-100 text-rose-700 dark:bg-rose-950/60 dark:text-rose-300'
                  ]"
                >
                  {{ item.status }} ({{ item.http_status || '-' }})
                </span>
                <span class="text-[11px] font-mono text-slate-400 w-16 text-right">{{ item.latency_ms }} ms</span>
              </div>
            </div>
          </div>
        </div>

        <!-- 底部提示 (三行提示词) -->
        <div class="pt-3 border-t border-slate-200 dark:border-slate-800 flex flex-col space-y-1.5 shrink-0">
          <p class="text-xs text-slate-600 dark:text-slate-300 flex items-center space-x-1 font-medium">
            <CheckCircle2 class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
            <span>{{ t('serverModal.tipLine1') }}</span>
          </p>
          <p class="text-xs text-amber-600 dark:text-amber-400 flex items-center space-x-1">
            <AlertCircle class="w-3.5 h-3.5 shrink-0" />
            <span>{{ t('serverModal.tipLine2') }}</span>
          </p>
          <p class="text-xs text-teal-600 dark:text-teal-400 flex items-center space-x-1">
            <AlertCircle class="w-3.5 h-3.5 shrink-0" />
            <span>{{ t('serverModal.tipLine3') }}</span>
          </p>
        </div>
      </div>
    </div>

    <!-- 弹窗 2: 设置代理服务器 -->
    <div
      v-if="showProxyModal"
      class="fixed inset-0 z-50 bg-black/50 backdrop-blur-md flex items-center justify-center p-4"
      @click.self="showProxyModal = false"
    >
      <div class="w-full max-w-lg bg-white dark:bg-slate-900 rounded-3xl shadow-2xl p-6 border border-slate-200 dark:border-slate-800">
        <div class="flex items-center justify-between pb-4 border-b border-slate-200 dark:border-slate-800">
          <div class="flex items-center space-x-2">
            <Globe2 class="w-5 h-5 text-teal-500" />
            <h2 class="font-bold text-base">{{ t('proxyModal.title') }}</h2>
          </div>
          <button @click="showProxyModal = false" class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="space-y-4 my-4">
          <!-- 协议类型 -->
          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('proxyModal.protocol') }}</label>
            <div class="flex rounded-xl bg-slate-100 dark:bg-slate-800 p-1">
              <button
                v-for="p in ['http', 'https', 'socks5']"
                :key="p"
                @click="proxyProtocol = p as any"
                :class="[
                  'flex-1 py-1.5 text-xs font-semibold uppercase rounded-lg transition',
                  proxyProtocol === p ? 'bg-white dark:bg-slate-900 text-teal-600 dark:text-teal-400 shadow-sm' : 'text-slate-500'
                ]"
              >
                {{ p }}
              </button>
            </div>
          </div>

          <!-- IP 与 端口 -->
          <div class="grid grid-cols-3 gap-3">
            <div class="col-span-2">
              <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('proxyModal.host') }}</label>
              <input
                v-model="proxyHost"
                type="text"
                :placeholder="t('proxyModal.placeholderHost')"
                class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none font-mono"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('proxyModal.port') }}</label>
              <input
                v-model="proxyPort"
                type="text"
                :placeholder="t('proxyModal.placeholderPort')"
                class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none font-mono"
              />
            </div>
          </div>

          <!-- 用户名与密码 -->
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('proxyModal.username') }}</label>
              <input
                v-model="proxyUser"
                type="text"
                :placeholder="t('proxyModal.placeholderUser')"
                class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('proxyModal.password') }}</label>
              <input
                v-model="proxyPass"
                type="password"
                :placeholder="t('proxyModal.placeholderPass')"
                class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none"
              />
            </div>
          </div>

          <!-- 测试代理按钮 -->
          <div class="pt-2">
            <div class="flex items-center space-x-3">
              <button
                @click="handleTestProxy"
                :disabled="!canTestProxy || isTestingProxy"
                :class="[
                  'px-4 py-2 rounded-xl text-xs font-semibold transition flex items-center space-x-1.5 shadow-sm',
                  canTestProxy
                    ? 'bg-emerald-600 hover:bg-emerald-500 text-white cursor-pointer active:scale-95'
                    : 'bg-slate-200 dark:bg-slate-800 text-slate-400 cursor-not-allowed'
                ]"
              >
                <Loader2 v-if="isTestingProxy" class="w-3.5 h-3.5 animate-spin" />
                <span>{{ isTestingProxy ? t('proxyModal.testingBtn') : t('proxyModal.testProxy') }}</span>
              </button>
              <span class="text-[11px] text-slate-400">端点: https://www.google.com/generate_204</span>
            </div>

            <div
              v-if="proxyTestMsg"
              :class="[
                'mt-3 p-3 rounded-xl border text-xs flex items-center space-x-2',
                proxyTestSuccess === true
                  ? 'bg-emerald-50 dark:bg-emerald-950/40 border-emerald-200 text-emerald-600 dark:text-emerald-400'
                  : proxyTestSuccess === false
                  ? 'bg-rose-50 dark:bg-rose-950/40 border-rose-200 text-rose-600 dark:text-rose-400'
                  : 'bg-slate-50 dark:bg-slate-800 border-slate-200 text-slate-500'
              ]"
            >
              <CheckCircle2 v-if="proxyTestSuccess === true" class="w-4 h-4 shrink-0" />
              <AlertCircle v-else-if="proxyTestSuccess === false" class="w-4 h-4 shrink-0" />
              <span>{{ proxyTestMsg }}</span>
            </div>
          </div>
        </div>

        <div class="flex items-center justify-between pt-4 border-t border-slate-200 dark:border-slate-800">
          <button
            @click="handleClearProxy"
            class="text-xs text-rose-500 hover:text-rose-600 font-medium"
          >
            {{ t('proxyModal.clearProxy') }}
          </button>
          <div class="flex space-x-2">
            <button
              @click="showProxyModal = false"
              class="px-4 py-2 rounded-xl text-xs font-medium text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              @click="handleSaveProxy"
              class="px-5 py-2 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold shadow-md shadow-teal-600/20 active:scale-95 transition"
            >
              {{ t('proxyModal.saveProxy') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 弹窗 3: 系统设置弹窗 (Tab: 常规设置 / Kindle 投递) -->
    <div
      v-if="showSettingsModal"
      class="fixed inset-0 z-50 bg-black/50 backdrop-blur-md flex items-center justify-center p-4"
      @click.self="showSettingsModal = false"
    >
      <div class="w-full max-w-lg bg-white dark:bg-slate-900 rounded-3xl shadow-2xl p-6 border border-slate-200 dark:border-slate-800">
        <div class="flex items-center justify-between pb-3 border-b border-slate-200 dark:border-slate-800">
          <div class="flex items-center space-x-3">
            <Sliders class="w-5 h-5 text-teal-500" />
            <h2 class="font-bold text-base">{{ t('settingsModal.title') }}</h2>
          </div>
          <button @click="showSettingsModal = false" class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200">
            <X class="w-5 h-5" />
          </button>
        </div>

        <!-- Tab 切换 -->
        <div class="flex rounded-xl bg-slate-100 dark:bg-slate-800 p-1 my-3">
          <button
            @click="settingsTab = 'general'"
            :class="[
              'flex-1 py-1.5 text-xs font-semibold rounded-lg transition',
              settingsTab === 'general' ? 'bg-white dark:bg-slate-900 text-teal-600 dark:text-teal-400 shadow-sm' : 'text-slate-500'
            ]"
          >
            {{ t('settingsModal.tabGeneral') }}
          </button>
          <button
            @click="settingsTab = 'kindle'"
            :class="[
              'flex-1 py-1.5 text-xs font-semibold rounded-lg transition',
              settingsTab === 'kindle' ? 'bg-white dark:bg-slate-900 text-teal-600 dark:text-teal-400 shadow-sm' : 'text-slate-500'
            ]"
          >
            {{ t('settingsModal.tabKindle') }}
          </button>
        </div>

        <!-- 常规与账号面板 -->
        <div v-if="settingsTab === 'general'" class="space-y-4 my-4">
          <!-- 账号信息展示 (规范化显示用户名/邮箱) -->
          <div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-800">
            <div class="text-[11px] font-semibold text-slate-400 mb-1">{{ t('settingsModal.accountInfo') }}</div>
            <div class="flex items-center justify-between">
              <span class="text-sm font-semibold text-slate-800 dark:text-slate-200 font-mono">
                {{ userProfile?.is_logged_in ? (userProfile.account_email ? `${t('settingsModal.accountInfo')}: ${userProfile.account_email}` : t('settingsModal.userCookieAuth')) : t('settingsModal.notLoggedIn') }}
              </span>
              <div class="flex items-center space-x-2.5">
                <button
                  @click="showRegistrationModal = true"
                  class="text-xs text-amber-600 dark:text-amber-400 hover:underline flex items-center space-x-1 font-medium"
                >
                  <Mail class="w-3.5 h-3.5" />
                  <span>{{ t('settingsModal.registerMethodBtn') }}</span>
                </button>
                <button
                  v-if="userProfile?.is_logged_in"
                  @click="handleLogout"
                  class="text-xs text-rose-500 hover:underline"
                >
                  {{ t('settingsModal.logoutAccount') }}
                </button>
                <button
                  v-else
                  @click="showLoginModal = true; showSettingsModal = false"
                  class="text-xs text-teal-600 hover:underline font-semibold"
                >
                  {{ t('settingsModal.loginNow') }}
                </button>
              </div>
            </div>
          </div>

          <!-- 默认下载目录设置 -->
          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
              {{ t('settingsModal.downloadDirLabel') }}
            </label>
            <div class="flex items-center space-x-2">
              <input
                v-model="downloadDir"
                type="text"
                readonly
                class="flex-1 px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-mono truncate"
              />
              <button
                @click="handleChooseDir"
                class="px-3.5 py-2.5 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 border border-slate-200 dark:border-slate-700 text-xs font-semibold flex items-center space-x-1 shrink-0"
              >
                <Folder class="w-4 h-4 text-teal-500" />
                <span>{{ t('settingsModal.chooseDir') }}</span>
              </button>
            </div>
            <p class="text-[11px] text-slate-400 mt-1">{{ t('settingsModal.downloadDirTip') }}</p>
          </div>

          <!-- 界面显示语言设置 (独立 i18n 语言包) -->
          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
              {{ t('settingsModal.languageLabel') }}
            </label>
            <div class="relative">
              <select
                :value="currentLocale"
                @change="(e: any) => setLocale(e.target.value)"
                class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs text-slate-800 dark:text-slate-200 focus:ring-2 focus:ring-teal-500/40 focus:outline-none cursor-pointer"
              >
                <option value="zh-CN">{{ t('settingsModal.languageZh') }}</option>
                <option value="en-US">{{ t('settingsModal.languageEn') }}</option>
              </select>
            </div>
            <p class="text-[11px] text-slate-400 mt-1">
              {{ t('settingsModal.languageHelpTip') }}
            </p>
          </div>
        </div>

        <!-- Kindle 配置面板 -->
        <div v-else class="space-y-3.5 my-4">
          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
              {{ t('kindleTab.toLabel') }}
            </label>
            <input
              v-model="kindleTo"
              type="text"
              placeholder="yourname@kindle.cn"
              class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
              {{ t('kindleTab.fromLabel') }}
            </label>
            <input
              v-model="kindleFrom"
              type="text"
              placeholder="sender@example.com"
              class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none"
            />
          </div>

          <div class="grid grid-cols-3 gap-3">
            <div class="col-span-2">
              <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('kindleTab.smtpHostLabel') }}</label>
              <input
                v-model="kindleSMTPHost"
                type="text"
                placeholder="smtp.qq.com"
                class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none font-mono"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('kindleTab.smtpPortLabel') }}</label>
              <input
                v-model="kindleSMTPPort"
                type="number"
                placeholder="465"
                class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none font-mono"
              />
            </div>
          </div>

          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
              {{ t('kindleTab.smtpPasswordLabel') }}
            </label>
            <input
              v-model="kindleSMTPPassword"
              type="password"
              placeholder="••••••••••••"
              class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none"
            />
          </div>

          <div class="flex justify-end pt-2">
            <button
              @click="handleSaveKindle"
              class="px-4 py-2 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold shadow-sm transition"
            >
              {{ t('settingsModal.saveKindleBtn') }}
            </button>
          </div>
        </div>

        <div class="flex justify-end pt-3 border-t border-slate-200 dark:border-slate-800">
          <button
            @click="showSettingsModal = false"
            class="px-5 py-2 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-300 text-xs font-semibold transition"
          >
            {{ t('settingsModal.doneBtn') }}
          </button>
        </div>
      </div>
    </div>

    <!-- 弹窗 4: 登录弹窗 (账号密码 / Cookie 导入) -->
    <div
      v-if="showLoginModal"
      class="fixed inset-0 z-50 bg-black/40 backdrop-blur-sm flex items-center justify-center p-4"
      @click.self="showLoginModal = false"
    >
      <div class="w-full max-w-md bg-white dark:bg-slate-900 rounded-3xl shadow-2xl p-6 border border-slate-200 dark:border-slate-800">
        <div class="flex items-center justify-between pb-4 border-b border-slate-200 dark:border-slate-800">
          <div class="flex items-center space-x-2">
            <User class="w-5 h-5 text-teal-500" />
            <h2 class="font-bold text-base">{{ t('loginModal.title') }}</h2>
          </div>
          <button @click="showLoginModal = false" class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="flex rounded-xl bg-slate-100 dark:bg-slate-800 p-1 my-4">
          <button
            @click="loginMode = 'account'"
            :class="[
              'flex-1 py-1.5 text-xs font-medium rounded-lg transition',
              loginMode === 'account' ? 'bg-white dark:bg-slate-900 text-teal-600 dark:text-teal-400 shadow-sm' : 'text-slate-500'
            ]"
          >
            {{ t('loginModal.modeAccount') }}
          </button>
          <button
            @click="loginMode = 'cookie'"
            :class="[
              'flex-1 py-1.5 text-xs font-medium rounded-lg transition',
              loginMode === 'cookie' ? 'bg-white dark:bg-slate-900 text-teal-600 dark:text-teal-400 shadow-sm' : 'text-slate-500'
            ]"
          >
            {{ t('loginModal.modeCookie') }}
          </button>
        </div>

        <div v-if="loginError" class="p-3 mb-4 rounded-xl bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-900 text-rose-600 dark:text-rose-400 text-xs flex items-center space-x-1.5">
          <AlertCircle class="w-4 h-4 shrink-0" />
          <span>{{ loginError }}</span>
        </div>

        <div v-if="loginMode === 'account'" class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('loginModal.emailLabel') }}</label>
            <input
              v-model="loginEmail"
              type="text"
              placeholder="name@example.com"
              class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('loginModal.passwordLabel') }}</label>
            <input
              v-model="loginPassword"
              type="password"
              placeholder="••••••••"
              class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs focus:ring-2 focus:ring-teal-500/40 focus:outline-none"
            />
          </div>
        </div>

        <div v-else class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
              {{ t('loginModal.cookieLabel') }}
            </label>
            <textarea
              v-model="cookieRaw"
              rows="4"
              placeholder="remix_userid=xxxx&#10;remix_userkey=yyyy"
              class="w-full p-3 bg-slate-50 dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-mono focus:ring-2 focus:ring-teal-500/40 focus:outline-none"
            />
          </div>
        </div>

        <div class="flex items-center justify-between pt-5 mt-4 border-t border-slate-200 dark:border-slate-800">
          <button
            @click="showRegistrationModal = true"
            class="text-xs text-amber-600 dark:text-amber-400 hover:underline flex items-center space-x-1 font-medium"
          >
            <Mail class="w-3.5 h-3.5" />
            <span>{{ t('settingsModal.registerMethodBtn') }}</span>
          </button>
          <div class="flex space-x-2.5">
            <button
              @click="showLoginModal = false"
              class="px-4 py-2 rounded-xl text-xs font-medium text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              @click="handleLogin"
              :disabled="isLoggingIn"
              class="px-5 py-2 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold shadow-md shadow-teal-600/20 active:scale-95 transition flex items-center space-x-1.5 disabled:opacity-50"
            >
              <Loader2 v-if="isLoggingIn" class="w-4 h-4 animate-spin" />
              <span>{{ isLoggingIn ? t('loginModal.loggingIn') : t('loginModal.submitLogin') }}</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 下载管理右侧抽屉 -->
    <div
      v-if="showDownloadsDrawer"
      class="fixed inset-0 z-50 bg-black/40 backdrop-blur-sm flex justify-end transition-opacity"
      @click.self="showDownloadsDrawer = false"
    >
      <div class="w-96 h-full bg-white dark:bg-slate-900 shadow-2xl p-6 flex flex-col justify-between border-l border-slate-200 dark:border-slate-800">
        <div>
          <div class="flex items-center justify-between pb-4 border-b border-slate-200 dark:border-slate-800">
            <div class="flex items-center space-x-2">
              <Download class="w-5 h-5 text-teal-500" />
              <h2 class="font-bold text-base">{{ t('downloadsDrawer.title') }}</h2>
            </div>
            <div class="flex items-center space-x-2">
              <button
                v-if="Object.keys(downloadTasks).length > 0"
                @click="handleClearTasks"
                class="px-2.5 py-1 text-xs rounded-lg text-slate-500 hover:text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 transition flex items-center space-x-1"
                :title="t('downloadsDrawer.clearRecords')"
              >
                <Trash2 class="w-3.5 h-3.5" />
                <span>{{ t('downloadsDrawer.clearRecords') }}</span>
              </button>
              <button @click="showDownloadsDrawer = false" class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200">
                <X class="w-5 h-5" />
              </button>
            </div>
          </div>

          <div class="my-4 p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-800 flex items-center justify-between">
            <div class="overflow-hidden mr-2">
              <div class="text-[10px] text-slate-400 font-medium">{{ t('downloadsDrawer.saveDirLabel') }}</div>
              <div class="text-xs text-slate-600 dark:text-slate-300 truncate font-mono" :title="downloadDir">{{ downloadDir }}</div>
            </div>
            <button @click="handleChooseDir" class="p-1.5 rounded-lg bg-white dark:bg-slate-700 text-slate-600 dark:text-slate-200 shadow-sm border border-slate-200 dark:border-slate-600 shrink-0 hover:bg-slate-50">
              <Folder class="w-4 h-4" />
            </button>
          </div>

          <div class="space-y-3 mt-4 max-h-[calc(100vh-220px)] overflow-y-auto pr-1">
            <div
              v-for="task in Object.values(downloadTasks)"
              :key="task.id"
              class="p-3.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-white/50 dark:bg-slate-800/40 flex flex-col space-y-2"
            >
              <div class="flex items-start justify-between">
                <span class="text-xs font-semibold text-slate-800 dark:text-slate-200 line-clamp-1 flex-1 mr-2" :title="task.book_name">
                  {{ task.book_name }}
                </span>
                <span v-if="task.status === 'downloading'" class="text-[11px] font-medium text-teal-600 dark:text-teal-400 shrink-0">
                  {{ task.speed_str }}
                </span>
                <span v-else-if="task.status === 'completed'" class="text-[11px] font-medium text-emerald-500 shrink-0 flex items-center space-x-1">
                  <CheckCircle2 class="w-3.5 h-3.5" />
                  <span>{{ t('downloadsDrawer.statusCompleted') }}</span>
                </span>
                <span v-else-if="task.status === 'cancelled'" class="text-[11px] font-medium text-amber-500 shrink-0 flex items-center space-x-1">
                  <span>{{ t('downloadsDrawer.statusCancelled') }}</span>
                </span>
                <span v-else-if="task.status === 'error'" class="text-[11px] font-medium text-rose-500 shrink-0 flex items-center space-x-1">
                  <AlertCircle class="w-3.5 h-3.5" />
                  <span>{{ t('downloadsDrawer.statusFailed') }}</span>
                </span>
              </div>

              <!-- 进度条 -->
              <div class="w-full h-1.5 bg-slate-100 dark:bg-slate-700 rounded-full overflow-hidden">
                <div
                  class="h-full bg-teal-500 transition-all duration-300"
                  :style="{ width: `${task.percentage || 0}%` }"
                />
              </div>

              <div class="flex justify-between items-center text-[10px] text-slate-400">
                <span>{{ task.percentage ? task.percentage.toFixed(1) : 0 }}%</span>
                <span v-if="task.file_path" class="truncate max-w-[180px] font-mono" :title="task.file_path">{{ task.file_path }}</span>
                <span v-else-if="task.error" class="text-rose-500 truncate max-w-[180px]" :title="task.error">{{ task.error }}</span>
              </div>

              <!-- 底部操作按钮 -->
              <div class="flex items-center justify-end space-x-1.5 pt-1 border-t border-slate-100 dark:border-slate-800/40">
                <!-- 下载中：取消按钮 -->
                <button
                  v-if="task.status === 'downloading'"
                  @click="handleCancelDownload(task.id)"
                  class="px-2.5 py-1 rounded-lg bg-rose-50 dark:bg-rose-950/40 text-rose-600 dark:text-rose-400 hover:bg-rose-600 hover:text-white text-[11px] font-medium transition active:scale-95"
                  :title="t('downloadsDrawer.cancelDownload')"
                >
                  {{ t('downloadsDrawer.cancelDownload') }}
                </button>

                <!-- 下载完成：投递Kindle (最左侧，避免与常用按钮混淆)、打开文件、打开文件夹 -->
                <template v-else-if="task.status === 'completed' && task.file_path">
                  <button
                    @click="handleSendToKindle(task.file_path, task.id)"
                    :disabled="isSendingKindle[task.id]"
                    class="p-1.5 rounded-lg bg-teal-50 dark:bg-teal-950/40 hover:bg-teal-600 hover:text-white text-teal-600 dark:text-teal-400 transition mr-auto"
                    :title="t('downloadsDrawer.sendToKindle')"
                  >
                    <Send class="w-3.5 h-3.5" />
                  </button>
                  <button
                    @click="handleOpenFile(task.file_path)"
                    class="p-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-600 dark:text-slate-300 transition"
                    :title="t('downloadsDrawer.openFile')"
                  >
                    <ExternalLink class="w-3.5 h-3.5" />
                  </button>
                  <button
                    @click="handleOpenFolder(task.file_path)"
                    class="p-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-600 dark:text-slate-300 transition"
                    :title="t('downloadsDrawer.openFolder')"
                  >
                    <FolderOpen class="w-3.5 h-3.5" />
                  </button>
                </template>
              </div>
            </div>

            <div v-if="!Object.keys(downloadTasks).length" class="text-center py-12 text-slate-400 text-xs">
              {{ t('downloadsDrawer.emptyTasks') }}
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 弹窗 5: 额度用尽拦截 Warning 模态框 (3秒自动消失或点击“我知道了”关闭) -->
    <div
      v-if="showQuotaWarning"
      class="fixed inset-0 z-50 bg-black/40 backdrop-blur-sm flex items-center justify-center p-4 transition-all"
      @click.self="closeQuotaWarning"
    >
      <div class="w-full max-w-sm bg-white dark:bg-slate-900 rounded-3xl shadow-2xl p-6 border border-amber-200 dark:border-amber-800/60 flex flex-col items-center text-center animate-in fade-in zoom-in-95 duration-200">
        <div class="w-12 h-12 rounded-2xl bg-amber-50 dark:bg-amber-950/60 border border-amber-200 dark:border-amber-800/80 flex items-center justify-center text-amber-500 mb-3 shadow-inner">
          <AlertTriangle class="w-6 h-6" />
        </div>
        <h3 class="font-bold text-base text-slate-900 dark:text-slate-100 mb-2">下载被拦截</h3>
        <p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed mb-5">
          出错，下载被拦截: 今日下载额度已用尽或下载被限制，请等待次日计数器重置即可继续下载新书。
        </p>
        <button
          @click="closeQuotaWarning"
          class="w-full py-2.5 rounded-xl bg-amber-500 hover:bg-amber-600 active:scale-95 text-white text-xs font-semibold shadow-md shadow-amber-500/20 transition"
        >
          {{ t('quotaWarning.iSee') }}
        </button>
      </div>
    </div>

    <!-- 弹窗: 注册账号方法指引模态框 -->
    <div
      v-if="showRegistrationModal"
      class="fixed inset-0 z-50 bg-black/40 backdrop-blur-sm flex items-center justify-center p-4 transition-all"
      @click.self="showRegistrationModal = false"
    >
      <div class="w-full max-w-md bg-white dark:bg-slate-900 rounded-3xl shadow-2xl p-6 border border-slate-200 dark:border-slate-800 flex flex-col text-left animate-in fade-in zoom-in-95 duration-200 max-h-[90vh] overflow-y-auto">
        <div class="flex items-center justify-between pb-3.5 border-b border-slate-200 dark:border-slate-800">
          <div class="flex items-center space-x-2.5">
            <div class="w-8 h-8 rounded-xl bg-amber-50 dark:bg-amber-950/60 border border-amber-200 dark:border-amber-800/80 flex items-center justify-center text-amber-500">
              <Mail class="w-4 h-4" />
            </div>
            <div>
              <h3 class="font-bold text-sm text-slate-900 dark:text-slate-100">{{ t('registrationGuide.title') }}</h3>
              <p class="text-[10px] text-slate-400">{{ t('registrationGuide.subtitle') }}</p>
            </div>
          </div>
          <button @click="showRegistrationModal = false" class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="space-y-4 my-4">
          <!-- 步骤一: 操作说明 -->
          <div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-800 space-y-2.5">
            <div class="flex items-center space-x-1.5 text-xs font-bold text-slate-700 dark:text-slate-200">
              <span class="w-4 h-4 rounded-full bg-amber-500 text-white text-[10px] flex items-center justify-center font-mono">1</span>
              <span>{{ t('registrationGuide.step1Title') }}</span>
            </div>
            <p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
              {{ t('registrationGuide.step1Desc') }}
            </p>
            <!-- 官方魔法邮箱列表 (点击一键复制) -->
            <div class="space-y-1.5 pt-1">
              <div
                v-for="email in ['blackbox@z-library.so', 'blackbox@zlib.se']"
                :key="email"
                @click="copyEmailToClipboard(email)"
                class="flex items-center justify-between px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700/80 hover:border-amber-400 dark:hover:border-amber-500/80 cursor-pointer group transition"
                :title="t('registrationGuide.copyTip')"
              >
                <span class="text-xs font-mono font-semibold text-amber-600 dark:text-amber-400">{{ email }}</span>
                <span class="flex items-center space-x-1 text-[11px] text-slate-400 group-hover:text-amber-600 transition">
                  <Check v-if="copiedEmail === email" class="w-3.5 h-3.5 text-emerald-500" />
                  <Copy v-else class="w-3.5 h-3.5" />
                  <span>{{ copiedEmail === email ? t('registrationGuide.copiedText') : t('registrationGuide.copyTip') }}</span>
                </span>
              </div>
            </div>
          </div>

          <!-- 步骤二: 系统响应效果 -->
          <div class="p-3.5 rounded-2xl bg-teal-50/50 dark:bg-teal-950/20 border border-teal-100 dark:border-teal-900/40 space-y-2">
            <div class="flex items-center space-x-1.5 text-xs font-bold text-teal-700 dark:text-teal-300">
              <span class="w-4 h-4 rounded-full bg-teal-600 text-white text-[10px] flex items-center justify-center font-mono">2</span>
              <span>{{ t('registrationGuide.step2Title') }}</span>
            </div>
            <p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
              {{ t('registrationGuide.step2Desc') }}
            </p>
          </div>

          <!-- 贴心小提示 -->
          <div class="p-3 rounded-xl bg-amber-50/60 dark:bg-amber-950/30 border border-amber-200/60 dark:border-amber-900/40 text-[11px] text-amber-800 dark:text-amber-300/90 leading-relaxed">
            💡 {{ t('registrationGuide.hint') }}
          </div>
        </div>

        <button
          @click="showRegistrationModal = false"
          class="w-full py-2.5 rounded-xl bg-teal-600 hover:bg-teal-500 active:scale-95 text-white text-xs font-semibold shadow-md shadow-teal-600/20 transition shrink-0"
        >
          {{ t('registrationGuide.iSee') }}
        </button>
      </div>
    </div>

    <!-- 弹窗 6: 关于软件模态框 (包含 Logo、副 Logo、两行大号感叹、致谢与防骗提醒) -->
    <div
      v-if="showAboutModal"
      class="fixed inset-0 z-50 bg-black/40 backdrop-blur-sm flex items-center justify-center p-4 transition-all"
      @click.self="showAboutModal = false"
    >
      <div class="w-full max-w-md bg-white dark:bg-slate-900 rounded-3xl shadow-2xl p-6 border border-slate-200 dark:border-slate-800 flex flex-col items-center text-center animate-in fade-in zoom-in-95 duration-200 max-h-[90vh] overflow-y-auto">
        <!-- Logo 展示 (点击跳转到作者 GitHub Repo) -->
        <div
          @click="openExternalURL(GITHUB_REPO_URL)"
          class="w-20 h-20 rounded-3xl bg-amber-50 dark:bg-slate-800/80 p-2.5 border border-amber-200/60 dark:border-slate-700 shadow-md mb-2.5 flex items-center justify-center overflow-hidden cursor-pointer hover:scale-105 active:scale-95 transition"
          title="点击访问 GitHub 仓库: siknet/zlib-GUI"
        >
          <img :src="logoImg" alt="Z-Library Logo" class="w-full h-full object-contain" />
        </div>

        <!-- 副 Logo (点击跳转到 GitHub Repo) -->
        <img
          @click="openExternalURL(GITHUB_REPO_URL)"
          :src="subLogoImg"
          alt="Z-LIB GUI"
          class="h-7 w-auto object-contain mb-2 select-none cursor-pointer hover:opacity-85 active:scale-95 transition"
          title="点击访问 GitHub 仓库: siknet/zlib-GUI"
        />

        <!-- 版本号按钮 (hover: 检查新版本，点击跳转到 GitHub Repo Releases) -->
        <button
          @click="openExternalURL(GITHUB_REPO_URL)"
          class="text-xs px-3 py-0.5 rounded-full bg-teal-50 dark:bg-teal-950/60 hover:bg-teal-100 dark:hover:bg-teal-900/60 text-teal-600 dark:text-teal-400 font-mono font-medium border border-teal-200 dark:border-teal-800/40 mb-4 cursor-pointer transition active:scale-95"
          :title="t('aboutModal.versionBtnTitle')"
        >
          {{ t('aboutModal.version') }}
        </button>

        <!-- 两行大号居中感叹标语 (大3号: text-base sm:text-lg font-extrabold) -->
        <div class="my-1 space-y-0.5">
          <p class="text-base sm:text-lg font-extrabold tracking-wide text-slate-800 dark:text-slate-100">
            {{ t('aboutModal.sloganLine1') }}
          </p>
          <p class="text-base sm:text-lg font-extrabold tracking-wide text-slate-800 dark:text-slate-100">
            {{ t('aboutModal.sloganLine2') }}
          </p>
        </div>

        <!-- 致谢与项目介绍 (分两行，带有可点击的加粗链接) -->
        <div class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed my-3 px-1 text-center space-y-1">
          <p>{{ t('aboutModal.descLine1') }}</p>
          <p>
            <span>{{ t('aboutModal.descLine2Prefix') }}</span>
            <a
              @click.prevent="openExternalURL('https://z-library.sk')"
              href="https://z-library.sk"
              class="font-bold text-teal-600 dark:text-teal-400 hover:underline cursor-pointer"
            >
              Z-lib
            </a>
            <span>{{ t('aboutModal.descLine2Middle') }}</span>
            <a
              @click.prevent="openExternalURL('https://en.wikipedia.org/wiki/Z-Library')"
              href="https://en.wikipedia.org/wiki/Z-Library"
              class="font-bold text-teal-600 dark:text-teal-400 hover:underline cursor-pointer"
            >
              Z-Library
            </a>
            <span>{{ t('aboutModal.descLine2Suffix') }}</span>
          </p>
        </div>

        <!-- 详细信息卡片 -->
        <div class="w-full text-left space-y-2.5 p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-800 text-[11px] text-slate-500 dark:text-slate-400 mb-4">
          <!-- 底层核心: heartleo/zlib 加粗加链接 -->
          <div class="flex items-center space-x-1.5">
            <span class="text-slate-600 dark:text-slate-300">
              {{ t('aboutModal.corePrefix') }}
              <a
                @click.prevent="openExternalURL('https://github.com/heartleo/zlib')"
                href="https://github.com/heartleo/zlib"
                class="font-bold text-teal-600 dark:text-teal-400 hover:underline cursor-pointer"
              >
                heartleo/zlib
              </a>
              {{ t('aboutModal.coreSuffix') }}
            </span>
          </div>
          <div class="flex items-center space-x-1.5">
            <span class="font-medium text-slate-600 dark:text-slate-300">{{ t('aboutModal.techStack') }}</span>
          </div>
          <div class="flex items-center space-x-1.5">
            <span class="font-medium text-slate-600 dark:text-slate-300">{{ t('aboutModal.license') }}</span>
          </div>
          <!-- 声明 -->
          <div class="pt-2 text-[10px] text-slate-400 border-t border-slate-200 dark:border-slate-700 leading-normal">
            {{ t('aboutModal.disclaimer') }}
          </div>
          <!-- 镜像站防私自敛财提醒 (加粗显眼) -->
          <div class="text-[10px] font-bold text-rose-500 dark:text-rose-400 leading-normal">
            {{ t('aboutModal.donationWarning') }}
          </div>
        </div>

        <button
          @click="showAboutModal = false"
          class="w-full py-2.5 rounded-xl bg-teal-600 hover:bg-teal-500 active:scale-95 text-white text-xs font-semibold shadow-md shadow-teal-600/20 transition shrink-0"
        >
          {{ t('common.close') }}
        </button>
      </div>
    </div>
  </div>
</template>
