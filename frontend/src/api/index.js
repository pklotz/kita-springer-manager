import axios from 'axios'
import { ref } from 'vue'
import { showToast } from '../toast'

const api = axios.create({ baseURL: '/api' })

// Auth runs over the HttpOnly session cookie "kita_session" which the browser
// sends automatically (same-origin). JavaScript never sees any credentials.
// Purge the legacy Basic-Auth token that older versions kept in localStorage.
try { localStorage.removeItem('auth_token') } catch { /* ignore */ }

// Reactive login state. Set from /auth/status.authenticated at bootstrap (see
// main.js). App.vue watches this to swap between LoginView and the main UI
// without a page reload — so an expired-session 401 can switch us to the
// login screen instantly.
export const loggedIn = ref(false)

let lastAuthToastAt = 0

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      const url = err.config?.url || ''
      const isAuthCall = url.includes('/auth/')
      if (!isAuthCall) {
        // Session no longer valid — flip reactive auth state so the App
        // swaps to LoginView immediately. No page reload, no setTimeout, so
        // in-flight components don't have time to render error UI.
        const wasLoggedIn = loggedIn.value
        loggedIn.value = false
        if (wasLoggedIn) {
          const now = Date.now()
          if (now - lastAuthToastAt > 3000) {
            lastAuthToastAt = now
            showToast('Sitzung abgelaufen — bitte erneut anmelden.', 'error')
          }
        }
      }
      return Promise.reject(err)
    }
    const msg = err.response?.data?.error || err.message || 'Unbekannter Fehler'
    const method = err.config?.method?.toUpperCase() || ''
    const url = err.config?.url || ''
    showToast(`${method} ${url}: ${msg}`, 'error')
    return Promise.reject(err)
  }
)

export const providersApi = {
  list: () => api.get('/providers').then(r => r.data),
  create: (data) => api.post('/providers', data).then(r => r.data),
  update: (id, data) => api.put(`/providers/${id}`, data).then(r => r.data),
  delete: (id) => api.delete(`/providers/${id}`),
  seedKitas: (id, seed) => api.post(`/providers/${id}/seed-kitas?seed=${seed}`).then(r => r.data),
  importExcel: (id, file, { year, month, kitaId } = {}) => {
    const form = new FormData()
    form.append('file', file)
    if (year)   form.append('year', year)
    if (month)  form.append('month', month)
    if (kitaId) form.append('kita_id', kitaId)
    return api.post(`/providers/${id}/import-excel`, form, {
      headers: { 'Content-Type': 'multipart/form-data' },
    }).then(r => r.data)
  },
}

export const kitasApi = {
  list: () => api.get('/kitas').then(r => r.data),
  get: (id) => api.get(`/kitas/${id}`).then(r => r.data),
  create: (data) => api.post('/kitas', data).then(r => r.data),
  update: (id, data) => api.put(`/kitas/${id}`, data).then(r => r.data),
  delete: (id) => api.delete(`/kitas/${id}`),
  lookupStops: (id) => api.post(`/kitas/${id}/lookup-stops`).then(r => r.data),
}

export const assignmentsApi = {
  list: (from, to) => api.get('/assignments', { params: { from, to } }).then(r => r.data),
  get: (id) => api.get(`/assignments/${id}`).then(r => r.data),
  create: (data) => api.post('/assignments', data).then(r => r.data),
  update: (id, data) => api.put(`/assignments/${id}`, data).then(r => r.data),
  delete: (id) => api.delete(`/assignments/${id}`),
  bulkDelete: (ids) => api.post('/assignments/bulk-delete', { ids }).then(r => r.data),
}

export const recurringApi = {
  list: () => api.get('/recurring').then(r => r.data),
  create: (data) => api.post('/recurring', data).then(r => r.data),
  delete: (id) => api.delete(`/recurring/${id}`),
}

export const closuresApi = {
  list: (params) => api.get('/closures', { params }).then(r => r.data),
  create: (data) => api.post('/closures', data).then(r => r.data),
  createBatch: (data) => api.post('/closures/batch', data).then(r => r.data),
  delete: (id) => api.delete(`/closures/${id}`),
}

export const settingsApi = {
  get: () => api.get('/settings').then(r => r.data),
  update: (data) => api.put('/settings', data).then(r => r.data),
}

export const transitApi = {
  connections: (params) => api.get('/transit/connections', { params }).then(r => r.data),
  stops: (q) => api.get('/transit/stops', { params: { q } }).then(r => r.data),
}

export const authApi = {
  status: () => api.get('/auth/status').then(r => r.data),
  // Server sets the session cookie on successful setup.
  setup: async (password) => {
    const r = await api.post('/auth/setup', { password })
    loggedIn.value = true
    return r.data
  },
  // Server verifies the password and sets the session cookie. On 401 throw a
  // friendly error.
  login: async (password) => {
    try {
      await api.post('/auth/login', { password })
    } catch (e) {
      if (e.response?.status === 401) {
        throw new Error('Falsches Passwort')
      }
      throw e
    }
    loggedIn.value = true
  },
  // Server invalidates all sessions and issues a fresh cookie for this caller.
  changePassword: async (oldPassword, newPassword) => {
    await api.put('/auth/password', {
      old_password: oldPassword,
      new_password: newPassword,
    })
  },
  logout: async () => {
    try { await api.post('/auth/logout') } catch { /* ignore */ }
    loggedIn.value = false
    window.location.replace('/')
  },
  getDownloadToken: () => api.get('/auth/download-token').then(r => r.data.token),
  regenerateDownloadToken: () => api.post('/auth/download-token').then(r => r.data.token),
}

// Blob helpers — needed because <a href> downloads can't carry our
// session cookie (sent automatically). Each helper fetches the file with auth,
// then triggers a client-side download.
async function blobDownload(url, filename, params) {
  const r = await api.get(url, { params, responseType: 'blob' })
  const objUrl = URL.createObjectURL(r.data)
  const a = document.createElement('a')
  a.href = objUrl
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(objUrl)
}

export const downloadsApi = {
  worktimePDF: (month, providerId) =>
    blobDownload('/worktime/export', `Arbeitszeiten_${month}.pdf`,
      providerId ? { month, provider_id: providerId } : { month }),
  calendarICS: () => blobDownload('/calendar.ics', 'kita-einsaetze.ics'),
}

// Full DB backup/restore. Restore wipes the password on the server side;
// caller MUST log out and reload right after (server wipes password and sessions).
export const backupApi = {
  download: () => {
    const today = new Date().toISOString().slice(0, 10)
    return blobDownload('/backup', `kita-springer-${today}.db`)
  },
  restore: async (file) => {
    const fd = new FormData()
    fd.append('file', file)
    await api.post('/restore', fd, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
}
