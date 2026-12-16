import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import AssistantDock, {
	ASSISTANT_CONSENT_KEY,
	ASSISTANT_CONSENT_VERSION,
	ASSISTANT_EXPANDED_KEY,
} from '../components/AssistantDock'

const getConfigMock = vi.fn()
const askAssistantMock = vi.fn()
let mockedModelSelection: { connection: { id: string; label: string; default_model: string } | null; model: string } = {
	connection: null,
	model: '',
}

vi.mock('../lib/api', () => ({
	getConfig: (...a: unknown[]) => getConfigMock(...a),
	askAssistant: (...a: unknown[]) => askAssistantMock(...a),
}))

vi.mock('../components/ai/AIModelButton', async () => {
	const React = await import('react')
	return {
		default: ({
			taskKey,
			onChanged,
		}: {
			taskKey: string
			onChanged?: (state: typeof mockedModelSelection) => void
		}) => {
			React.useEffect(() => {
				onChanged?.(mockedModelSelection)
			}, [onChanged])
			if (!mockedModelSelection.connection) return null
			return (
				<button type="button" data-testid="assistant-model-button" data-task-key={taskKey}>
					{mockedModelSelection.connection.label} · {mockedModelSelection.model}
				</button>
			)
		},
	}
})

vi.mock('next/link', () => ({
	default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
		<a href={href} {...rest}>
			{children}
		</a>
	),
}))

// next/dynamic would load the real KaTeX chunk asynchronously, which this test
// is not about. The stub records that the dock routed mathematics to the math
// component instead of printing the delimiters as text.
vi.mock('next/dynamic', () => ({
	default: () => ({ tex, display }: { tex: string; display: boolean }) => (
		<span data-testid="math" data-display={String(display)}>
			{tex}
		</span>
	),
}))

// The icon wrapper renders animated SVG through @animateicons/react, which is
// not what this test is about. A plain span keeps the assertions about copy and
// links, so a change to the icon set does not fail a behaviour test.
vi.mock('../components/icons', () => ({
	ArrowUp: () => <span aria-hidden="true">up</span>,
	Bell: () => <span aria-hidden="true">bell</span>,
	Close: () => <span aria-hidden="true">close</span>,
	Copy: () => <span aria-hidden="true">copy</span>,
	CopyCheck: () => <span aria-hidden="true">copied</span>,
	Expand: () => <span aria-hidden="true">expand</span>,
	MessagesSquare: () => <span aria-hidden="true">chat</span>,
	RotateCcw: () => <span aria-hidden="true">reset</span>,
	Shrink: () => <span aria-hidden="true">shrink</span>,
}))

function openPanel() {
	fireEvent.click(screen.getByRole('button', { name: 'Open assistant' }))
}

beforeEach(() => {
	getConfigMock.mockReset()
	askAssistantMock.mockReset()
	mockedModelSelection = { connection: null, model: '' }
	// These tests are about what the panel does, not about the notice that comes
	// before it. Seeding the acceptance keeps that step out of their way, and the
	// consent block below removes the seed to test the step itself.
	window.localStorage.clear()
	window.localStorage.setItem(ASSISTANT_CONSENT_KEY, ASSISTANT_CONSENT_VERSION)
})

