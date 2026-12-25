// @ts-expect-error node types are not included in tsconfig.app
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

function readText(relativePath: string): string {
  return readFileSync(new URL(relativePath, import.meta.url), 'utf8')
}

const appButtonCss = readText('../AppButton/ui/AppButton.module.css')
const appTextButtonCss = readText('../AppTextButton/ui/AppTextButton.module.css')
const themeSwitcherCss = readText('../../features/theme/ui/AppThemeSwitcher.module.css')
const sidebarButtonCss = readText('../../entities/SidebarComponents/ui/sidebarButton.module.css')
const sidebarUserCardCss = readText('../../widgets/Sidebar/ui/SidebarUserCard.module.css')
const headerSearchBarCss = readText(
  '../../entities/HeaderComponents/HeaderSearchBar/ui/HeaderSearchBar.module.css',
)
const appDropDownCss = readText('../AppDropDown/ui/AppDropDown.module.css')
const tabSelectorCss = readText('../TabSelector/ui/TabSelector.module.css')
const appTextInputCss = readText('../AppTextInput/ui/AppTextInput.module.css')
const appTextAreaCss = readText('../AppTextArea/ui/AppTextArea.module.css')
const appNumericInputCss = readText('../AppNumericInput/ui/AppNumericInput.module.css')
const loginPageCss = readText('../../pages/LoginPage/ui/LoginPage.module.css')
const pageHeaderCss = readText('../PageHeader/ui/PageHeader.module.css')
const appOverflowTitleCss = readText('../AppOverflowTitle/ui/AppOverflowTitle.module.css')
const indexCss = readText('../../index.css')
const indexHtml = readText('../../../index.html')

function escapeSelector(selector: string): string {
  return selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function ruleBody(css: string, selector: string): string {
  const match = css.match(new RegExp(`${escapeSelector(selector)}\\s*\\{([^}]*)\\}`))
  if (match == null) throw new Error(`Не найдено правило ${selector}`)
  return match[1] ?? ''
}

function expectFocusVisible(css: string, selector: string) {
  const body = ruleBody(css, selector)
  expect(body).toMatch(/outline:\s*2px solid var\(--focus-ring(?:-on-dark)?\)/)
}

describe('focusVisibleContract', () => {
  it('объявляет focus-visible кольца для всех общих контролов', () => {
    expectFocusVisible(appButtonCss, '.root:focus-visible')
    expectFocusVisible(appTextButtonCss, '.root:focus-visible')
    expectFocusVisible(themeSwitcherCss, '.root:focus-visible')
    expectFocusVisible(sidebarButtonCss, '.root:focus-visible')
    expectFocusVisible(sidebarUserCardCss, '.logout:focus-visible')
    expectFocusVisible(headerSearchBarCss, '.root:focus-visible')
    expectFocusVisible(appDropDownCss, '.select:focus-visible')
    expectFocusVisible(tabSelectorCss, '.tab:focus-visible')
    expectFocusVisible(appTextInputCss, '.input:focus-visible')
    expectFocusVisible(appTextInputCss, '.toggle:focus-visible')
    expectFocusVisible(appTextAreaCss, '.area:focus-visible')
    expectFocusVisible(appNumericInputCss, '.input:focus-visible')
    expectFocusVisible(loginPageCss, '.remember input:focus-visible')
  })

  it('не оставляет bare outline: none в owned CSS', () => {
    for (const css of [
      appButtonCss,
      appTextButtonCss,
      themeSwitcherCss,
      sidebarButtonCss,
      sidebarUserCardCss,
      headerSearchBarCss,
      appDropDownCss,
      tabSelectorCss,
      appTextInputCss,
      appTextAreaCss,
      appNumericInputCss,
      loginPageCss,
      pageHeaderCss,
      appOverflowTitleCss,
      indexCss,
    ]) {
      expect(css).not.toMatch(/outline\s*:\s*none/)
    }
  })
})

describe('disabledAndHoverContract', () => {
  it('AppButton приглушается и не реагирует на hover в disabled', () => {
    const disabled = ruleBody(appButtonCss, '.root:disabled')
    expect(disabled).toContain('opacity')
    expect(disabled).toContain('cursor')
    expect(appButtonCss).toContain('.root:hover:not(:disabled)')
    expect(appButtonCss).toContain('.primary:hover:not(:disabled)')
  })

  it('AppTextButton приглушается и подавляет hover, включая danger', () => {
    const disabled = ruleBody(appTextButtonCss, '.root:disabled')
    expect(disabled).toContain('opacity')
    expect(disabled).toContain('filter: none')
    expect(appTextButtonCss).toContain('.root:hover:not(:disabled)')
    expect(appTextButtonCss).toContain('.danger:hover:not(:disabled)')
  })
})

describe('layoutAndSharedInputsContract', () => {
  it('PageHeader допускает перенос и сжатие actions', () => {
    expect(ruleBody(pageHeaderCss, '.titleRow')).toMatch(/flex-wrap:\s*wrap/)
    const heading = ruleBody(pageHeaderCss, '.heading')
    expect(heading).toMatch(/min-width:\s*0/)
    expect(heading).toMatch(/flex:\s*1 1 auto/)
    const actions = ruleBody(pageHeaderCss, '.actions')
    expect(actions).toMatch(/flex-wrap:\s*wrap/)
    expect(actions).toMatch(/min-width:\s*0/)
    expect(actions).toMatch(/max-width:\s*100%/)
  })

  it('AppOverflowTitle не сжимается во flex', () => {
    expect(ruleBody(appOverflowTitleCss, '.root')).toMatch(/flex-shrink:\s*0/)
  })

  it('LoginPage резервирует высоту слота ошибки', () => {
    expect(ruleBody(loginPageCss, '.errorSlot')).toMatch(/min-height:\s*\d+px/)
  })

  it('shared-инпуты показывают invalid-рамку через :has', () => {
    expect(appTextInputCss).toContain(".root:has(.input[aria-invalid='true'])")
    expect(appTextInputCss).toContain('var(--error)')
    expect(appTextAreaCss).toContain(".root:has(.area[aria-invalid='true'])")
    expect(appTextAreaCss).toContain('var(--error)')
    expect(appNumericInputCss).toContain(".root:has(.input[aria-invalid='true'])")
    expect(appNumericInputCss).toContain('var(--error)')
    expect(appDropDownCss).toContain(".selectWrapper:has(.select[aria-invalid='true'])")
    expect(appDropDownCss).toContain('var(--error)')
  })

  it('index.css объявляет токены фокуса, index.html — русский язык', () => {
    expect(indexCss).toContain('--focus-ring:')
    expect(indexCss).toContain('--focus-ring-on-dark:')
    expect(indexHtml).toContain('<html lang="ru">')
  })
})
