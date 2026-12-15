import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import CourseMapperShell from '../components/course-mapper/CourseMapperShell'
import ReasoningShell from '../components/reasoning/ReasoningShell'

vi.mock('next/navigation', () => ({
  usePathname: () => '/course-mapper',
  useRouter: () => ({ push: () => {} }),
}))

vi.mock('../hooks/useTheme', () => ({
  useTheme: () => ({ theme: 'light', mounted: true, toggleTheme: vi.fn() }),
}))

vi.mock('../components/ai/AIModelButton', () => ({
  default: () => null,
}))

describe('workspace shells expose the Mathua left sidebar', () => {
  it('opens the left sidebar from CourseMapperShell when the toggle button is clicked', () => {
    const { container } = render(
      <CourseMapperShell
        activeTab="home"
        hasActiveCourse={false}
        hasPlan={false}
        mergePlanProgress={true}
        topicsCount={0}
        onSelectTab={vi.fn()}
      >
        <div>Course body</div>
      </CourseMapperShell>,
    )

    const wrapper = container.querySelector('[data-state]')
    expect(wrapper).toHaveAttribute('data-state', 'collapsed')

    fireEvent.click(screen.getByRole('button', { name: 'Toggle Mathua sidebar' }))
    expect(wrapper).toHaveAttribute('data-state', 'expanded')
    expect(screen.getByRole('link', { name: 'Learn' })).toBeInTheDocument()
  })

  it('opens the left sidebar from ReasoningShell when the toggle button is clicked', () => {
    const { container } = render(
      <ReasoningShell
        activeTab="practice"
        onSelectTab={vi.fn()}
        solvedCount={0}
        totalCount={3}
        isSampler={false}
        lockedTotal={0}
        visibleCount={3}
        loggedIn={true}
        loading={false}
        browserCollapsed={false}
        onToggleBrowserCollapsed={vi.fn()}
        mobileBrowserOpen={false}
        onMobileBrowserOpenChange={vi.fn()}
      >
        <div>Reasoning body</div>
      </ReasoningShell>,
    )

    const wrapper = container.querySelector('[data-state]')
    expect(wrapper).toHaveAttribute('data-state', 'collapsed')

    fireEvent.click(screen.getByRole('button', { name: 'Toggle Mathua sidebar' }))
    expect(wrapper).toHaveAttribute('data-state', 'expanded')
    expect(screen.getByRole('link', { name: 'Courses' })).toBeInTheDocument()
  })
})
