import type { GooglePickerConfig } from './api'

export interface PickedGoogleFile {
  id: string
  name: string
  mimeType: string
}

const GIS_SCRIPT_URL = 'https://accounts.google.com/gsi/client'
const GAPI_SCRIPT_URL = 'https://apis.google.com/js/api.js'
const DRIVE_FILE_SCOPE = 'https://www.googleapis.com/auth/drive.file'
const SYLLABUS_MIME_TYPES = [
  'application/pdf',
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  'application/vnd.google-apps.document',
  'text/markdown',
  'text/plain',
].join(',')

interface GsiTokenResponse {
  access_token?: string
  expires_in?: number | string
  error?: string
  error_description?: string
}

interface GsiTokenClient {
  requestAccessToken: (opts?: { prompt?: string; hint?: string }) => void
}

interface PickerDoc {
  id?: string
  name?: string
  mimeType?: string
}

interface PickerCallbackData {
  action?: string
  docs?: PickerDoc[]
}

interface GooglePickerView {
  setIncludeFolders: (include: boolean) => GooglePickerView
  setSelectFolderEnabled: (enabled: boolean) => GooglePickerView
  setMimeTypes: (mimes: string) => GooglePickerView
}

interface GooglePickerBuilder {
  setTitle: (title: string) => GooglePickerBuilder
  setAppId: (appId: string) => GooglePickerBuilder
  setOAuthToken: (token: string) => GooglePickerBuilder
  setDeveloperKey: (apiKey: string) => GooglePickerBuilder
  setOrigin: (origin: string) => GooglePickerBuilder
  addView: (view: GooglePickerView) => GooglePickerBuilder
  setCallback: (cb: (data: PickerCallbackData) => void) => GooglePickerBuilder
  build: () => { setVisible: (visible: boolean) => void }
}

interface GoogleWindow extends Window {
  gapi?: {
    load: (name: string, opts: { callback: () => void; onerror?: () => void }) => void
  }
  google?: {
    accounts?: {
      oauth2?: {
        initTokenClient: (cfg: {
          client_id: string
          scope: string
          callback: (resp: GsiTokenResponse) => void
          error_callback?: (err: { type?: string; message?: string }) => void
        }) => GsiTokenClient
      }
    }
    picker?: {
      Action: { PICKED: string; CANCEL: string }
      ViewId: { DOCS: string }
      DocsView: new (viewId: string) => GooglePickerView
      PickerBuilder: new () => GooglePickerBuilder
    }
  }
}

const scriptPromises = new Map<string, Promise<void>>()
let pickerLoadedPromise: Promise<void> | null = null
let cachedToken: { clientId: string; token: string; expiresAt: number } | null = null

function loadScript(src: string): Promise<void> {
  if (typeof document === 'undefined') {
    return Promise.reject(new Error('Google Picker requires a browser environment.'))
  }
  const existingPromise = scriptPromises.get(src)
  if (existingPromise) return existingPromise

  const promise = new Promise<void>((resolve, reject) => {
    const existing = document.querySelector<HTMLScriptElement>(`script[src="${src}"]`)
    if (existing) {
      if (existing.dataset.loaded === '1') {
        resolve()
        return
      }
      existing.addEventListener('load', () => resolve(), { once: true })
      existing.addEventListener('error', () => {
        scriptPromises.delete(src)
        reject(new Error('Could not load Google Picker scripts.'))
      }, { once: true })
      return
    }
    const script = document.createElement('script')
    script.src = src
    script.async = true
    script.defer = true
    script.onload = () => {
      script.dataset.loaded = '1'
      resolve()
    }
    script.onerror = () => {
      scriptPromises.delete(src)
      reject(new Error('Could not load Google Picker scripts.'))
    }
    document.head.appendChild(script)
  })

  scriptPromises.set(src, promise)
  return promise
}