describe('AssistantDock', () => {
	it('offers the button when the server says AI is off', async () => {
		getConfigMock.mockResolvedValue({ ai_enabled: false })
		render(<AssistantDock />)

		const trigger = await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		expect(trigger).toBeInTheDocument()
		expect(await screen.findByText(/assistant is unavailable right now/i)).toBeInTheDocument()
		// The panel still routes a visitor somewhere useful, without a provider.
		expect(screen.getByRole('link', { name: 'Start learning' })).toHaveAttribute('href', '/learn')
		// And it does not offer an input that cannot answer.
		expect(screen.queryByLabelText('Your question')).toBeNull()
	})

	it('still offers the button when the config read fails', async () => {
		getConfigMock.mockRejectedValue(new Error('offline'))
		render(<AssistantDock />)

		expect(await screen.findByRole('button', { name: 'Open assistant' })).toBeInTheDocument()
		openPanel()

		expect(await screen.findByText(/assistant is unavailable right now/i)).toBeInTheDocument()
	})

	it('answers, replays history and renders the reply as text', async () => {
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		askAssistantMock.mockResolvedValue({
			reply: '<b>not markup</b> Learn',
			segments: [
				{ text: '<b>not markup</b> ' },
				{ link: { id: 'learn', label: 'Learn', href: '/learn' } },
			],
		})
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		const input = await screen.findByLabelText('Your question')
		fireEvent.change(input, { target: { value: 'Where do I start?' } })
		fireEvent.click(screen.getByRole('button', { name: 'Send' }))

		expect(await screen.findByText('<b>not markup</b>')).toBeInTheDocument()
		expect(screen.queryByText('not markup', { selector: 'b' })).toBeNull()
		// The label is printed once, as the link itself: no chip repeats it under
		// the sentence, which is what made a reply read "start here: Calculus"
		// and then show a Calculus box.
		expect(screen.getAllByText('Learn')).toHaveLength(1)
		expect(screen.getByRole('link', { name: 'Learn' })).toHaveAttribute('href', '/learn')
		expect(askAssistantMock).toHaveBeenCalledWith({ message: 'Where do I start?', history: [] })
	})

	it('renders mathematics instead of printing its delimiters', async () => {
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		// The exact shape a live reply used for "explain how to find a derivative".
		const reply = String.raw`Apply the limit definition \(f'(x)=\lim_{h\to0}\frac{f(x+h)-f(x)}{h}\).`
		askAssistantMock.mockResolvedValue({ reply, segments: [{ text: reply }] })
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		fireEvent.change(await screen.findByLabelText('Your question'), {
			target: { value: 'how do i find a derivative' },
		})
		fireEvent.click(screen.getByRole('button', { name: 'Send' }))

		const math = await screen.findByTestId('math')
		expect(math).toHaveTextContent(String.raw`f'(x)=\lim_{h\to0}\frac{f(x+h)-f(x)}{h}`)
		expect(math).toHaveAttribute('data-display', 'false')
		// The delimiter itself must not survive as visible text.
		expect(screen.queryByText(String.raw`\(`)).toBeNull()
		expect(screen.getByText(/Apply the limit definition/)).toBeInTheDocument()
	})

	it('sends earlier turns as history', async () => {
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		askAssistantMock.mockResolvedValue({ reply: 'Yes.', segments: [] })
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		const input = await screen.findByLabelText('Your question')
		fireEvent.change(input, { target: { value: 'What is Mathua?' } })
		fireEvent.click(screen.getByRole('button', { name: 'Send' }))
		await screen.findByText('Yes.')

		fireEvent.change(input, { target: { value: 'And where do I start?' } })
		fireEvent.click(screen.getByRole('button', { name: 'Send' }))

		await waitFor(() => expect(askAssistantMock).toHaveBeenCalledTimes(2))
		expect(askAssistantMock.mock.calls[1][0]).toEqual({
			message: 'And where do I start?',
			history: [
				{ role: 'user', content: 'What is Mathua?' },
				{ role: 'assistant', content: 'Yes.' },
			],
		})
	})

	it('names a spent quota differently from an outage', async () => {
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		askAssistantMock.mockRejectedValue(new Error('429 Too Many Requests'))
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		fireEvent.change(await screen.findByLabelText('Your question'), { target: { value: 'hi' } })
		fireEvent.click(screen.getByRole('button', { name: 'Send' }))

		expect(await screen.findByText(/today’s limit/i)).toBeInTheDocument()
	})

	it('switches to personal math assistant mode and shows attribution when a BYOK model is connected', async () => {
		mockedModelSelection = {
			connection: { id: 'aic_1', label: 'DeepSeek', default_model: 'deepseek-chat' },
			model: 'deepseek-chat',
		}
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		askAssistantMock.mockResolvedValue({
			reply: 'By parts uses $\\int u\\,dv = uv - \\int v\\,du$.',
			segments: [{ text: 'By parts uses $\\int u\\,dv = uv - \\int v\\,du$.' }],
			provider_id: 'deepseek',
			provider_name: 'DeepSeek',
			model_id: 'deepseek-chat',
			using_user_model: true,
		})
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		const modelBtn = await screen.findByTestId('assistant-model-button')
		expect(modelBtn).toHaveAttribute('data-task-key', 'assistant')
		expect(screen.getByText(/Connected to DeepSeek · deepseek-chat/i)).toBeInTheDocument()
		expect(screen.getByPlaceholderText(/Ask your AI assistant anything about math/i)).toBeInTheDocument()

		fireEvent.click(screen.getByRole('button', { name: 'Walk through integration by parts' }))
		expect(await screen.findByText(/By parts uses/i)).toBeInTheDocument()
		expect(screen.getAllByText('DeepSeek · deepseek-chat').length).toBeGreaterThanOrEqual(2)
	})

	it('expands and collapses for larger screens, persists preference and supports clearing turns', async () => {
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		askAssistantMock.mockResolvedValue({ reply: 'Expanded reply.', segments: [] })
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		const dialog = screen.getByRole('dialog', { name: 'Mathua assistant' })
		expect(dialog).toHaveAttribute('data-expanded', 'false')

		fireEvent.click(screen.getByRole('button', { name: 'Expand assistant' }))
		expect(dialog).toHaveAttribute('data-expanded', 'true')
		expect(window.localStorage.getItem(ASSISTANT_EXPANDED_KEY)).toBe('1')
		expect(screen.getByRole('button', { name: 'Collapse assistant' })).toBeInTheDocument()

		const input = screen.getByLabelText('Your question')
		fireEvent.change(input, { target: { value: 'Show proof' } })
		fireEvent.keyDown(input, { key: 'Enter', shiftKey: false })
		expect(await screen.findByText('Expanded reply.')).toBeInTheDocument()

		fireEvent.click(screen.getByRole('button', { name: 'New conversation' }))
		expect(screen.queryByText('Expanded reply.')).toBeNull()

		fireEvent.click(screen.getByRole('button', { name: 'Collapse assistant' }))
		expect(dialog).toHaveAttribute('data-expanded', 'false')
		expect(window.localStorage.getItem(ASSISTANT_EXPANDED_KEY)).toBe('0')
	})
})

