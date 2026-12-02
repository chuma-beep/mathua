import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Courses',
  description: 'Open your course as a knowledge graph, start the next lesson and follow a plan that respects prerequisites.',
}

export default function CourseMapperLayout({ children }: { children: React.ReactNode }) {
  return children
}
