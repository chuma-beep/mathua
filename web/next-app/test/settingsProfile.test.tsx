import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const pushMock = vi.fn()
const getSettingsMock = vi.fn()
const updateSettingsMock = vi.fn()
const updateProfileNameMock = vi.fn()
const changePasswordMock = vi.fn()
const uploadAvatarMock = vi.fn()
const deleteAvatarMock = vi.fn()
const getIdentitiesMock = vi.fn()
const deleteIdentityMock = vi.fn()
const createLinkTokenMock = vi.fn()
const requestEmailVerificationMock = vi.fn()
const startOAuthLoginMock = vi.fn()
const getNotificationPreferencesMock = vi.fn()
const updateNotificationPreferencesMock = vi.fn()
const listPushDevicesMock = vi.fn()
const getBillingStatusMock = vi.fn()
const cancelSubscriptionMock = vi.fn()
const getBillingPortalMock = vi.fn()

let mockUser: { student_id: string; name: string; username: string } | null = {
  student_id: 's1',
  name: 'Ada',
  username: 'ada',
}
const setUserInfoMock = vi.fn((info: typeof mockUser) => {
  mockUser = info
})

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: pushMock }),
}))

vi.mock('../lib/api', () => ({
  getSettings: (...a: unknown[]) => getSettingsMock(...a),
  updateSettings: (...a: unknown[]) => updateSettingsMock(...a),
  getNotificationPreferences: (...a: unknown[]) => getNotificationPreferencesMock(...a),
  updateNotificationPreferences: (...a: unknown[]) => updateNotificationPreferencesMock(...a),
  listPushDevices: (...a: unknown[]) => listPushDevicesMock(...a),
  revokePushDevice: () => Promise.resolve(),
  updateProfileName: (...a: unknown[]) => updateProfileNameMock(...a),
  changePassword: (...a: unknown[]) => changePasswordMock(...a),
  getIdentities: (...a: unknown[]) => getIdentitiesMock(...a),
  getBillingStatus: (...a: unknown[]) => getBillingStatusMock(...a),
  cancelSubscription: (...a: unknown[]) => cancelSubscriptionMock(...a),
  getBillingPortal: (...a: unknown[]) => getBillingPortalMock(...a),
  deleteIdentity: (...a: unknown[]) => deleteIdentityMock(...a),
  createLinkToken: (...a: unknown[]) => createLinkTokenMock(...a),
  requestEmailVerification: (...a: unknown[]) => requestEmailVerificationMock(...a),
  uploadAvatar: (...a: unknown[]) => uploadAvatarMock(...a),
  deleteAvatar: (...a: unknown[]) => deleteAvatarMock(...a),
  getConfig: () => Promise.resolve({ providers: ['google', 'github'] }),
  startOAuthLogin: (...a: unknown[]) => startOAuthLoginMock(...a),
  OAUTH_LABELS: { google: 'Google', github: 'GitHub', facebook: 'Facebook', microsoft: 'Microsoft', apple: 'Apple' },
  avatarImageUrl: () => 'https://x/avatar',
  enableShare: vi.fn(),
  disableShare: vi.fn(),
  getScores: () => Promise.resolve({ daily_xp_goal: 10 }),
  getDestinations: () => Promise.resolve([]),
  getEstimate: () => Promise.reject(new Error('offline')),
  savePlan: vi.fn(),
  getCurrentPlan: () => Promise.resolve({ plan: null }),
  getMe: () => Promise.resolve({ student_id: 's1', name: 'A', has_password: true }),
  deleteAccount: vi.fn(),
  listPersonalTokens: () => Promise.resolve([]),
  createPersonalToken: vi.fn(),
  revokePersonalToken: vi.fn(),
  getMcpEndpointUrl: () => 'https://mathua.com/api/mcp',
  getErrorMessage: (err: unknown) => (err instanceof Error ? err.message : 'Request failed'),
}))

vi.mock('../lib/auth', () => ({
  isLoggedIn: () => true,
  getUserInfo: () => mockUser,
  getGuestId: () => '',
  setUserInfo: (info: typeof mockUser) => setUserInfoMock(info),
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <div data-testid="footer-stub" /> }))

