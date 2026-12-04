import { test, expect } from './fixtures'

const EXERCISES = [
  {
    id: 'reason.proof.first',
    kind: 'proof_order',
    title: 'First exercise',
    concept_id: 'dsa.search.binary',
    concept_label: 'Binary search and ordered-search invariants',
    domain: 'data_structures_algorithms',
    kp_ordinal: 2,
    kp_label: 'The bound invariant',
    prompt: 'Order the first proof.',
    origin: { source_title: 'A source', note: 'Original wording.' },
    steps: [{ id: 'a', text: 'First statement' }, { id: 'b', text: 'Second statement' }],
  },
  {
    id: 'reason.proof.second',
    kind: 'proof_order',
    title: 'Second exercise',
    concept_id: 'dsa.sorting.merge',
    concept_label: 'Merge sort: merging, stability and recurrence',
    domain: 'data_structures_algorithms',
    kp_ordinal: 1,
    kp_label: 'The merge step',
    prompt: 'Order the second proof.',
    origin: { source_title: 'A source', note: 'Original wording.' },
    steps: [{ id: 'a', text: 'First statement' }, { id: 'b', text: 'Second statement' }],
  },
]

test.use({ viewport: { width: 390, height: 844 } })

test('reasoning lab puts the detail first on a phone and moves focus to it', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('mathua_token', 'test-token')
    localStorage.setItem('mathua_user', JSON.stringify({
      student_id: 's1',
      name: 'Ada',
      username: 'ada',
      concepts_mastered: 0,
      current_streak: 0,
      level: 'Novice',
      role: 'student',
    }))
  })
  await page.route('**/api/reasoning/exercises**', (route) => route.fulfill({ json: { exercises: EXERCISES, domain_counts: { data_structures_algorithms: 2 }, is_sampler: false } }))
  let submitted: { attempt_key?: string; submission?: { kind?: string; order?: string[] } } | null = null
  await page.route('**/api/reasoning/attempts**', (route) => {
    if (route.request().method() === 'POST') {
      submitted = route.request().postDataJSON()
      return route.fulfill({
        json: {
          attempt_id: 1,
          exercise_id: 'reason.proof.second',
          kind: 'proof_order',
          concept_id: 'dsa.sorting.merge',
          correct: true,
          score: 100,
          feedback: 'This is a valid proof.',
          created_at: '2026-11-27T00:00:00Z',
        },
      })
    }
    return route.fulfill({ json: { attempts: [], summary: [], by_exercise: {} } })
  })

  await page.goto('/reasoning')
  const article = page.locator('article')
  await expect(article).toBeVisible({ timeout: 20_000 })
  const list = page.getByRole('region', { name: 'Exercises' })
  const articleBox = await article.boundingBox()
  const listBox = await list.boundingBox()
  expect(articleBox).not.toBeNull()
  expect(listBox).not.toBeNull()
  expect(articleBox!.y).toBeLessThan(listBox!.y)

  await page.getByText('Second exercise').click()
  await expect(page.getByRole('heading', { name: 'Second exercise' })).toBeFocused()
  await expect(page.getByText('KP 1: The merge step')).toBeVisible()

  const link = page.getByRole('link', { name: /Open .* in Learn/ })
  const linkBox = await link.boundingBox()
  expect(linkBox).not.toBeNull()
  expect(linkBox!.height).toBeGreaterThanOrEqual(44)

  await page.getByRole('button', { name: /Move step 2 up/ }).click()
  await page.getByRole('button', { name: 'Submit answer' }).click()
  await expect(
    page.getByRole('status').filter({ hasText: 'This is a valid proof.' }),
  ).toBeVisible()
  expect(submitted).not.toBeNull()
  expect(submitted!.attempt_key).toBeTruthy()
  expect(submitted!.submission?.kind).toBe('proof_order')
  expect(submitted!.submission?.order).toHaveLength(2)
})

test('reasoning lab shows the Free sampler and filters a concept deep link', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('mathua_token', 'test-token')
    localStorage.setItem('mathua_user', JSON.stringify({
      student_id: 's1',
      name: 'Ada',
      username: 'ada',
      concepts_mastered: 0,
      current_streak: 0,
      level: 'Novice',
      role: 'student',
    }))
  })
  await page.route('**/api/reasoning/exercises**', (route) =>
    route.fulfill({
      json: {
        exercises: [EXERCISES[1]],
        domain_counts: { data_structures_algorithms: 1 },
        is_sampler: true,
        locked_total: 147,
      },
    }),
  )
  await page.route('**/api/reasoning/attempts**', (route) =>
    route.fulfill({ json: { attempts: [], summary: [], by_exercise: {} } }),
  )

  await page.goto('/reasoning?concept=dsa.sorting.merge')
  await expect(page.getByText(/147 more across 8 domains/)).toBeVisible({ timeout: 20_000 })
  await expect(page.getByText('Showing exercises for Merge sort')).toBeVisible()
  await page.getByRole('button', { name: 'Show all' }).click()
  await expect(page.getByText('Showing exercises for Merge sort')).toHaveCount(0)
})