// What a visitor types here is the only thing Mathua sends to another company,
// so the panel has to say so before it offers an input. The state that matters
// is the one before the first message: no acceptance, no form.
describe('AssistantDock consent', () => {
	beforeEach(() => {
		window.localStorage.clear()
	})

	it('asks before the first message and has no input until accepted', async () => {
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		expect(await screen.findByText(/before you send a message/i)).toBeInTheDocument()
		expect(screen.queryByLabelText('Your question')).toBeNull()

		const start = screen.getByRole('button', { name: 'Start' })
		expect(start).toBeDisabled()
		fireEvent.click(start)
		expect(screen.queryByLabelText('Your question')).toBeNull()

		fireEvent.click(screen.getByRole('checkbox', { name: /13 or older/i }))
		expect(start).toBeEnabled()
		fireEvent.click(start)

		expect(await screen.findByLabelText('Your question')).toBeInTheDocument()
		expect(window.localStorage.getItem(ASSISTANT_CONSENT_KEY)).toBe(ASSISTANT_CONSENT_VERSION)
	})

	it('does not ask again once accepted', async () => {
		window.localStorage.setItem(ASSISTANT_CONSENT_KEY, ASSISTANT_CONSENT_VERSION)
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		expect(await screen.findByLabelText('Your question')).toBeInTheDocument()
		expect(screen.queryByText(/before you send a message/i)).toBeNull()
	})

	it('asks again when the notice changes', async () => {
		// An old acceptance covers old wording. A changed version must re-ask, which
		// is the whole reason the stored value is a version and not a boolean.
		window.localStorage.setItem(ASSISTANT_CONSENT_KEY, 'v0')
		getConfigMock.mockResolvedValue({ ai_enabled: true })
		render(<AssistantDock />)

		await screen.findByRole('button', { name: 'Open assistant' })
		openPanel()

		expect(await screen.findByText(/before you send a message/i)).toBeInTheDocument()
		expect(screen.queryByLabelText('Your question')).toBeNull()
	})
})