async function ensurePickerLibraries(): Promise<GoogleWindow> {
  const win = window as GoogleWindow
  await Promise.all([loadScript(GIS_SCRIPT_URL), loadScript(GAPI_SCRIPT_URL)])
  if (!win.gapi || !win.google?.accounts?.oauth2) {
    throw new Error('Google Picker scripts did not initialize.')
  }
  if (!win.google.picker) {
    if (!pickerLoadedPromise) {
      pickerLoadedPromise = new Promise<void>((resolve, reject) => {
        win.gapi?.load('picker', {
          callback: () => resolve(),
          onerror: () => {
            pickerLoadedPromise = null
            reject(new Error('Could not initialize Google Drive Picker.'))
          },
        })
      })
    }
    await pickerLoadedPromise
  }
  if (!win.google?.picker) {
    throw new Error('Google Drive Picker is unavailable in this browser.')
  }
  return win
}

async function requestBrowserPickerToken(
  win: GoogleWindow,
  clientId: string,
  loginHint?: string,
): Promise<string | null> {
  if (cachedToken && cachedToken.clientId === clientId && Date.now() < cachedToken.expiresAt) {
    return cachedToken.token
  }
  return new Promise<string | null>((resolve, reject) => {
    const oauth2 = win.google?.accounts?.oauth2
    if (!oauth2) {
      reject(new Error('Google sign-in client is unavailable.'))
      return
    }
    const tokenClient = oauth2.initTokenClient({
      client_id: clientId,
      scope: DRIVE_FILE_SCOPE,
      callback: (resp) => {
        if (resp.error) {
          if (resp.error === 'access_denied') {
            resolve(null)
            return
          }
          reject(new Error(resp.error_description || 'Could not authorize Google Drive Picker.'))
          return
        }
        if (!resp.access_token) {
          reject(new Error('Google did not return a Picker access token.'))
          return
        }
        const ttlSec = Math.max(120, Number(resp.expires_in) || 3600)
        cachedToken = {
          clientId,
          token: resp.access_token,
          expiresAt: Date.now() + (ttlSec - 60) * 1000,
        }
        resolve(resp.access_token)
      },
      error_callback: (err) => {
        if (err?.type === 'popup_closed') {
          resolve(null)
          return
        }
        if (err?.type === 'popup_failed_to_open') {
          reject(new Error('The Google Drive popup was blocked. Allow popups for this site and try again.'))
          return
        }
        reject(new Error(err?.message || 'Google Drive Picker authorization failed.'))
      },
    })
    tokenClient.requestAccessToken({
      prompt: '',
      ...(loginHint && loginHint.includes('@') ? { hint: loginHint } : {}),
    })
  })
}

/**
 * Opens Google's native Drive Picker dialog under the narrow drive.file scope.
 * Picking a file grants the Google Cloud project (app_id) read access to that
 * specific file, so Mathua's backend can import it without ever sending stored
 * OAuth tokens to the browser.
 */
export async function openGoogleDrivePicker(
  config: GooglePickerConfig,
  loginHint?: string,
): Promise<PickedGoogleFile | null> {
  if (!config.client_id || !config.api_key || !config.app_id) {
    throw new Error('Google Drive Picker is not configured on this server.')
  }
  const win = await ensurePickerLibraries()
  const token = await requestBrowserPickerToken(win, config.client_id, loginHint)
  if (!token) return null

  const pickerApi = win.google?.picker
  if (!pickerApi) {
    throw new Error('Google Drive Picker is unavailable.')
  }

  return new Promise<PickedGoogleFile | null>((resolve) => {
    const view = new pickerApi.DocsView(pickerApi.ViewId.DOCS)
      .setIncludeFolders(true)
      .setSelectFolderEnabled(false)
      .setMimeTypes(SYLLABUS_MIME_TYPES)

    const picker = new pickerApi.PickerBuilder()
      .setTitle('Select a course outline from Google Drive')
      .setAppId(config.app_id)
      .setOAuthToken(token)
      .setDeveloperKey(config.api_key)
      .setOrigin(window.location.origin)
      .addView(view)
      .setCallback((data) => {
        if (data.action === pickerApi.Action.PICKED) {
          const first = data.docs?.[0]
          if (first?.id) {
            resolve({
              id: first.id,
              name: first.name || 'Google Drive file',
              mimeType: first.mimeType || 'application/octet-stream',
            })
            return
          }
          resolve(null)
          return
        }
        if (data.action === pickerApi.Action.CANCEL) {
          resolve(null)
        }
      })
      .build()

    picker.setVisible(true)
  })
}

export function resetGooglePickerCacheForTests(): void {
  cachedToken = null
  pickerLoadedPromise = null
  scriptPromises.clear()
}
