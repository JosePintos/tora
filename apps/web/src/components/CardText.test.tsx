import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { CardText } from './CardText'

// covers: spec 0003 AC-12. The CSS that shows the line breaks needs a real browser.
describe('CardText', () => {
  it.each(['front', 'reading', 'back', 'sentence'] as const)('keeps line breaks and spaces on the %s', (side) => {
    const { container } = render(<CardText side={side} text={'one\n\n  two'} />)

    expect(container.textContent).toBe('one\n\n  two')
  })

  it.each(['front', 'reading', 'back', 'sentence'] as const)('shows HTML on the %s as plain text', (side) => {
    const html = '<img src=x onerror="alert(1)"><b>bold</b>'
    render(<CardText side={side} text={html} />)

    expect(screen.getByText(html)).toBeInTheDocument()
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
  })

  it('marks the front, the reading and the sentence as Japanese, and not the back', () => {
    render(
      <>
        <CardText side="front" text="猫" />
        <CardText side="reading" text="ねこ" />
        <CardText side="back" text="cat" />
        <CardText side="sentence" text="猫がいる。" />
      </>,
    )

    expect(screen.getByText('猫')).toHaveAttribute('lang', 'ja')
    expect(screen.getByText('ねこ')).toHaveAttribute('lang', 'ja')
    expect(screen.getByText('猫がいる。')).toHaveAttribute('lang', 'ja')
    expect(screen.getByText('cat')).not.toHaveAttribute('lang')
  })
})
