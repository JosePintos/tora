import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { focusIsFree } from './focusIsFree'

// covers: spec 0003 AC-14
describe('focusIsFree', () => {
  beforeEach(() => {
    render(
      <>
        <form aria-label="Edit">
          <button type="button">Save</button>
        </form>
        <button type="button">Elsewhere</button>
      </>,
    )
  })

  it('is free when nothing has focus', () => {
    expect(focusIsFree(null)).toBe(true)
  })

  it('is free while focus is still inside the given element', () => {
    screen.getByRole('button', { name: 'Save' }).focus()

    expect(focusIsFree(screen.getByRole('form'))).toBe(true)
  })

  it('is taken once you moved on, or when there is no element to look inside', () => {
    screen.getByRole('button', { name: 'Elsewhere' }).focus()

    expect(focusIsFree(screen.getByRole('form'))).toBe(false)
    expect(focusIsFree(null)).toBe(false)
  })
})
