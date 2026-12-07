import { describe, expect, it, vi, beforeEach } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import AIModelButton from '../components/ai/AIModelButton'
import AIConnectionsSection from '../components/settings/AIConnectionsSection'
import * as api from '../lib/api'
import * as auth from '../lib/auth'

vi.mock('../lib/auth', () => ({
  isLoggedIn: vi.fn(),
}))

vi.mock('../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../lib/api')>()
  return {
    ...actual,
    getAIProviderRegistry: vi.fn(),
    listAIConnections: vi.fn(),
    createAIConnection: vi.fn(),
    updateAIConnection: vi.fn(),
    deleteAIConnection: vi.fn(),
    testAIConnection: vi.fn(),
    discoverAIConnectionModels: vi.fn(),
    updateAIRouting: vi.fn(),
    getAIUsage: vi.fn(),
  }
})

const SAMPLE_REGISTRY: api.AIProviderRegistryResponse = {
  verified_at: '2026-12-07',
  allow_local_endpoints: false,
  tasks: [
    {
      key: 'socratic_tutor',
      label: 'Socratic Tutor',
      description: 'Structured diagnostic and skill map.',
      requires_structured_json: true,
    },
    {
      key: 'course_map_extract',
      label: 'Course Outline Analysis',
      description: 'Extract topics from uploaded syllabi.',
      requires_structured_json: true,
    },
  ],
  providers: [
    {
      id: 'openrouter',
      name: 'OpenRouter',
      priority: 1,
      category: 'aggregator',
      connection_types: ['aggregator_key'],
      default_connection_type: 'aggregator_key',
      wire_format: 'openai',
      regions: [{ id: 'global', label: 'Global', base_url: 'https://openrouter.ai/api/v1' }],
      default_model: 'google/gemini-2.5-flash',
      key_placeholder: 'sk-or-v1-...',
      requires_api_key: true,
      supports_custom_base_url: false,
      supports_browser_local: false,
      supports_discovery: true,
      docs_url: 'https://openrouter.ai/docs',
      billing_note: 'Billed to your OpenRouter credit balance. One key accesses many underlying providers.',
      privacy_note: 'Requests route via OpenRouter to your chosen underlying model.',
      region_notes: 'Available worldwide.',
      curated_models: [
        {
          provider: 'openrouter',
          model_id: 'google/gemini-2.5-flash',
          display_name: 'Gemini 2.5 Flash (OpenRouter)',
          underlying_provider: 'google',
          context_window: 1000000,
          max_output_tokens: 8192,
          input_modalities: ['text', 'image'],
          output_modalities: ['text'],
          supports_tools: true,
          supports_structured_output: true,
          supports_streaming: true,
          supports_reasoning: true,
          supports_vision: true,
          supports_files: false,
          availability_status: 'active',
          verified_at: '2026-12-07',
          source: 'curated_fallback',
        },
      ],
    },
    {
      id: 'deepseek',
      name: 'DeepSeek',
      priority: 1,
      category: 'direct',
      connection_types: ['api_key'],
      default_connection_type: 'api_key',
      wire_format: 'openai',
      regions: [{ id: 'global', label: 'Global', base_url: 'https://api.deepseek.com' }],
      default_model: 'deepseek-chat',
      key_placeholder: 'sk-...',
      requires_api_key: true,
      supports_custom_base_url: false,
      supports_browser_local: false,
      supports_discovery: true,
      docs_url: 'https://api-docs.deepseek.com/',
      billing_note: 'Direct pay-as-you-go DeepSeek API balance. Separate from web chat.',
      privacy_note: 'Requests go directly to DeepSeek API.',
      region_notes: 'Global API access.',
      curated_models: [],
    },
  ],
}

const SAMPLE_CONN_OR: api.AIConnectionView = {
  id: 'aic_or1',
  provider_id: 'openrouter',
  provider_name: 'OpenRouter',
  category: 'aggregator',
  label: 'OpenRouter (Personal)',
  connection_type: 'aggregator_key',
  region: 'global',
  api_format: 'openai',
  execution_mode: 'server',
  default_model: 'google/gemini-2.5-flash',
  key_hint: 'sk-o...9999',
  spending_limit_usd: 10,
  billing_note: 'Billed to your OpenRouter credit balance.',
  privacy_note: 'Routes via OpenRouter.',
  last_test_status: 'ok',
  updated_at: '2026-12-07T10:00:00Z',
}

const SAMPLE_CONN_DS: api.AIConnectionView = {
  id: 'aic_ds1',
  provider_id: 'deepseek',
  provider_name: 'DeepSeek',
  category: 'direct',
  label: 'DeepSeek Direct',
  connection_type: 'api_key',
  region: 'global',
  api_format: 'openai',
  execution_mode: 'server',
  default_model: 'deepseek-chat',
  key_hint: 'sk-d...1111',
  spending_limit_usd: 0,
  billing_note: 'Direct pay-as-you-go DeepSeek API balance.',
  privacy_note: 'Direct to DeepSeek.',
  updated_at: '2026-12-07T10:00:00Z',
}

