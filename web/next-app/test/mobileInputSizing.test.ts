import fs from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'

const ROOT = path.resolve(__dirname, '..')
const SCAN_DIRS = ['app', 'components']
const SHORT_MOBILE_CLASS = /(?:^|\s)(h-[6789]|h-10|min-h-\[(?:2[0-9]|3[0-9]|4[0-2])px\])(?=\s|$)/
const BARE_FLEX1 = /(?:^|\s)flex-1(?=\s|$)/
const MIN_H_44 = /(?:^|\s)(min-h-\[4[4-9]px\]|min-h-\[[5-9]\dpx\]|min-h-11|min-h-12)(?=\s|$)/

function walkTsx(dir: string): string[] {
  const out: string[] = []
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      if (
        entry.name === 'visual-preview'
        || entry.name === 'admin'
        || full.endsWith(path.join('components', 'visual', 'templates'))
      ) {
        continue
      }
      out.push(...walkTsx(full))
    } else if (entry.isFile() && entry.name.endsWith('.tsx')) {
      out.push(full)
    }
  }
  return out
}

function extractTag(text: string, start: number): string {
  let inStr: string | null = null
  let braces = 0
  for (let i = start; i < text.length; i++) {
    const ch = text[i]
    if (inStr) {
      if (ch === '\\' && i + 1 < text.length) {
        i++
        continue
      }
      if (ch === inStr) inStr = null
    } else {
      if (ch === '"' || ch === "'" || ch === '`') inStr = ch
      else if (ch === '{') braces++
      else if (ch === '}') braces = Math.max(0, braces - 1)
      else if (ch === '>' && braces === 0) return text.slice(start, i + 1)
    }
  }
  return text.slice(start, start + 400)
}

describe('mobile input sizing guardrail', () => {
  const files = SCAN_DIRS.flatMap((d) => walkTsx(path.join(ROOT, d)))

  it('scans learner-facing TSX files', () => {
    expect(files.length).toBeGreaterThan(50)
  })

  it('keeps every learner input and select at least 44px tall on mobile without flex-col collapse', () => {
    const offenders: string[] = []
    const tagRe = /<(input|select)\b/g

    for (const file of files) {
      const text = fs.readFileSync(file, 'utf8')
      const rel = path.relative(ROOT, file)
      for (const m of text.matchAll(tagRe)) {
        const start = m.index ?? 0
        const tag = m[1]
        const full = extractTag(text, start)
        if (/type=["'](checkbox|radio|hidden|file|range|color)["']/.test(full)) continue
        if (full.includes('sr-only')) continue
        const clsMatch = full.match(/className=(?:\{`([^`]+)`\}|"([^"]+)"|'([^']+)')/)
        const cls = (clsMatch?.[1] ?? clsMatch?.[2] ?? clsMatch?.[3] ?? '').replace(/\s+/g, ' ').trim()
        if (!cls) continue

        const line = text.slice(0, start).split('\n').length
        const priorContext = text.slice(0, start).split('\n').slice(-12).join('\n')

        if (BARE_FLEX1.test(cls) && priorContext.includes('flex-col') && !MIN_H_44.test(cls)) {
          offenders.push(`${rel}:${line} <${tag}> uses bare flex-1 inside flex-col without min-h-[44px]`)
        }
        const shortMatch = cls.match(SHORT_MOBILE_CLASS)
        if (shortMatch) {
          offenders.push(`${rel}:${line} <${tag}> uses short mobile height class "${shortMatch[1]}"`)
        }
      }
    }

    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('enforces a 16px mobile font-size floor in globals.css to prevent iOS Safari focus auto-zoom', () => {
    const css = fs.readFileSync(path.join(ROOT, 'app', 'globals.css'), 'utf8')
    expect(css).toMatch(/@media\s*\(max-width:\s*767px\)[\s\S]*?font-size:\s*16px\s*!important/)
  })
})
