import type { ConceptProgress, CourseTopic } from '../../lib/api'
import { countsAsMastered, masteryState } from '../../lib/progress'

export interface StudyBriefGraphNode {
  id: string
  label: string
  prerequisites: string[]
}

export interface StudyBriefInput {
  courseTitle: string
  courseCode?: string
  institution?: string
  examDate?: string
  dailyMinutes?: number
  topics: CourseTopic[]
  progress: Record<string, ConceptProgress>
  graph: StudyBriefGraphNode[]
}

// buildCourseStudyBrief formats the learner's active course map and current
// mastery gaps into a compact, self-contained study prompt they can paste into
// ChatGPT, Claude or another tutor.
export function buildCourseStudyBrief(input: StudyBriefInput): string {
  const activeTopics = input.topics.filter((t) => t.status !== 'rejected')
  const mappedTopics = activeTopics.filter((t) => Boolean(t.concept_id))
  const unplacedTopics = activeTopics.filter((t) => !t.concept_id)

  const graphById = new Map(input.graph.map((node) => [node.id, node]))
  const uniqueConceptIds = Array.from(new Set(mappedTopics.map((t) => t.concept_id as string)))

  const masteredCount = uniqueConceptIds.filter((id) => countsAsMastered(input.progress[id])).length
  const dueReviewIds = uniqueConceptIds.filter((id) => masteryState(input.progress[id]) === 'decaying')
  const unmasteredTopics = mappedTopics.filter((t) => !countsAsMastered(input.progress[t.concept_id as string]))

  const courseConceptSet = new Set(uniqueConceptIds)
  const missingPrereqLabels: string[] = []
  const seenPrereqs = new Set<string>()
  for (const topic of unmasteredTopics) {
    const node = graphById.get(topic.concept_id as string)
    if (!node) continue
    for (const prereqId of node.prerequisites) {
      if (seenPrereqs.has(prereqId) || courseConceptSet.has(prereqId)) continue
      if (countsAsMastered(input.progress[prereqId])) continue
      seenPrereqs.add(prereqId)
      const prereqNode = graphById.get(prereqId)
      missingPrereqLabels.push(prereqNode?.label || prereqId)
    }
  }

  const headerParts = [input.courseCode, input.courseTitle].filter(Boolean)
  const heading = headerParts.length > 0 ? headerParts.join(' · ') : 'Mathematics course'

  const lines: string[] = [
    `I am studying ${heading}${input.institution ? ` (${input.institution})` : ''} on Mathua.`,
  ]

  const metaParts: string[] = []
  if (input.examDate) metaParts.push(`Exam date: ${input.examDate}`)
  if (input.dailyMinutes && input.dailyMinutes > 0) metaParts.push(`Daily study budget: ${input.dailyMinutes} minutes`)
  metaParts.push(`Progress: ${masteredCount} of ${uniqueConceptIds.length} mapped concepts mastered`)
  if (dueReviewIds.length > 0) metaParts.push(`${dueReviewIds.length} due for review`)
  lines.push(metaParts.join('. ') + '.')

  if (missingPrereqLabels.length > 0) {
    lines.push('')
    lines.push('Missing prerequisite concepts to shore up first:')
    for (const label of missingPrereqLabels.slice(0, 12)) {
      lines.push(`- ${label}`)
    }
  }

  if (unmasteredTopics.length > 0) {
    lines.push('')
    lines.push('Course topics I still need to master:')
    for (const topic of unmasteredTopics.slice(0, 25)) {
      const label = topic.concept_label || topic.name
      const unitSuffix = topic.parent ? ` (${topic.parent})` : ''
      lines.push(`- ${label}${unitSuffix}`)
    }
    if (unmasteredTopics.length > 25) {
      lines.push(`- ...and ${unmasteredTopics.length - 25} more topics`)
    }
  }

  if (dueReviewIds.length > 0) {
    lines.push('')
    lines.push('Topics due for spaced review:')
    for (const id of dueReviewIds.slice(0, 10)) {
      lines.push(`- ${graphById.get(id)?.label || id}`)
    }
  }

  if (unplacedTopics.length > 0) {
    lines.push('')
    lines.push('Additional syllabus items not yet matched to a concept:')
    for (const topic of unplacedTopics.slice(0, 10)) {
      lines.push(`- ${topic.name}`)
    }
  }

  lines.push('')
  lines.push('Help me study in prerequisite order. Start with the first missing prerequisite or unmastered topic, explain the core idea concisely and give me one practice problem to check my understanding before moving on.')

  return lines.join('\n')
}
