import AxeBuilder from '@axe-core/playwright'
import { expect, type Page } from '@playwright/test'

// WCAG 2.2, levels A and AA. Each version only adds rules to the one before.
const WCAG_TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa']

// checkAccessibility runs axe on what the page shows now, in light and in dark.
// A violation doesn't stop the test, so one run lists those of every state.
export async function checkAccessibility(page: Page, state: string) {
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme })
    const { violations } = await new AxeBuilder({ page }).withTags(WCAG_TAGS).analyze()

    const found = violations.flatMap(({ id, help, helpUrl, nodes }) =>
      nodes.map((node) => `${id}: ${help}\n${node.html}\n${node.failureSummary}\n${helpUrl}`),
    )
    expect.soft(found, `accessibility of ${state}, ${colorScheme} mode`).toEqual([])
  }
  await page.emulateMedia({ colorScheme: 'light' })
}
