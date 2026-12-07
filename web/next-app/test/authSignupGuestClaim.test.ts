import { beforeEach, describe, expect, it, vi } from 'vitest'
import { login, signup } from '../lib/api'

const fetchMock = vi.fn()

beforeEach(() => {
  localStorage.clear()
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})

describe('login and signup guest-token safety', () => {
  it('does not clear a stored guest token when login returns 401', async () => {
    localStorage.setItem('mathua_guest_id', 'guest_abc')
    localStorage.setItem('mathua_guest_token', 'gtok_live')
    fetchMock.mockResolvedValue(new Response(JSON.stringify({ error: 'invalid' }), { status: 401 }))

    await expect(login('tester', 'wrong-pass')).rejects.toThrow('Invalid credentials')
    expect(localStorage.getItem('mathua_guest_token')).toBe('gtok_live')
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  it('omits student_id on signup when no guest bearer token is present', async () => {
    localStorage.setItem('mathua_guest_id', 'guest_orphaned')
    fetchMock.mockResolvedValue(
      new Response(
        JSON.stringify({ token: 'jwt_new', student_id: 'stu_1', name: 'Test', diagnostic_completed: false }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    )

    await signup('Test', 'tester1234', 'StrongPass1!', 't@example.com', 'guest_orphaned')
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    const body = JSON.parse(String(init.body)) as { student_id: string }
    expect(body.student_id).toBe('')
  })

  it('includes student_id on signup when the guest bearer token is present', async () => {
    localStorage.setItem('mathua_guest_id', 'guest_valid')
    localStorage.setItem('mathua_guest_token', 'gtok_live')
    fetchMock.mockResolvedValue(
      new Response(
        JSON.stringify({ token: 'jwt_new', student_id: 'guest_valid', name: 'Test', diagnostic_completed: false }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    )

    await signup('Test', 'tester1234', 'StrongPass1!', 't@example.com', 'guest_valid')
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    const body = JSON.parse(String(init.body)) as { student_id: string }
    expect(body.student_id).toBe('guest_valid')
  })
})
