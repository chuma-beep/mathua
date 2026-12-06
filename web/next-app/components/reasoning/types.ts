export type ReasoningStatusFilter = 'recommended' | 'review' | 'unsolved' | 'solved' | 'all'

export type ReasoningWorkspaceTab = 'practice' | 'tutor' | 'progress'

export type ExerciseProgressStatus = 'new' | 'retry' | 'due' | 'solved'

export const STATUS_FILTER_LABEL: Record<ReasoningStatusFilter, string> = {
  recommended: 'Recommended',
  review: 'Needs review',
  unsolved: 'Unsolved',
  solved: 'Solved',
  all: 'All',
}

export const STATUS_FILTER_SHORT: Record<ReasoningStatusFilter, string> = {
  recommended: 'Rec',
  review: 'Review',
  unsolved: 'Todo',
  solved: 'Done',
  all: 'All',
}
