// Reproducible k6 load test suite for Mathua's Phase 0/Phase 1 scaling baseline.
//
// Usage (against a local or staging server started with MATHUA_LOADTEST=1):
//   k6 run -e BASE_URL=http://127.0.0.1:8080 scripts/loadtest/k6_mathua.js
//
// Never run against production without explicit approval and a dedicated test target.

import http from 'k6/http'
import { check, sleep } from 'k6'
import { Rate, Trend } from 'k6/metrics'

const k6Env = globalThis.__ENV || {}
const BASE_URL = (k6Env.BASE_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '')

const errorRate = new Rate('mathua_error_rate')
const graphLatency = new Trend('mathua_graph_latency_ms')
const studyLatency = new Trend('mathua_study_answer_latency_ms')

export const options = {
  stages: [
    { duration: '30s', target: Number(k6Env.STAGE1_VUS || 100) },
    { duration: '1m', target: Number(k6Env.STAGE2_VUS || 500) },
    { duration: '1m', target: Number(k6Env.STAGE3_VUS || 2000) },
    { duration: '20s', target: 0 },
  ],
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<250', 'p(99)<500'],
    mathua_graph_latency_ms: ['p(95)<50'],
    mathua_error_rate: ['rate<0.01'],
  },
}

let cachedGraphEtag = ''

function mintGuest() {
  const res = http.post(`${BASE_URL}/api/auth/guest`, JSON.stringify({ name: 'Load Learner' }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { route: 'auth_guest' },
  })
  if (res.status !== 200 && res.status !== 201) {
    errorRate.add(1)
    return null
  }
  const body = res.json()
  return { token: body.token, studentId: body.student_id }
}

export default function () {
  const roll = Math.random()

  // 55% read/navigation mix: /api/graph (ETag), /api/curriculum/domains, /api/reasoning/index
  if (roll < 0.55) {
    const headers = { 'Accept-Encoding': 'gzip' }
    if (cachedGraphEtag) {
      headers['If-None-Match'] = cachedGraphEtag
    }
    const g = http.get(`${BASE_URL}/api/graph`, { headers, tags: { route: 'graph' } })
    graphLatency.add(g.timings.duration)
    const ok = check(g, { 'graph 200 or 304': (r) => r.status === 200 || r.status === 304 })
    if (g.status === 200 && g.headers.Etag) {
      cachedGraphEtag = g.headers.Etag
    }
    errorRate.add(!ok)

    const idx = http.get(`${BASE_URL}/api/reasoning/index`, { tags: { route: 'reasoning_index' } })
    errorRate.add(idx.status !== 200)

    const dom = http.get(`${BASE_URL}/api/curriculum/domains`, { tags: { route: 'curriculum_domains' } })
    errorRate.add(dom.status !== 200)
  } else if (roll < 0.85) {
    // 30% study loop (numeric practice fetch + answer submission)
    const guest = mintGuest()
    if (guest) {
      const authHeaders = {
        Authorization: `Bearer ${guest.token}`,
        'Content-Type': 'application/json',
      }
      const prac = http.get(`${BASE_URL}/api/lessons/arith.add.single/practice?count=1`, {
        headers: authHeaders,
        tags: { route: 'lesson_practice' },
      })
      if (prac.status === 200) {
        const vu = globalThis.__VU ?? 0
        const iter = globalThis.__ITER ?? 0
        const subId = `k6-${vu}-${iter}-${Date.now()}`
        const ans = http.post(
          `${BASE_URL}/api/study/answer`,
          JSON.stringify({
            student_id: guest.studentId,
            concept_id: 'arith.add.single',
            answer: '2',
            elapsed: 3.5,
            submission_id: subId,
          }),
          { headers: authHeaders, tags: { route: 'study_answer' } },
        )
        studyLatency.add(ans.timings.duration)
        errorRate.add(ans.status >= 500)
      } else {
        errorRate.add(1)
      }
    }
  } else if (roll < 0.95) {
    // 10% leaderboard + health
    const lb = http.get(`${BASE_URL}/api/leaderboard?view=weekly&page=1&page_size=25`, {
      tags: { route: 'leaderboard' },
    })
    errorRate.add(lb.status !== 200)
  } else {
    // 5% public config + MCP discovery
    const prm = http.get(`${BASE_URL}/.well-known/oauth-protected-resource/api/mcp`, {
      tags: { route: 'mcp_discovery' },
    })
    errorRate.add(prm.status !== 200)
  }

  sleep(0.5 + Math.random())
}
