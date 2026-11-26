import { useState } from 'react'
import { describe, expect, it } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import AssumptionInput from '../components/proof/AssumptionInput'

const ASSUMPTIONS = [
  { id: 'a1', statement: 'The map is continuous.' },
  { id: 'a2', statement: 'The map is injective.' },
  { id: 'a3', statement: 'The ball is finite-dimensional.' },
]

function Harness() {
  const [selected, setSelected] = useState<string[]>([])
  return (
    <>
      <AssumptionInput assumptions={ASSUMPTIONS} selected={selected} onChange={setSelected} />
      <output data-testid="selected">{selected.join(',')}</output>
    </>
  )
}

describe('AssumptionInput', () => {
  it('selects and clears assumptions with native checkboxes', () => {
    render(<Harness />)
    const continuous = screen.getByRole('checkbox', { name: /Select assumption: The map is continuous/ }) as HTMLInputElement
    const finite = screen.getByRole('checkbox', { name: /Select assumption: The ball is finite-dimensional/ }) as HTMLInputElement
    expect(continuous.checked).toBe(false)

    fireEvent.click(continuous)
    fireEvent.click(finite)
    expect(continuous.checked).toBe(true)
    expect(finite.checked).toBe(true)
    expect(screen.getByTestId('selected').textContent).toBe('a1,a3')

    fireEvent.click(continuous)
    expect(continuous.checked).toBe(false)
    expect(screen.getByTestId('selected').textContent).toBe('a3')
  })

  it('disables every checkbox when the item is busy', () => {
    render(<AssumptionInput assumptions={ASSUMPTIONS} selected={['a1']} onChange={() => {}} disabled />)
    for (const box of screen.getAllByRole('checkbox')) {
      expect((box as HTMLInputElement).disabled).toBe(true)
    }
  })
})
