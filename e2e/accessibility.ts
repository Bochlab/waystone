import { expect, type Page } from '@playwright/test'
import axe from 'axe-core'

export async function audit(page: Page, step: string) {
  if (!await page.evaluate(() => 'axe' in window)) await page.evaluate(axe.source)
  const result = await page.evaluate(async () => {
    await document.fonts.ready
    const { violations } = await (window as Window & { axe: typeof axe }).axe.run({
      runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'],
      resultTypes: ['violations'],
    })
    return violations.flatMap(rule => rule.nodes.map(n => [rule.id, n.target, n.failureSummary]))
  })
  expect.soft(result, step).toEqual([])
  await checkReflow(page, step)
}

export async function checkReflow(page: Page, step: string) {
  const overflow = await page.evaluate(() => [document.documentElement, ...document.querySelectorAll('dialog[open]')]
    .map(el => el.scrollWidth - el.clientWidth))
  expect.soft(Math.max(...overflow), step + ' horizontal overflow').toBeLessThanOrEqual(1)
}

// axe skips gradient backgrounds. Check text and control edges against every
// corner of the rendered palette, including its lightest possible panel color.
export async function contrast(page: Page, name: string) {
  const colors = await page.evaluate(() => {
    const root = document.documentElement
    const style = getComputedStyle(root)
    const panels = root.dataset.theme === 'materia'
      ? ['mako-win-tl', 'mako-win-tr', 'mako-win-bl', 'mako-win-br']
      : ['panel', 'control']
    const keys = [...panels, 'ink', 'muted', 'danger', 'accent', 'gold', 'border', 'on-primary', 'primary']
    return { panels, values: Object.fromEntries(keys.map(key => [key, style.getPropertyValue('--' + key).trim()])) }
  })
  const { Color, getContrast } = axe.commons.color
  const color = (key: string) => {
    const value = new Color()
    value.parseString(colors.values[key])
    return value
  }
  const check = (bg: string, fg: string, minimum = 4.5) => {
    expect.soft(getContrast(color(bg), color(fg)), name + ' ' + fg + ' on ' + bg).toBeGreaterThanOrEqual(minimum)
  }
  check('primary', 'on-primary')
  for (const bg of colors.panels) {
    for (const key of ['ink', 'muted', 'danger', 'accent', 'gold']) check(bg, key)
    check(bg, 'border', 3)
  }
}
