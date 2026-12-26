import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { FormEvent } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { Button } from './Button'

describe('Button', () => {
  it('sends the form it is in only when its type is submit', async () => {
    const user = userEvent.setup()
    const onSubmit = vi.fn((event: FormEvent) => event.preventDefault())
    render(
      <form onSubmit={onSubmit}>
        <Button>Other</Button>
        <Button type="submit">Send</Button>
      </form>,
    )

    await user.click(screen.getByRole('button', { name: 'Other' }))
    expect(onSubmit).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Send' }))
    expect(onSubmit).toHaveBeenCalledTimes(1)
  })

  it('shows the key hint, but keeps it out of the name that is read out', () => {
    render(
      <Button keyHint="Control+Enter Meta+Enter" keyHintText="Ctrl+Enter">
        Add card
      </Button>,
    )

    const button = screen.getByRole('button', { name: 'Add card' })
    expect(button).toHaveTextContent('Ctrl+Enter')
    expect(button).toHaveAttribute('aria-keyshortcuts', 'Control+Enter Meta+Enter')
  })
})
