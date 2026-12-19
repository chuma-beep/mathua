import { test, expect } from './fixtures'
import { answerField, focusAnswerField, typeAnswer } from './helpers/answer'

// Goals diagnostic flow (select → answer → results). /goals redirects to
// /onboard, so this exercises the live diagnostic path end to end.
const PROGRESS = {
  answered: 0,
  estimated_total: 25,
  min_total: 25,
  max_total: 45,
  probe_budget: 45,
  done: false,
}

const PLAN = {
  readiness: 0.62,
  total_tested: 12,
  correct_count: 9,
  weak_areas: { arithmetic: [{ id: 'arith.div.long', label: 'Long division' }] },
  strong_areas: { fractions: ['frac.add.same'] },
  frontier_label: 'Linear equations',
  frontier_idx: 3,
  frontier_conditional: false,
  conditionally_completed: [],
  placement_course_id: 'a1',
  completion_estimates: { 150: '≈5 days', 300: '≈10 days' },
}

test('goals diagnostic: select domain → answer → results', async ({ page }) => {
  await page.route('**/api/scores/**', route =>
    route.fulfill({ json: { lifetime_points: 0, weekly_score: 0, speed_bonus: 0, concepts_mastered: 0, current_streak: 0, level: 'Novice', xp_total: 0, xp_today: 0, daily_xp_goal: 30 } }),
  )
  await page.route('**/api/weaknesses**', route => route.fulfill({ json: { by_domain: {} } }))
  await page.route('**/api/goal/diagnostic', route =>
    route.fulfill({ json: { session_id: 's1', concept_id: 'arith.add.single', concept_name: 'Single-digit addition', question: '2 + 3 = ?', done: false, progress: PROGRESS } }),
  )
  await page.route('**/api/goal/diagnostic/answer', route =>
    route.fulfill({ json: { done: true, correct: true, feedback: 'Correct!', progress: { ...PROGRESS, answered: 1 } } }),
  )
  await page.route('**/api/goal/plan**', route => route.fulfill({ json: PLAN }))

  await page.goto('/goals')
  await expect(page.getByRole('button', { name: /Arithmetic/ }).first()).toBeVisible({ timeout: 20_000 })

  await page.getByRole('button', { name: /Arithmetic/ }).first().click()
  await page.getByRole('button', { name: /Start diagnostic test/ }).click()

  await expect(page.getByText('Before you begin')).toBeVisible({ timeout: 20_000 })
  await expect(page.getByText('Answer from what you know, no searching')).toBeVisible()
  await page.getByRole('button', { name: 'Begin diagnostic →' }).click()

  await expect(page.getByText('2 + 3 = ?')).toBeVisible({ timeout: 20_000 })
  await typeAnswer(page, '5')
  await page.getByRole('button', { name: 'Check Answer' }).first().click()

  await expect(page.getByText("Here's what we found")).toBeVisible({ timeout: 20_000 })
  await expect(page.getByText('Linear equations')).toBeVisible()
})

test('goals diagnostic: retry is not offered again after the retried answer is also wrong', async ({ page }) => {
  await page.route('**/api/scores/**', route =>
    route.fulfill({ json: { lifetime_points: 0, weekly_score: 0, speed_bonus: 0, concepts_mastered: 0, current_streak: 0, level: 'Novice', xp_total: 0, xp_today: 0, daily_xp_goal: 30 } }),
  )
  await page.route('**/api/weaknesses**', route => route.fulfill({ json: { by_domain: {} } }))
  await page.route('**/api/goal/diagnostic', route =>
    route.fulfill({ json: { session_id: 's1', concept_id: 'arith.add.single', concept_name: 'Single-digit addition', question: '2 + 3 = ?', done: false, grading_type: 'numeric', progress: PROGRESS } }),
  )
  const answers = [
    {
      done: false, correct: false, feedback: 'Not quite', concept_id: 'arith.add.double',
      concept_name: 'Two-digit addition', question: '4 + 1 = ?', grading_type: 'numeric',
      retry_available: true, progress: { ...PROGRESS, answered: 1 },
    },
    {
      done: false, correct: false, feedback: 'Still not quite', concept_id: 'arith.add.double',
      concept_name: 'Two-digit addition', question: '4 + 1 = ?', grading_type: 'numeric',
      retry_available: false, progress: { ...PROGRESS, answered: 1 },
    },
  ]
  let answerCalls = 0
  await page.route('**/api/goal/diagnostic/answer', route => {
    const body = answers[Math.min(answerCalls, answers.length - 1)]
    answerCalls += 1
    return route.fulfill({ json: body })
  })
  await page.route('**/api/goal/diagnostic/retry', route =>
    route.fulfill({ json: { done: false, concept_id: 'arith.add.single', concept_name: 'Single-digit addition', question: '2 + 3 = ?', grading_type: 'numeric' } }),
  )

  await page.goto('/goals')
  await expect(page.getByRole('button', { name: /Arithmetic/ }).first()).toBeVisible({ timeout: 20_000 })
  await page.getByRole('button', { name: /Arithmetic/ }).first().click()
  await page.getByRole('button', { name: /Start diagnostic test/ }).click()
  await expect(page.getByText('Before you begin')).toBeVisible({ timeout: 20_000 })
  await page.getByRole('button', { name: 'Begin diagnostic →' }).click()

  await expect(page.getByText('2 + 3 = ?')).toBeVisible({ timeout: 20_000 })
  await typeAnswer(page, '999')
  await page.getByRole('button', { name: 'Check Answer' }).first().click()
  await expect(page.getByText('Not quite')).toBeVisible({ timeout: 20_000 })

  await page.getByRole('button', { name: 'I made a silly mistake, retry' }).click()
  await expect(page.getByText('2 + 3 = ?')).toBeVisible({ timeout: 20_000 })
  await typeAnswer(page, '998')
  await page.getByRole('button', { name: 'Check Answer' }).first().click()
  await expect(page.getByText('Still not quite')).toBeVisible({ timeout: 20_000 })

  await expect(page.getByRole('button', { name: 'I made a silly mistake, retry' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Next →' })).toBeVisible()
})