import SettingsPage from '../app/settings/page'
import { DICEBEAR_STYLES } from '../lib/dicebear'

const defaultNotificationPrefs = {
  student_id: 's1',
  email_enabled: false,
  in_app_enabled: true,
  reviews_enabled: true,
  study_enabled: false,
  milestones_enabled: true,
  inactivity_enabled: false,
  preferred_time_min: 1080,
  study_days: '',
  study_time_min: 1080,
  timezone: 'UTC',
  quiet_start_min: 1320,
  quiet_end_min: 420,
  paused_until: null,
  created_at: '2026-11-01T00:00:00Z',
  updated_at: '2026-11-01T00:00:00Z',
}

describe('Settings Profile section', () => {
  beforeEach(() => {
    mockUser = { student_id: 's1', name: 'Ada', username: 'ada' }
    getSettingsMock.mockReset().mockResolvedValue({})
    getIdentitiesMock.mockReset().mockResolvedValue([])
    deleteIdentityMock.mockReset().mockResolvedValue(undefined)
    createLinkTokenMock.mockReset().mockResolvedValue('linktok')
    requestEmailVerificationMock.mockReset().mockResolvedValue(undefined)
    startOAuthLoginMock.mockClear()
    updateSettingsMock.mockReset().mockResolvedValue(undefined)
    updateProfileNameMock.mockReset().mockImplementation(async (name: string) => ({ student_id: 's1', name }))
    changePasswordMock.mockReset().mockResolvedValue(undefined)
    uploadAvatarMock.mockReset().mockResolvedValue(undefined)
    deleteAvatarMock.mockReset().mockResolvedValue(undefined)
    getNotificationPreferencesMock.mockReset().mockResolvedValue(defaultNotificationPrefs)
    updateNotificationPreferencesMock.mockReset().mockImplementation(async (prefs: typeof defaultNotificationPrefs) => prefs)
    listPushDevicesMock.mockReset().mockResolvedValue([])
    getBillingStatusMock.mockReset().mockResolvedValue({
      configured: false,
      checkout_available: false,
      prices_approved: false,
      provider: 'manual',
      plan: 'free',
      status: 'free',
      source: 'default',
      message: 'Billing is not open yet. No payment can be taken from this page.',
    })
    setUserInfoMock.mockClear()
    cancelSubscriptionMock.mockReset().mockResolvedValue({
      ok: true,
      message: 'Cancellation scheduled. Access continues until the paid period ends.',
    })
    getBillingPortalMock.mockReset().mockResolvedValue('https://sandbox-customer-portal.paddle.com/session/abc')
  })

  // jsdom lacks implicit form submission: clicking a submit button does not
  // fire submit. Submit the enclosing form directly instead.
  const submitForm = (el: HTMLElement) => {
    const form = el.closest('form')
    if (!form) throw new Error('expected a form ancestor')
    fireEvent.submit(form)
  }


  it('says when push is on with no registered device', async () => {
    getNotificationPreferencesMock.mockResolvedValue({
      ...defaultNotificationPrefs,
      push_enabled: true,
      digest: 'immediate',
    })
    render(<SettingsPage />)
    expect(await screen.findByText(/No device is registered for push/)).toBeTruthy()
  })

  it('reads the plan from the server and offers a comparison', async () => {
    render(<SettingsPage />)
    expect(await screen.findByText('Compare Free and Plus')).toBeTruthy()
    expect(await screen.findByText('Billing is not open yet. No payment can be taken from this page.')).toBeTruthy()
    expect(screen.getByText('Free')).toBeTruthy()
  })

  it('shows the paid-through and cancellation dates for an active Plus plan', async () => {
    getBillingStatusMock.mockResolvedValue({
      configured: true,
      checkout_available: false,
      prices_approved: false,
      provider: 'paddle',
      plan: 'premium',
      status: 'active',
      source: 'paddle',
      current_period_end: '2027-01-15T12:00:00Z',
      cancel_at: '2027-01-01T12:00:00Z',
      message: 'Mathua Plus is active.',
    })
    render(<SettingsPage />)
    expect(await screen.findByText('Mathua Plus')).toBeTruthy()
    expect(await screen.findByText(/January 15, 2027/)).toBeTruthy()
    expect(await screen.findByText(/January 1, 2027/)).toBeTruthy()
    expect(screen.getByText('See what Plus includes')).toBeTruthy()
  })

  // The account deletion rule refuses to delete an account with a live
  // subscription. Without this control the learner was told to cancel first and
  // given no way to do it: the provider portal was not integrated and checkout
  // was dark. The confirm step also names the date access ends, because
  // cancelling sounds like it ends access now.
  it('cancels a Plus plan at the end of the paid period after a confirmation', async () => {
    getBillingStatusMock.mockResolvedValue({
      configured: true,
      checkout_available: false,
      prices_approved: false,
      provider: 'paddle',
      plan: 'premium',
      status: 'active',
      source: 'paddle',
      current_period_end: '2027-01-15T12:00:00Z',
      message: 'Mathua Plus is active. Access continues until the date shown.',
    })
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Cancel subscription' }))
    expect(screen.getByText(/Access continues until January 15, 2027/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Yes, cancel' }))
    expect(await screen.findByText(/Cancellation scheduled/)).toBeTruthy()
    expect(cancelSubscriptionMock).toHaveBeenCalledTimes(1)
  })

  it('does not offer a second cancellation when one is already scheduled', async () => {
    getBillingStatusMock.mockResolvedValue({
      configured: true,
      checkout_available: false,
      prices_approved: false,
      provider: 'paddle',
      plan: 'premium',
      status: 'active',
      source: 'paddle',
      current_period_end: '2027-01-15T12:00:00Z',
      cancel_at: '2027-01-15T12:00:00Z',
      message: 'Mathua Plus is active.',
    })
    render(<SettingsPage />)
    expect(await screen.findByText('Mathua Plus')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Cancel subscription' })).toBeNull()
  })

  it('does not offer cancellation for a Free plan', async () => {
    render(<SettingsPage />)
    expect(await screen.findByText('Compare Free and Plus')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Cancel subscription' })).toBeNull()
  })

  // The card on file belongs to Paddle. Settings links to the portal rather
  // than collecting payment details, and the link only exists once Paddle has
  // a customer record for this account.
  it('opens the Paddle portal from Settings', async () => {
    getBillingStatusMock.mockResolvedValue({
      configured: true,
      checkout_available: true,
      prices_approved: true,
      provider: 'paddle',
      plan: 'premium',
      status: 'active',
      source: 'paddle',
      current_period_end: '2027-01-15T12:00:00Z',
      provider_customer_id: 'ctm_1',
      message: 'Mathua Plus is active.',
    })
    const tab = { opener: null as unknown, location: { href: '' }, close: vi.fn() }
    const openSpy = vi.spyOn(window, 'open').mockReturnValue(tab as unknown as Window)
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Manage payment method and invoices' }))
    await waitFor(() => expect(getBillingPortalMock).toHaveBeenCalledTimes(1))
    await waitFor(() => expect(tab.location.href).toBe('https://sandbox-customer-portal.paddle.com/session/abc'))
    openSpy.mockRestore()
  })

  it('hides the portal link without a Paddle customer record', async () => {
    getBillingStatusMock.mockResolvedValue({
      configured: false,
      checkout_available: false,
      prices_approved: false,
      provider: 'manual',
      plan: 'free',
      status: 'unknown',
      source: '',
      message: 'Billing is not open yet.',
    })
    render(<SettingsPage />)
    expect(await screen.findByText('Compare Free and Plus')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Manage payment method and invoices' })).toBeNull()
  })

  it('prefills the display name and saves it', async () => {
    render(<SettingsPage />)
    const input = await screen.findByLabelText('Display name')
    expect((input as HTMLInputElement).value).toBe('Ada')
    fireEvent.change(input, { target: { value: '  Ada Lovelace  ' } })
    submitForm(screen.getByText('Save profile'))
    await waitFor(() => expect(updateProfileNameMock).toHaveBeenCalledWith('Ada Lovelace', ''))
    expect(setUserInfoMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'Ada Lovelace', username: 'ada' }))
    expect(await screen.findByText('Profile saved.')).toBeInTheDocument()
  })

  it('saves recovery email alongside the name', async () => {
    render(<SettingsPage />)
    fireEvent.change(await screen.findByLabelText('Display name'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText(/Recovery email/, { exact: false }), { target: { value: 'ada@example.com' } })
    submitForm(screen.getByText('Save profile'))
    await waitFor(() => expect(updateProfileNameMock).toHaveBeenCalledWith('Ada', 'ada@example.com'))
  })

  it('surfaces a taken-email rejection instead of the generic error', async () => {
    updateProfileNameMock.mockRejectedValue(Object.assign(new Error('Update profile failed: 409: email already in use'), { status: 409, serverMessage: 'email already in use' }))
    render(<SettingsPage />)
    fireEvent.change(await screen.findByLabelText('Display name'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText(/Recovery email/, { exact: false }), { target: { value: 'taken@example.com' } })
    submitForm(screen.getByText('Save profile'))
    expect(await screen.findByText('email already in use')).toBeInTheDocument()
  })

  it('changes the password with current verification', async () => {
    changePasswordMock.mockReset().mockResolvedValue(undefined)
    render(<SettingsPage />)
    fireEvent.change(await screen.findByLabelText('Current password'), { target: { value: 'Engine!n1' } })
    fireEvent.change(screen.getByLabelText('New password'), { target: { value: 'N3w!passw' } })
    fireEvent.click(screen.getByRole('button', { name: 'Change password' }))
    await waitFor(() => expect(changePasswordMock).toHaveBeenCalledWith('Engine!n1', 'N3w!passw'))
    expect(await screen.findByText('Password changed.')).toBeInTheDocument()
  })

  it('renders one gallery button per curated style', async () => {
    render(<SettingsPage />)
    await screen.findByText('Pick a character')
    for (const style of DICEBEAR_STYLES) {
      expect(screen.getByRole('button', { name: `Pick ${style} character` })).toBeInTheDocument()
    }
  })

  it('Surprise me re-seeds the whole grid to the new character', async () => {
    render(<SettingsPage />)
    await screen.findByText('Pick a character')
    const before = screen.getByRole('button', { name: 'Pick bottts character' }).querySelector('img')!.getAttribute('src')!
    expect(before).toContain('seed=s1')
    fireEvent.click(screen.getByRole('button', { name: /surprise me/i }))
    await screen.findByText(/not saved yet/)
    const after = screen.getByRole('button', { name: 'Pick bottts character' }).querySelector('img')!.getAttribute('src')!
    expect(after).not.toBe(before)
    // Every tile shows the same new character in a different outfit.
    const seed = new URL(after).searchParams.get('seed')!
    expect(seed.length).toBeGreaterThan(0)
    for (const style of ['pixel-art', 'lorelei', 'micah']) {
      const src = screen.getByRole('button', { name: `Pick ${style} character` }).querySelector('img')!.getAttribute('src')!
      expect(new URL(src).searchParams.get('seed')).toBe(seed)
    }
  })

  it('picking an outfit after Surprise keeps the new character', async () => {
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: /surprise me/i }))
    await screen.findByText(/not saved yet/)
    const surpriseSeed = new URL(
      screen.getByRole('button', { name: 'Pick bottts character' }).querySelector('img')!.getAttribute('src')!,
    ).searchParams.get('seed')!
    fireEvent.click(screen.getByRole('button', { name: 'Pick pixel-art character' }))
    fireEvent.click(screen.getByRole('button', { name: 'Save image' }))
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalled())
    expect(updateSettingsMock.mock.calls[0][0].avatar_dicebear).toEqual({ style: 'pixel-art', seed: surpriseSeed })
  })

  it('Surprise me stages a preview without saving, Save image persists it', async () => {
    getSettingsMock.mockResolvedValue({ avatar_preset: 3 })
    render(<SettingsPage />)
    const surprise = await screen.findByRole('button', { name: /surprise me/i })
    // U+1F3B2 as an escape: a literal here would be exactly the emoji this asserts is gone,
    // and the repo's no-emoji guard (test/noEmoji.test.ts) scans test files too.
    expect(surprise.textContent).not.toMatch(/\u{1F3B2}/u)
    expect(surprise.querySelector('svg')).not.toBeNull()
    fireEvent.click(surprise)
    expect(await screen.findByText(/not saved yet/)).toBeInTheDocument()
    expect(updateSettingsMock).not.toHaveBeenCalled()
    const save = screen.getByRole('button', { name: 'Save image' })
    expect(save).toBeEnabled()
    fireEvent.click(save)
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalled())
    const saved = updateSettingsMock.mock.calls[0][0]
    expect(saved.avatar_dicebear.style).toMatch(/^[a-z0-9-]+$/)
    expect(saved.avatar_dicebear.seed.length).toBeGreaterThan(0)
    expect(saved).not.toHaveProperty('avatar_preset')
    expect(await screen.findByText('Image saved.')).toBeInTheDocument()
  })

  it('gallery pick stages without saving until Save image', async () => {
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Pick bottts character' }))
    expect(await screen.findByText(/not saved yet/)).toBeInTheDocument()
    expect(updateSettingsMock).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Save image' }))
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalled())
    expect(updateSettingsMock.mock.calls[0][0].avatar_dicebear.style).toBe('bottts')
  })

  it('Save image is disabled with nothing staged', async () => {
    render(<SettingsPage />)
    await screen.findByText('Pick a character')
    expect(screen.getByRole('button', { name: 'Save image' })).toBeDisabled()
  })

  it('failed save keeps the staged pick and shows an error', async () => {
    updateSettingsMock.mockRejectedValue(new Error('offline'))
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Pick bottts character' }))
    fireEvent.click(screen.getByRole('button', { name: 'Save image' }))
    expect(await screen.findByText(/check your connection/)).toBeInTheDocument()
    expect(screen.getByText(/not saved yet/)).toBeInTheDocument()
  })

  it('rejects oversize uploads client-side without calling the API', async () => {
    render(<SettingsPage />)
    await screen.findByText('Pick a character')
    const input = document.querySelector('input[type="file"]') as HTMLInputElement
    const big = new File([new Uint8Array(600 * 1024)], 'big.png', { type: 'image/png' })
    fireEvent.change(input, { target: { files: [big] } })
    expect(await screen.findByText(/512KB or smaller/)).toBeInTheDocument()
    expect(uploadAvatarMock).not.toHaveBeenCalled()
  })

  it('shows Remove photo only when a custom photo is set', async () => {
    getSettingsMock.mockResolvedValue({ avatar_custom: true })
    render(<SettingsPage />)
    expect(await screen.findByText('Remove photo')).toBeInTheDocument()
  })

  it('lists connected accounts and disconnects', async () => {
    getIdentitiesMock.mockResolvedValue([{ provider: 'github', email: 'ada@example.com' }])
    render(<SettingsPage />)
    expect(await screen.findByText(/GitHub/)).toBeInTheDocument()
    fireEvent.click(screen.getByText('Disconnect'))
    await waitFor(() => expect(deleteIdentityMock).toHaveBeenCalledWith('github'))
  })

  it('connect starts a link-token OAuth dance', async () => {
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Connect GitHub' }))
    await waitFor(() => expect(createLinkTokenMock).toHaveBeenCalled())
    expect(startOAuthLoginMock).toHaveBeenCalledWith('github', { intent: 'link', linkToken: 'linktok' })
  })

  it('prompts email verification for unverified addresses', async () => {
    mockUser = { student_id: 's1', name: 'Ada', username: 'ada', email: 'ada@example.com', email_verified: false } as never
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Verify email' }))
    await waitFor(() => expect(requestEmailVerificationMock).toHaveBeenCalled())
    expect(await screen.findByText(/check your inbox/)).toBeInTheDocument()
  })

  // Leaderboard privacy is a three-way choice, not a switch: the middle option
  // exists so a learner can compete without being named. The default must be the
  // behaviour that predates the setting, and the value has to reach the same
  // settings blob the server reads to anonymise the rows.
  it('offers three leaderboard privacy choices with the name shown by default', async () => {
    render(<SettingsPage />)
    const named = await screen.findByRole('button', { name: 'Show my name' })
    expect(named).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Show as anonymous' })).toHaveAttribute('aria-pressed', 'false')
    expect(screen.getByRole('button', { name: 'Turn off leaderboards' })).not.toHaveAttribute('aria-pressed')
    // The description names what the middle choice looks like on the board and
    // what the last one costs, rather than leaving three labels to guess at.
    expect(screen.getByText(/Anonymous gives you a random name/)).toBeInTheDocument()
    expect(screen.getByText(/removes the leaderboard from navigation/)).toBeInTheDocument()
  })

  it('saves the anonymous choice and keeps the rest of the settings blob', async () => {
    getSettingsMock.mockResolvedValue({ show_timer: true, leaderboard_privacy: 'named' })
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Show as anonymous' }))
    await waitFor(() =>
      expect(updateSettingsMock).toHaveBeenCalledWith({ show_timer: true, leaderboard_privacy: 'anonymous' }),
    )
    expect(screen.getByRole('button', { name: 'Show as anonymous' })).toHaveAttribute('aria-pressed', 'true')
    expect(await screen.findByText('Settings saved.')).toBeInTheDocument()
  })

  it('saves the hidden choice, which the server reads to drop the name and the nav entry', async () => {
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Turn off leaderboards' }))
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalledWith({ leaderboard_privacy: 'hidden' }))
    expect(await screen.findByRole('button', { name: 'Turn on leaderboards' })).toBeInTheDocument()
  })

  it('turns leaderboards back on from the same control', async () => {
    getSettingsMock.mockResolvedValue({ leaderboard_privacy: 'hidden' })
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Turn on leaderboards' }))
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalledWith({ leaderboard_privacy: 'named' }))
    expect(await screen.findByRole('button', { name: 'Show my name' })).toHaveAttribute('aria-pressed', 'true')
  })

  // Optimistic UI is only safe if it can be undone. Unlike the timer switch,
  // this value also removes a navigation destination, so a failed save has to
  // put the previous choice back rather than leave the app claiming a state the
  // server never stored.
  it('saves the in-app notification preference through the Phase 1 API', async () => {
    render(<SettingsPage />)
    const toggle = await screen.findByRole('switch', { name: 'Toggle in-app notifications' })
    fireEvent.click(toggle)
    await waitFor(() =>
      expect(updateNotificationPreferencesMock).toHaveBeenCalledWith(
        expect.objectContaining({ student_id: 's1', in_app_enabled: false }),
      ),
    )
  })

  it('reverts the privacy choice when the save fails', async () => {
    updateSettingsMock.mockRejectedValue(new Error('offline'))
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Turn off leaderboards' }))
    expect(await screen.findByText(/check your connection/)).toBeInTheDocument()
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Show my name' })).toHaveAttribute('aria-pressed', 'true'),
    )
    expect(screen.getByRole('button', { name: 'Turn off leaderboards' })).not.toHaveAttribute('aria-pressed')
  })

  it('organizes settings into eight anchored sections with matching navigation links', async () => {
    const { container } = render(<SettingsPage />)
    await screen.findByLabelText('Display name')

    const expectedIds = [
      'learning',
      'profile',
      'notifications',
      'privacy',
      'connections',
      'account',
      'subscription',
      'danger',
    ]
    for (const id of expectedIds) {
      expect(container.querySelector(`section#${id}`)).toBeInTheDocument()
      expect(container.querySelector(`nav[aria-label="Settings sections"] a[href="#${id}"]`)).toBeInTheDocument()
    }
  })

  it('filters sections with the settings search bar and supports clearing', async () => {
    const { container } = render(<SettingsPage />)
    const searchInput = await screen.findByRole('searchbox', { name: 'Search settings' })

    fireEvent.change(searchInput, { target: { value: 'gemini' } })
    expect(container.querySelector('section#connections')).toBeInTheDocument()
    expect(container.querySelector('section#learning')).not.toBeInTheDocument()
    expect(screen.getByText('Showing 1 of 8 sections.')).toBeInTheDocument()

    fireEvent.change(searchInput, { target: { value: 'nonexistent-setting-xyz' } })
    expect(screen.getByText(/No settings match/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Clear search' }))
    expect(container.querySelector('section#learning')).toBeInTheDocument()
    expect(container.querySelector('section#danger')).toBeInTheDocument()
  })
})
