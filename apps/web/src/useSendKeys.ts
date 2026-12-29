import { useRef, type KeyboardEvent } from 'react'
import { ignoreHeldEnter } from './ignoreHeldEnter'

// Both keys work everywhere. The hint shows the one people expect on the device.
export const SEND_KEYS = 'Control+Enter Meta+Enter'
const isApple = /Mac OS X/.test(navigator.userAgent) // iPhones and iPads say it too
export const SEND_KEYS_TEXT = isApple ? '⌘ Enter' : 'Ctrl+Enter'

// useSendKeys gives a form with text areas its keys: SEND_KEYS send it, and
// Enter alone adds a line. Spread the result on the <form>.
export function useSendKeys() {
  // The field where Enter went down to add a line, until you let go.
  const addingLines = useRef<EventTarget | null>(null)

  // Enter alone adds a line, as in any text area. In a radio button it would send
  // the form, so there it does nothing.
  function handleSendKeys(event: KeyboardEvent<HTMLFormElement>) {
    const inField = event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLInputElement
    if (event.key !== 'Enter' || !inField) return
    if (!(event.ctrlKey || event.metaKey) || event.altKey) {
      if (event.target instanceof HTMLInputElement) event.preventDefault()
      return
    }
    event.preventDefault()
    // While a Japanese keyboard is composing, Enter confirms the word. Safari
    // reports that only with the old key code 229.
    if (event.repeat || event.nativeEvent.isComposing || event.keyCode === 229) return
    // Not our own handler, so the browser still checks for empty fields.
    event.currentTarget.requestSubmit()
  }

  // A held Enter keeps adding lines only in the field where you pressed it. One
  // that pressed a button or sent the form would add them where focus goes next.
  function handleHeldEnter(event: KeyboardEvent<HTMLFormElement>) {
    // Nor can it press a button here that got focus from the one you pressed.
    ignoreHeldEnter(event)
    if (event.key !== 'Enter') return
    if (!event.repeat) {
      addingLines.current = event.ctrlKey || event.metaKey ? null : event.target
    } else if (event.target instanceof HTMLTextAreaElement && event.target !== addingLines.current) {
      event.preventDefault()
    }
  }

  return {
    onKeyDown(event: KeyboardEvent<HTMLFormElement>) {
      handleSendKeys(event)
      handleHeldEnter(event)
    },
    onKeyUp(event: KeyboardEvent<HTMLFormElement>) {
      if (event.key === 'Enter') addingLines.current = null
    },
  }
}