describe('Global AI Provider Ecosystem UI', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(auth.isLoggedIn).mockReturnValue(true)
    vi.mocked(api.getAIProviderRegistry).mockResolvedValue(SAMPLE_REGISTRY)
    vi.mocked(api.getAIUsage).mockResolvedValue({
      month_start: '2026-12-01T00:00:00Z',
      summary: [
        {
          connection_id: 'aic_or1',
          provider_id: 'openrouter',
          requests: 4,
          prompt_tokens: 1200,
          output_tokens: 600,
          estimated_cost_usd: 0.0025,
        },
      ],
      events: [
        {
          id: 1,
          connection_id: 'aic_or1',
          provider_id: 'openrouter',
          underlying_provider: 'google',
          model_id: 'google/gemini-2.5-flash',
          task_key: 'socratic_tutor',
          prompt_tokens: 300,
          output_tokens: 150,
          estimated_cost_usd: 0.0006,
          currency: 'USD',
          status: 'ok',
          latency_ms: 410,
          created_at: '2026-12-07T10:05:00Z',
        },
      ],
    })
  })

  it('shows Connect AI model button when logged in with zero connections and opens drawer inline', async () => {
    vi.mocked(api.listAIConnections).mockResolvedValue({
      enabled: true,
      connections: [],
      routing: {
        default_connection_id: '',
        default_model: '',
        task_routes: {},
        explicit_fallback_enabled: false,
        fallback_connection_ids: [],
      },
      usage: [],
    })

    render(<AIModelButton taskKey="socratic_tutor" taskLabel="Socratic Tutor" />)

    const btn = await screen.findByRole('button', { name: /Connect AI model/i })
    fireEvent.click(btn)

    expect(await screen.findByRole('dialog', { name: /Connect an AI model provider/i })).toBeTruthy()
    expect(await screen.findByText(/Billed to your OpenRouter credit balance/i)).toBeTruthy()
  })

  it('shows active aggregator pill and lets learner switch model inline', async () => {
    vi.mocked(api.listAIConnections).mockResolvedValue({
      enabled: true,
      connections: [SAMPLE_CONN_OR, SAMPLE_CONN_DS],
      routing: {
        default_connection_id: 'aic_or1',
        default_model: 'google/gemini-2.5-flash',
        task_routes: {},
        explicit_fallback_enabled: false,
        fallback_connection_ids: [],
      },
      usage: [],
    })
    vi.mocked(api.discoverAIConnectionModels).mockResolvedValue({
      provider_id: 'openrouter',
      source: 'live_discovery',
      verified_at: '2026-12-07',
      models: SAMPLE_REGISTRY.providers[0].curated_models,
    })
    vi.mocked(api.updateAIRouting).mockResolvedValue({
      default_connection_id: 'aic_or1',
      default_model: 'google/gemini-2.5-flash',
      task_routes: {
        socratic_tutor: { connection_id: 'aic_ds1', model: 'deepseek-chat' },
      },
      explicit_fallback_enabled: false,
      fallback_connection_ids: [],
    })

    render(<AIModelButton taskKey="socratic_tutor" taskLabel="Socratic Tutor" />)

    const pill = await screen.findByRole('button', { name: /OpenRouter \(Personal\)/i })
    expect(pill.textContent).toContain('Aggregator')
    fireEvent.click(pill)

    const dsChoice = await screen.findByRole('button', { name: /DeepSeek Direct/i })
    fireEvent.click(dsChoice)

    await waitFor(() => {
      expect(api.updateAIRouting).toHaveBeenCalledWith(
        expect.objectContaining({
          task_routes: expect.objectContaining({
            socratic_tutor: { connection_id: 'aic_ds1', model: 'deepseek-chat' },
          }),
        }),
      )
    })
  })

  it('enforces explicit fallback consent in Settings and displays underlying provider attribution', async () => {
    vi.mocked(api.listAIConnections).mockResolvedValue({
      enabled: true,
      connections: [SAMPLE_CONN_OR, SAMPLE_CONN_DS],
      routing: {
        default_connection_id: 'aic_or1',
        default_model: 'google/gemini-2.5-flash',
        task_routes: {},
        explicit_fallback_enabled: false,
        fallback_connection_ids: [],
      },
      usage: [],
    })

    render(<AIConnectionsSection />)

    expect(await screen.findByText('Aggregator API key')).toBeTruthy()
    expect(await screen.findByText('Direct API key')).toBeTruthy()

    // Try enabling fallback without checking consent box
    const enableToggle = screen.getByLabelText(/Allow explicit fallback/i)
    fireEvent.click(enableToggle)
    const saveFallback = screen.getByRole('button', { name: /Save fallback policy/i })
    fireEvent.click(saveFallback)

    expect(await screen.findByRole('alert')).toHaveTextContent(/explicit consent/i)
    expect(api.updateAIRouting).not.toHaveBeenCalled()

    // Expand recent attributed requests and verify underlying_provider is shown
    const usageToggle = screen.getByRole('button', { name: /Recent attributed requests/i })
    fireEvent.click(usageToggle)
    expect(await screen.findByText(/openrouter → google/i)).toBeTruthy()
  })
})
