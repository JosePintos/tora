// focusIsFree tells whether moving focus is safe after a request: it is still
// inside `within`, or nowhere. If you moved on to another field while waiting,
// taking focus away would lose what you type next.
export function focusIsFree(within: Element | null): boolean {
  const active = document.activeElement
  return !active || active === document.body || (within?.contains(active) ?? false)
}
