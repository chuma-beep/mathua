import { describe, expect, it, vi } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { useState } from 'react'
import ProofOrderInput from '../components/proof/ProofOrderInput'
import type { ProofStep } from '../lib/api'

const steps: ProofStep[] = [
  { id: 'a', statement: 'first statement' },
  { id: 'b', statement: 'second statement' },
  { id: 'c', statement: 'third statement' },
]

function Harness({ onChange, disabled }: { onChange: (order: string[]) => void; disabled?: boolean }) {
  const [order, setOrder] = useState(['a', 'b', 'c'])
  return (
    <>
      <ProofOrderInput
        steps={steps}
        order={order}
        disabled={disabled}
        onChange={(next) => {
          setOrder(next)
          onChange(next)
        }}
      />
      <output data-testid="order">{order.join(',')}</output>
    </>
  )
}

describe('ProofOrderInput', () => {
  it('reorders with the buttons and announces where the step landed', async () => {
    const onChange = vi.fn()
    render(<Harness onChange={onChange} />)

    expect(screen.getByTestId('order').textContent).toBe('a,b,c')
    expect((screen.getByRole('button', { name: /Move step 1 up/ }) as HTMLButtonElement).disabled).toBe(true)
    expect((screen.getByRole('button', { name: /Move step 3 down/ }) as HTMLButtonElement).disabled).toBe(true)

    fireEvent.click(screen.getByRole('button', { name: /Move step 2 up: second statement/ }))

    expect(screen.getByTestId('order').textContent).toBe('b,a,c')
    expect(onChange).toHaveBeenCalledWith(['b', 'a', 'c'])
    expect(screen.getByText('Moved "second statement" to position 1 of 3.')).toBeTruthy()

    // The pressed Up button is now disabled at the top boundary. Focus must
    // stay on the moved statement's Down button instead of falling to body.
    await waitFor(() =>
      expect(document.activeElement).toBe(
        screen.getByRole('button', { name: /Move step 1 down: second statement/ }),
      ),
    )
  })

  // The grader scores selection as well as order and the public payload does not
  // say which statement is the distractor, so leaving one out has to be possible
  // and reversible from the same control.
  it('sets a statement aside and includes it again', async () => {
    const onChange = vi.fn()
    render(<Harness onChange={onChange} />)

    fireEvent.click(screen.getByRole('button', { name: /Set aside step 3: third statement/ }))

    expect(screen.getByTestId('order').textContent).toBe('a,b')
    expect(onChange).toHaveBeenLastCalledWith(['a', 'b'])
    expect(screen.getByText('Set aside "third statement". It will not be submitted.')).toBeTruthy()
    expect(screen.queryByRole('button', { name: /Move step 3/ })).toBeNull()
    await waitFor(() =>
      expect(document.activeElement).toBe(
        screen.getByRole('button', { name: /Include statement: third statement/ }),
      ),
    )

    fireEvent.click(screen.getByRole('button', { name: /Include statement: third statement/ }))

    expect(screen.getByTestId('order').textContent).toBe('a,b,c')
    expect(onChange).toHaveBeenLastCalledWith(['a', 'b', 'c'])
    await waitFor(() =>
      expect(document.activeElement).toBe(
        screen.getByRole('button', { name: /Set aside step 3: third statement/ }),
      ),
    )
  })

  it('offers no drag-only path and disables every control while busy', () => {
    const { container } = render(<Harness onChange={() => {}} disabled />)

    expect(container.querySelector('[draggable="true"]')).toBeNull()
    for (const button of screen.getAllByRole('button')) {
      expect((button as HTMLButtonElement).disabled).toBe(true)
    }
  })
})
