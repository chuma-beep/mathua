import Link from 'next/link'
import AppShell from '../../../components/app-shell'
import Footer from '../../../components/Footer'
import SectionHeader from '../../../components/SectionHeader'

const STEPS = [
  {
    title: 'Add a course outline',
    body: 'Upload a PDF, DOCX, Markdown or plain text file, import a public HTTPS link (including shared Google Docs or syllabus webpages), paste text from a syllabus or AI chat or pick a file from Cloud / Library when connections are enabled. Your course stays private.',
  },
  {
    title: 'Set a goal, or skip it',
    body: 'An exam date and minutes per day are optional. They shape the plan, but they never block the first lesson.',
  },
  {
    title: 'Open the course graph',
    body: 'The graph is the course. The Now card selects one concept and gives you a single lesson action.',
  },
  {
    title: 'Start, continue or review',
    body: 'The lesson opens inside the course workspace. Use Open full page if you want the standalone lesson view.',
  },
  {
    title: 'Choose another node',
    body: 'Click any node to study that concept. Prerequisites are shown muted by default, so you can fill a gap before moving on. Hide them for a course-only view.',
  },
  {
    title: 'Find your level if you are unsure',
    body: 'The diagnostic places what you already know. It awards no XP or mastery and returns you to the graph.',
  },
  {
    title: 'Use Plan and Progress',
    body: 'The plan shows what is scheduled. Progress shows mastery, retention and what is due. You can show them together or separately.',
  },
]

export default function CourseMapperHelpPage() {
  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 min-w-0">
        <section className="pt-8 min-w-0">
          <SectionHeader label="Course workspace" title="How to use your course" />
          <p className="mt-3 max-w-3xl text-sm text-mathua-muted">
            A course has one job: help you start the next lesson. Everything else is optional.
          </p>
          <ol className="mt-6 grid gap-3 sm:grid-cols-2">
            {STEPS.map((step, index) => (
              <li key={step.title} className="min-w-0 border border-mathua-border bg-mathua-surface p-4">
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Step {index + 1}</p>
                <h2 className="mt-1 text-base text-mathua-primary break-words">{step.title}</h2>
                <p className="mt-1 text-sm text-mathua-muted break-words">{step.body}</p>
              </li>
            ))}
          </ol>

          <div className="mt-6 grid gap-4 lg:grid-cols-2">
            <div className="border border-mathua-border bg-mathua-surface p-4">
              <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">What the buttons mean</h2>
              <dl className="mt-2 space-y-2 text-sm">
                <div><dt className="text-mathua-primary">Now</dt><dd className="text-mathua-muted">The concept the app suggests next. You can ignore it and pick another node.</dd></div>
                <div><dt className="text-mathua-primary">Start lesson</dt><dd className="text-mathua-muted">Open the explanation, example and practice for the selected concept.</dd></div>
                <div><dt className="text-mathua-primary">Continue lesson</dt><dd className="text-mathua-muted">Return to a concept you have already started.</dd></div>
                <div><dt className="text-mathua-primary">Review concept</dt><dd className="text-mathua-muted">Practise a concept that is mastered or due for review.</dd></div>
                <div><dt className="text-mathua-primary">Find my level</dt><dd className="text-mathua-muted">A short diagnostic that places what you already know.</dd></div>
                <div><dt className="text-mathua-primary">Fix syllabus</dt><dd className="text-mathua-muted">Optional corrections to the course title, goal or a topic mapping.</dd></div>
                <div><dt className="text-mathua-primary">Copy study brief</dt><dd className="text-mathua-muted">Copies your unmastered topics, missing prerequisites and exam target as a ready-to-paste prompt for Gemini, Perplexity, DeepSeek, ChatGPT, Claude, NotebookLM or any tutor.</dd></div>
                <div><dt className="text-mathua-primary">Hide or show prerequisites</dt><dd className="text-mathua-muted">Prerequisites are shown muted by default. Hide them for a course-only view; they are context, not extra homework.</dd></div>
                <div><dt className="text-mathua-primary">Not placed</dt><dd className="text-mathua-muted">Lines we could not match to a concept. Choose a suggestion or leave them out.</dd></div>
                <div><dt className="text-mathua-primary">Origin badges</dt><dd className="text-mathua-muted">Every map states how it was built: Read from outline, Read from schedule, Found in text or Nothing found.</dd></div>
                <div><dt className="text-mathua-primary">Found in this section</dt><dd className="text-mathua-muted">Up to three candidate concepts spotted inside an unplaced topic section. Press Accept to apply one without leaving the page.</dd></div>
                <div><dt className="text-mathua-primary">Empty maps</dt><dd className="text-mathua-muted">If a scan has no readable text or no concepts are found, you can still choose Add topics to build the map yourself or Discard to remove it.</dd></div>
                <div><dt className="text-mathua-primary">Socratic Tutor</dt><dd className="text-mathua-muted">First-class workspace tab for step-by-step mathematical coaching tied to your current course and syllabus concepts.</dd></div>
                <div><dt className="text-mathua-primary">AI model button</dt><dd className="text-mathua-muted">Switch or connect your own AI provider, OpenRouter gateway or local runtime directly from the workspace without leaving your course.</dd></div>
                <div><dt className="text-mathua-primary">Audit and clean syllabus with AI</dt><dd className="text-mathua-muted">Optional. Reviews unconfirmed topics to move non-syllabus noise and duplicates to Removed, split compound lines, normalize shorthand and map unplaced lines against verified curriculum candidates. Includes one-click Undo and never alters confirmed topics.</dd></div>
                <div><dt className="text-mathua-primary">Resolve unplaced with AI</dt><dd className="text-mathua-muted">Optional. Runs the same AI normalization, noise detection and shortlist alignment on unplaced lines only. Results appear as Needs check or Outside curriculum so you stay in control.</dd></div>
                <div><dt className="text-mathua-primary">Re-analyze syllabus with AI</dt><dd className="text-mathua-muted">Optional. Re-reads your stored syllabus outline and course metadata using your connected model while keeping already-confirmed topics by default.</dd></div>
                <div><dt className="text-mathua-primary">Ask AI for a match</dt><dd className="text-mathua-muted">Optional. Available on every unplaced topic in both the Topics tab and Overview rail. Can suggest canonical matches, flag non-syllabus noise for removal or note when a topic is outside the current curriculum.</dd></div>
              </dl>
            </div>
            <div className="border border-mathua-border bg-mathua-surface p-4">
              <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">What the app will not do</h2>
              <ul className="mt-2 list-disc space-y-2 pl-5 text-sm text-mathua-muted">
                <li>It does not publish your file or add it to the shared curriculum.</li>
                <li>It does not send your raw file to AI when no model is connected. When AI is enabled, only a compact structural outline or unplaced lines plus a verified candidate shortlist are sent.</li>
                <li>It does not invent a canonical concept. Not placed lines stay out of the course.</li>
                <li>It does not mark a low-confidence suggestion or an AI suggestion as confirmed without you.</li>
                <li>It does not count a suggested topic as covered.</li>
              </ul>
              <div className="mt-4 flex flex-wrap gap-2">
                <Link href="/course-mapper" className="inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue">
                  Back to your course
                </Link>
                <Link href="/docs/connections" className="inline-flex min-h-[44px] items-center border border-mathua-border px-4 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue">
                  Connections guide
                </Link>
              </div>
            </div>
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
