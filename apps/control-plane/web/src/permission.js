import router from '@/router'
import store from '@/store'
import { Message } from '@/utils/liquid-feedback'
import NProgress from 'nprogress'
import 'nprogress/nprogress.css'
import { isCurrentSession, logoutStorageKey } from '@/utils/auth'
import getPageTitle from '@/utils/get-page-title'
import i18n from '@/lang'

NProgress.configure({ showSpinner: false })

const publicPaths = ['/login', '/register']
const loginLocation = (redirect) => ({ path: '/login', query: { redirect }, replace: true })
const reloadKey = 'trojan-panel:route-reload'
const importFailure = /^(Failed to fetch dynamically imported module:|error loading dynamically imported module:|Importing a module script failed\.?$)/i
let pendingPath

function clearStaleSession() {
  const session = store.state.account
  if (!session.token || isCurrentSession(session)) return false
  store.dispatch('account/clearSession')
  Message.info(i18n.t('navbar.loggedOutElsewhere'))
  return true
}

function syncOpenTab() {
  if (!clearStaleSession()) return
  const redirect = router.currentRoute.matched.length
    ? router.currentRoute.fullPath
    : window.location.hash.slice(1) || '/'
  router.replace(loginLocation(redirect)).catch(() => {})
}

window.addEventListener('storage', (event) => {
  if (event.key === logoutStorageKey) syncOpenTab()
})
window.addEventListener('pageshow', syncOpenTab)
document.addEventListener('visibilitychange', () => {
  if (!document.hidden) syncOpenTab()
})

function isLoginDestination(route) {
  return route.matched.length > 0 && route.path !== '/404' &&
    !publicPaths.includes(route.path) && route.path !== '/redirect' && !route.path.startsWith('/redirect/')
}

router.beforeEach(async (to, from, next) => {
  // Vue Router 3 restores the previous hash before reporting a failed lazy import.
  pendingPath = to.fullPath
  NProgress.start()
  document.title = getPageTitle(to.meta.title)
  clearStaleSession()
  const { token, logoutVersion, roles } = store.state.account

  if (!token) {
    next(publicPaths.includes(to.path) ? undefined : loginLocation(to.fullPath))
    return
  }
  if (to.path === '/login') {
    next({ path: '/' })
    return
  }

  const session = { token, logoutVersion }
  if (roles.length === 0) {
    const abandonStaleNavigation = () => {
      if (clearStaleSession()) next(loginLocation(to.fullPath))
      else next(false)
    }
    try {
      const info = await store.dispatch('account/getAccountInfo')
      if (!info || !isCurrentSession(session)) return abandonStaleNavigation()
      const accessRoutes = await store.dispatch('permission/generateRoutes', info.roles)
      if (!isCurrentSession(session)) return abandonStaleNavigation()
      accessRoutes.forEach((route) => router.addRoute(route))
    } catch (error) {
      if (!isCurrentSession(session)) return abandonStaleNavigation()
      await store.dispatch('account/resetToken')
      Message.error(error.message || i18n.t('confirm.authFail'))
      next(loginLocation(to.fullPath))
      return
    }
  }

  const destination = to.redirectedFrom || to.fullPath
  if (from.path === '/login' && !isLoginDestination(router.resolve(destination).route)) {
    next({ path: '/', replace: true })
  } else if (roles.length === 0) {
    next({ path: destination, replace: true })
  } else {
    next()
  }
})

router.afterEach(() => {
  pendingPath = null
  NProgress.done()
  try {
    sessionStorage.removeItem(reloadKey)
  } catch {
    // Automatic retries are disabled when storage is unavailable.
  }
})

router.onError((error) => {
  NProgress.done()
  if (pendingPath && error.name === 'TypeError' && importFailure.test(error.message)) {
    try {
      // Allow one reload per tab until a navigation succeeds.
      if (!sessionStorage.getItem(reloadKey)) {
        sessionStorage.setItem(reloadKey, '1')
        window.history.replaceState(window.history.state, '', '#' + pendingPath)
        window.location.reload()
        return
      }
    } catch (reloadError) {
      console.error(reloadError)
    }
  }
  console.error(error)
})
