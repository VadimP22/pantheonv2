// @vitest-environment jsdom

import { act, useEffect, useState } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  GlobalSearchResponseDTO,
  GlobalSearchResultDTO,
} from '../../../shared/generated/dto.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import ProjectPicker from './ProjectPicker.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

vi.mock('../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx', () => ({
  default: ({ name, size }: { name: string; size?: number | string }) => (
    <span data-testid="mc-icon" data-name={name} data-size={String(size)} />
  ),
}))

const searchGlobalMock = vi.mocked(searchGlobal)

const projectResults: GlobalSearchResultDTO[] = [
  {
    id: '42',
    kind: 'project',
    glyph: 'minecraft:chest',
    title: 'Северный аванпост',
    description: 'Поселение у горы',
    badge: 'Высокий',
  },
  {
    id: '7',
    kind: 'project',
    glyph: 'minecraft:emerald',
    title: 'Южный форт',
    description: '',
    badge: 'Низкий',
  },
]

const projectResponse: GlobalSearchResponseDTO = {
  sections: [
    {
      id: 'projects',
      title: 'Проекты',
      results: projectResults,
    },
  ],
}

interface HarnessProps {
  initialValue?: string | null
  valueTitle?: string
  ariaLabel?: string
  optional?: boolean
  disabled?: boolean
  onChangeSpy?: (value: string | null) => void
  onSubmitSpy?: () => void
  onValueSetter?: (setter: (value: string | null) => void) => void
  onTitleSetter?: (setter: (value: string | undefined) => void) => void
}

function ProjectPickerHarness({
  initialValue = null,
  valueTitle,
  ariaLabel,
  optional = false,
  disabled = false,
  onChangeSpy,
  onSubmitSpy,
  onValueSetter,
  onTitleSetter,
}: HarnessProps) {
  const [value, setValue] = useState<string | null>(initialValue)
  const [title, setTitle] = useState<string | undefined>(valueTitle)

  useEffect(() => {
    onValueSetter?.(setValue)
  }, [onValueSetter])

  useEffect(() => {
    onTitleSetter?.(setTitle)
  }, [onTitleSetter])

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        onSubmitSpy?.()
      }}
    >
      <ProjectPicker
        value={value}
        valueTitle={title}
        ariaLabel={ariaLabel}
        onChange={(next) => {
          setValue(next)
          onChangeSpy?.(next)
        }}
        optional={optional}
        disabled={disabled}
      />
      <span data-testid="value">{value === null ? 'null' : value}</span>
    </form>
  )
}

function renderPicker(options: HarnessProps = {}) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <ProjectPickerHarness {...options} />
      </QueryClientProvider>,
    )
  })

  const input = container.querySelector<HTMLInputElement>('input')
  if (input == null) throw new Error('Не найдено поле ProjectPicker')

  mountedRoot = root
  mountedContainer = container

  return { container, input, root }
}

function unmountRendered(root: Root, container: HTMLElement) {
  act(() => {
    root.unmount()
  })
  container.remove()
  if (mountedRoot === root) mountedRoot = undefined
  if (mountedContainer === container) mountedContainer = undefined
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function blurInput(input: HTMLInputElement) {
  act(() => {
    input.focus()
    input.blur()
  })
}

function pressKey(input: HTMLInputElement, key: string, init: KeyboardEventInit = {}) {
  const event = new KeyboardEvent('keydown', {
    key,
    bubbles: true,
    cancelable: true,
    ...init,
  })
  act(() => {
    input.dispatchEvent(event)
  })
  return event
}

function pointerDown(element: HTMLElement) {
  act(() => {
    element.dispatchEvent(new Event('pointerdown', { bubbles: true, cancelable: true }))
  })
}

function getOptions(container: HTMLElement) {
  return Array.from(container.querySelectorAll<HTMLElement>('[role="option"]'))
}

function getValue(container: HTMLElement) {
  return container.querySelector('[data-testid="value"]')?.textContent
}

function getPickerRoot(input: HTMLInputElement) {
  const root = input.parentElement?.parentElement
  if (!(root instanceof HTMLElement)) {
    throw new Error('Не найден корень ProjectPicker')
  }
  return root
}

function getDropdown(container: HTMLElement) {
  const dropdown = container.querySelector<HTMLElement>('[data-placement]')
  if (dropdown == null) {
    throw new Error('Не найден dropdown ProjectPicker')
  }
  return dropdown
}

function mockRect(element: HTMLElement, top: number, bottom: number) {
  element.getBoundingClientRect = () => ({
    x: 0,
    y: top,
    top,
    left: 0,
    bottom,
    right: 300,
    width: 300,
    height: bottom - top,
    toJSON: () => ({}),
  })
}

function setScrollHeight(element: HTMLElement, height: number) {
  Object.defineProperty(element, 'scrollHeight', {
    configurable: true,
    value: height,
  })
}

const originalInnerHeight = window.innerHeight
const originalVisualViewport = window.visualViewport

function setViewportHeight(height: number, visualHeight?: number) {
  Object.defineProperty(window, 'innerHeight', {
    configurable: true,
    value: height,
  })
  if (visualHeight === undefined) {
    Object.defineProperty(window, 'visualViewport', {
      configurable: true,
      value: null,
    })
    return
  }
  Object.defineProperty(window, 'visualViewport', {
    configurable: true,
    value: {
      height: visualHeight,
      offsetTop: 0,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    },
  })
}

function restoreViewport() {
  Object.defineProperty(window, 'innerHeight', {
    configurable: true,
    value: originalInnerHeight,
  })
  if (originalVisualViewport === undefined) {
    Reflect.deleteProperty(window, 'visualViewport')
    return
  }
  Object.defineProperty(window, 'visualViewport', {
    configurable: true,
    value: originalVisualViewport,
  })
}

async function waitForCallCount(count: number) {
  await vi.waitFor(
    () => {
      expect(searchGlobalMock).toHaveBeenCalledTimes(count)
    },
    { timeout: 2000 },
  )
}

async function waitForText(container: HTMLElement, text: string) {
  await vi.waitFor(
    () => {
      expect(container.textContent).toContain(text)
    },
    { timeout: 2000 },
  )
}

async function waitForDebounce() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 260))
  })
}

async function flushAnimationFrame() {
  await act(async () => {
    await new Promise<void>((resolve) => {
      requestAnimationFrame(() => resolve())
    })
  })
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  searchGlobalMock.mockResolvedValue(projectResponse)
})

afterEach(() => {
  if (mountedRoot != null) {
    act(() => {
      mountedRoot?.unmount()
    })
  }
  mountedContainer?.remove()
  mountedRoot = undefined
  mountedContainer = undefined
})

describe('ProjectPicker загрузка подсказок', () => {
  it('не отправляет запрос при пустом и пробельном вводе', async () => {
    const { container, input } = renderPicker({ optional: true })

    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(input.getAttribute('aria-expanded')).toBe('false')

    act(() => {
      setInputValue(input, '   ')
    })

    await waitForDebounce()

    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(input.getAttribute('aria-expanded')).toBe('false')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('отправляет обрезанный запрос с категорией projects только после дебаунса', async () => {
    const { input } = renderPicker()

    act(() => {
      setInputValue(input, '  север  ')
    })

    expect(searchGlobalMock).not.toHaveBeenCalled()

    await waitForCallCount(1)

    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'север',
      categories: ['projects'],
    })
  })

  it('склеивает быстрый ввод в один запрос по итоговому значению', async () => {
    const { input } = renderPicker()

    act(() => {
      setInputValue(input, 'с')
      setInputValue(input, 'се')
      setInputValue(input, 'сев')
    })

    await waitForCallCount(1)

    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'сев',
      categories: ['projects'],
    })
  })

  it('показывает загрузку и не показывает результаты предыдущего запроса', async () => {
    let resolveSecond: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock
      .mockResolvedValueOnce(projectResponse)
      .mockImplementationOnce(
        () =>
          new Promise<GlobalSearchResponseDTO>((resolve) => {
            resolveSecond = resolve
          }),
      )

    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    act(() => {
      setInputValue(input, 'юг')
    })

    expect(container.textContent).toContain('Поиск…')
    expect(container.textContent).not.toContain('Северный аванпост')
    expect(searchGlobalMock).toHaveBeenCalledTimes(1)

    await waitForCallCount(2)
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'юг',
      categories: ['projects'],
    })
    expect(container.textContent).toContain('Поиск…')
    expect(container.textContent).not.toContain('Северный аванпост')

    await act(async () => {
      resolveSecond({ sections: [] })
      await new Promise((resolve) => setTimeout(resolve, 20))
    })

    await waitForText(container, 'Ничего не найдено')
  })

  it('показывает ошибку загрузки и пустой результат', async () => {
    searchGlobalMock.mockRejectedValueOnce(new Error('boom'))
    const failed = renderPicker()

    act(() => {
      setInputValue(failed.input, 'ошибка')
    })

    await waitForText(failed.container, 'Не удалось загрузить список')
    expect(failed.container.querySelector('[role="alert"]')?.textContent).toBe(
      'Не удалось загрузить список',
    )

    unmountRendered(failed.root, failed.container)

    searchGlobalMock.mockResolvedValueOnce({ sections: [] })
    const empty = renderPicker()

    act(() => {
      setInputValue(empty.input, 'пусто')
    })

    await waitForText(empty.container, 'Ничего не найдено')
    expect(empty.container.querySelector('[role="status"]')?.textContent).toBe(
      'Ничего не найдено',
    )
  })
})

describe('ProjectPicker отображение и optional', () => {
  it('показывает иконку, название, описание и бейдж проекта', async () => {
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const options = getOptions(container)
    expect(options).toHaveLength(2)

    const first = options[0]
    expect(first.textContent).toContain('Северный аванпост')
    expect(first.textContent).toContain('Поселение у горы')
    expect(first.textContent).toContain('Высокий')
    const firstIcon = first.querySelector('[data-testid="mc-icon"]')
    expect(firstIcon?.getAttribute('data-name')).toBe('minecraft:chest')
    expect(firstIcon?.getAttribute('data-size')).toBe('16')
    expect((first.children[1] as HTMLElement).children).toHaveLength(2)

    const second = options[1]
    expect(second.textContent).toContain('Южный форт')
    expect(second.textContent).toContain('Низкий')
    const secondIcon = second.querySelector('[data-testid="mc-icon"]')
    expect(secondIcon?.getAttribute('data-name')).toBe('minecraft:emerald')
    expect((second.children[1] as HTMLElement).children).toHaveLength(1)
  })

  it('всегда показывает «Без проекта» первым пунктом при optional в загрузке, ошибке и пустом результате', async () => {
    let resolveSearch: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSearch = resolve
        }),
    )

    const loading = renderPicker({ optional: true })
    act(() => {
      setInputValue(loading.input, 'север')
    })

    expect(getOptions(loading.container)[0]?.textContent).toContain('Без проекта')
    expect(loading.container.textContent).toContain('Поиск…')
    await waitForCallCount(1)
    expect(getOptions(loading.container)[0]?.textContent).toContain('Без проекта')
    expect(loading.container.textContent).toContain('Поиск…')

    await act(async () => {
      resolveSearch({ sections: [] })
      await new Promise((resolve) => setTimeout(resolve, 20))
    })
    await waitForText(loading.container, 'Ничего не найдено')
    expect(getOptions(loading.container)[0]?.textContent).toContain('Без проекта')
    expect(getOptions(loading.container)).toHaveLength(1)

    unmountRendered(loading.root, loading.container)

    searchGlobalMock.mockRejectedValueOnce(new Error('boom'))
    const failed = renderPicker({ optional: true })
    act(() => {
      setInputValue(failed.input, 'ошибка')
    })
    await waitForText(failed.container, 'Не удалось загрузить список')
    expect(getOptions(failed.container)[0]?.textContent).toContain('Без проекта')

    unmountRendered(failed.root, failed.container)

    const filled = renderPicker({ optional: true })
    act(() => {
      setInputValue(filled.input, 'север')
    })
    await waitForText(filled.container, 'Северный аванпост')
    expect(getOptions(filled.container)[0]?.textContent).toContain('Без проекта')
    expect(getOptions(filled.container)[1]?.textContent).toContain('Северный аванпост')
  })

  it('не показывает «Без проекта» при optional=false', async () => {
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    expect(container.textContent).not.toContain('Без проекта')
    expect(getOptions(container)).toHaveLength(2)
  })

  it('показывает нейтральный бейдж для неизвестной метки приоритета', async () => {
    searchGlobalMock.mockResolvedValueOnce({
      sections: [
        {
          id: 'projects',
          title: 'Проекты',
          results: [
            {
              ...projectResults[0],
              badge: 'Срочно',
            },
          ],
        },
      ],
    })
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Срочно')

    expect(getOptions(container)[0]?.textContent).toContain('Срочно')
  })
})

describe('ProjectPicker выбор, blur и внешнее значение', () => {
  it('выбирает проект, сохраняет значение при вводе без выбора и восстанавливает название при blur', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    pointerDown(getOptions(container)[0])

    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue(container)).toBe('42')
    expect(input.value).toBe('Северный аванпост')
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    act(() => {
      setInputValue(input, 'другой текст')
    })
    expect(getValue(container)).toBe('42')

    act(() => {
      setInputValue(input, '')
    })
    expect(getValue(container)).toBe('42')

    blurInput(input)
    expect(input.value).toBe('Северный аванпост')
    expect(getValue(container)).toBe('42')
  })

  it('оставляет поле пустым после blur, если проект не выбран', async () => {
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    blurInput(input)

    expect(input.value).toBe('')
    expect(getValue(container)).toBe('null')
  })

  it('выбор «Без проекта» очищает значение и поле', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ optional: true, onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')
    pointerDown(getOptions(container)[1])
    expect(getValue(container)).toBe('42')

    act(() => {
      setInputValue(input, 'се')
    })
    await waitForCallCount(2)
    await waitForText(container, 'Северный аванпост')

    pointerDown(getOptions(container)[0])

    expect(onChangeSpy).toHaveBeenLastCalledWith(null)
    expect(getValue(container)).toBe('null')
    expect(input.value).toBe('')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('сбрасывает локальные метаданные и черновик при внешнем value=null и чужом id', async () => {
    const onChangeSpy = vi.fn()
    let externalSetValue: ((value: string | null) => void) | null = null
    const initial = renderPicker({
      initialValue: '42',
      onChangeSpy,
      onValueSetter: (setter) => {
        externalSetValue = setter
      },
    })

    expect(initial.input.value).toBe('')

    act(() => {
      setInputValue(initial.input, 'север')
    })
    await waitForText(initial.container, 'Северный аванпост')

    pointerDown(getOptions(initial.container)[1])
    expect(getValue(initial.container)).toBe('7')
    expect(initial.input.value).toBe('Южный форт')

    act(() => {
      externalSetValue?.('99')
    })

    expect(getValue(initial.container)).toBe('99')
    expect(initial.input.value).toBe('')
    expect(initial.container.querySelector('[role="listbox"]')).toBeNull()

    act(() => {
      setInputValue(initial.input, 'север')
    })
    await waitForText(initial.container, 'Северный аванпост')

    act(() => {
      externalSetValue?.(null)
    })

    expect(getValue(initial.container)).toBe('null')
    expect(initial.input.value).toBe('')
    expect(initial.container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('при неизвестном внешнем непустом value показывает пустое поле и позволяет искать', async () => {
    const { container, input } = renderPicker({ initialValue: '42' })

    expect(input.value).toBe('')

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    blurInput(input)

    expect(input.value).toBe('')
    expect(getValue(container)).toBe('42')
  })

  it('показывает valueTitle для внешнего значения и восстанавливает его при blur', async () => {
    const { container, input } = renderPicker({
      initialValue: '42',
      valueTitle: 'Северный аванпост',
    })

    expect(input.value).toBe('Северный аванпост')

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Поселение у горы')

    blurInput(input)

    expect(input.value).toBe('Северный аванпост')
    expect(getValue(container)).toBe('42')
  })

  it('синхронизирует внешние value и valueTitle', async () => {
    let externalSetValue: ((value: string | null) => void) | null = null
    let externalSetTitle: ((value: string | undefined) => void) | null = null
    const { container, input } = renderPicker({
      initialValue: '42',
      valueTitle: 'Северный аванпост',
      onValueSetter: (setter) => {
        externalSetValue = setter
      },
      onTitleSetter: (setter) => {
        externalSetTitle = setter
      },
    })

    expect(input.value).toBe('Северный аванпост')

    act(() => {
      externalSetValue?.('7')
      externalSetTitle?.('Южный форт')
    })

    expect(getValue(container)).toBe('7')
    expect(input.value).toBe('Южный форт')

    act(() => {
      externalSetTitle?.('Новое название')
    })
    expect(input.value).toBe('Новое название')

    act(() => {
      externalSetValue?.(null)
      externalSetTitle?.('')
    })

    expect(getValue(container)).toBe('null')
    expect(input.value).toBe('')
  })

  it('отдаёт приоритет внешнему valueTitle после локального выбора даже при blur', async () => {
    let externalSetTitle: ((value: string | undefined) => void) | null = null
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({
      onChangeSpy,
      onTitleSetter: (setter) => {
        externalSetTitle = setter
      },
    })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')
    pointerDown(getOptions(container)[0])

    expect(getValue(container)).toBe('42')
    expect(input.value).toBe('Северный аванпост')

    act(() => {
      externalSetTitle?.('Обновлённое название')
    })

    expect(input.value).toBe('Обновлённое название')

    act(() => {
      setInputValue(input, 'другой')
    })
    blurInput(input)

    expect(input.value).toBe('Обновлённое название')
    expect(getValue(container)).toBe('42')
  })

  it('не перетирает ввод при изменении valueTitle в открытом списке и восстанавливает новый заголовок', async () => {
    let externalSetTitle: ((value: string | undefined) => void) | null = null
    const { container, input } = renderPicker({
      initialValue: '42',
      valueTitle: 'Северный аванпост',
      onTitleSetter: (setter) => {
        externalSetTitle = setter
      },
    })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Поселение у горы')

    expect(input.value).toBe('север')

    act(() => {
      externalSetTitle?.('Новое название')
    })

    expect(input.value).toBe('север')

    blurInput(input)

    expect(input.value).toBe('Новое название')
    expect(getValue(container)).toBe('42')
  })

  it('выбирает проект по синтетическому click', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    act(() => {
      getOptions(container)[0]?.click()
    })

    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue(container)).toBe('42')
    expect(input.value).toBe('Северный аванпост')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })
})

describe('ProjectPicker клавиатура и закрытие', () => {
  it('выбирает активный проект стрелками и Enter, Escape закрывает список', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ optional: true, onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const options = getOptions(container)
    expect(options[0]?.getAttribute('aria-selected')).toBe('true')
    expect(options[1]?.getAttribute('aria-selected')).toBe('false')
    expect(options[2]?.getAttribute('aria-selected')).toBe('false')

    pressKey(input, 'ArrowUp')
    expect(input.getAttribute('aria-activedescendant')).toBe(options[2]?.id)
    expect(options[2]?.getAttribute('aria-selected')).toBe('false')

    pressKey(input, 'ArrowDown')
    expect(input.getAttribute('aria-activedescendant')).toBe(options[0]?.id)
    pressKey(input, 'ArrowDown')
    expect(input.getAttribute('aria-activedescendant')).toBe(options[1]?.id)
    expect(options[1]?.getAttribute('aria-selected')).toBe('false')

    pressKey(input, 'Enter')

    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue(container)).toBe('42')
    expect(input.value).toBe('Северный аванпост')
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const reopenedOptions = getOptions(container)
    expect(reopenedOptions[0]?.getAttribute('aria-selected')).toBe('false')
    expect(reopenedOptions[1]?.getAttribute('aria-selected')).toBe('true')

    const escapeEvent = pressKey(input, 'Escape')

    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.value).toBe('север')
    expect(getValue(container)).toBe('42')
  })

  it('Enter в открытом списке не отправляет форму, даже без активного пункта', async () => {
    const onSubmitSpy = vi.fn()
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ onSubmitSpy, onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const enterEvent = pressKey(input, 'Enter')

    expect(enterEvent.defaultPrevented).toBe(true)
    expect(onSubmitSpy).not.toHaveBeenCalled()
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()

    pressKey(input, 'ArrowDown')
    pressKey(input, 'Enter')

    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(onSubmitSpy).not.toHaveBeenCalled()
  })

  it('Tab выбирает первый реальный проект, а не «Без проекта»', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ optional: true, onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const tabEvent = pressKey(input, 'Tab')

    expect(tabEvent.defaultPrevented).toBe(true)
    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue(container)).toBe('42')
    expect(input.value).toBe('Северный аванпост')
  })

  it('Tab не перехватывается, если реальных проектов нет', async () => {
    searchGlobalMock.mockResolvedValueOnce({ sections: [] })
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ optional: true, onChangeSpy })

    act(() => {
      setInputValue(input, 'пусто')
    })
    await waitForText(container, 'Ничего не найдено')

    const tabEvent = pressKey(input, 'Tab')

    expect(tabEvent.defaultPrevented).toBe(false)
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(getValue(container)).toBe('null')
  })

  it('Shift+Tab не перехватывается и не выбирает проект', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ optional: true, onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const tabEvent = pressKey(input, 'Tab', { shiftKey: true })

    expect(tabEvent.defaultPrevented).toBe(false)
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(getValue(container)).toBe('null')
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()
  })

  it('выбирает «Без проекта» с клавиатуры', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ optional: true, onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    pressKey(input, 'ArrowDown')
    const options = getOptions(container)
    expect(input.getAttribute('aria-activedescendant')).toBe(options[0]?.id)
    pressKey(input, 'Enter')

    expect(onChangeSpy).toHaveBeenLastCalledWith(null)
    expect(getValue(container)).toBe('null')
    expect(input.value).toBe('')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('закрывает список по pointerdown вне компонента и поддерживает Enter при закрытом списке', async () => {
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()

    act(() => {
      document.body.dispatchEvent(
        new Event('pointerdown', { bubbles: true, cancelable: true }),
      )
    })

    expect(container.querySelector('[role="listbox"]')).toBeNull()

    const enterEvent = pressKey(input, 'Enter')
    expect(enterEvent.defaultPrevented).toBe(false)
  })
})

describe('ProjectPicker доступность и disabled', () => {
  it('связывает доступное имя поля и списка и ARIA-состояния', async () => {
    const { container, input } = renderPicker({ ariaLabel: 'Проект' })

    expect(input.getAttribute('aria-label')).toBe('Проект')

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const listbox = container.querySelector('[role="listbox"]')
    expect(listbox?.getAttribute('aria-label')).toBe('Проект: список вариантов')
    expect(input.getAttribute('aria-expanded')).toBe('true')
    expect(input.getAttribute('aria-controls')).toBe(listbox?.id)
  })

  it('не выставляет aria-expanded=true, пока listbox не отрендерен при optional=false', async () => {
    let resolveSearch: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSearch = resolve
        }),
    )
    const { container, input } = renderPicker({ ariaLabel: 'Проект' })

    act(() => {
      setInputValue(input, 'север')
    })
    expect(container.textContent).toContain('Поиск…')
    await waitForCallCount(1)

    expect(input.getAttribute('aria-expanded')).toBe('false')
    expect(input.getAttribute('aria-controls')).toBeNull()
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    await act(async () => {
      resolveSearch(projectResponse)
      await new Promise((resolve) => setTimeout(resolve, 20))
    })
    await waitForText(container, 'Северный аванпост')

    const listbox = container.querySelector('[role="listbox"]')
    expect(input.getAttribute('aria-expanded')).toBe('true')
    expect(input.getAttribute('aria-controls')).toBe(listbox?.id)
  })

  it('использует fallback-имя списка без ariaLabel', async () => {
    const { container, input } = renderPicker()

    expect(input.hasAttribute('aria-label')).toBe(false)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    expect(
      container.querySelector('[role="listbox"]')?.getAttribute('aria-label'),
    ).toBe('Список проектов')
  })

  it('не открывает список и не отправляет запрос при disabled', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({
      disabled: true,
      optional: true,
      onChangeSpy,
    })

    expect(input.disabled).toBe(true)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForDebounce()

    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(input.getAttribute('aria-expanded')).toBe('false')
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    pressKey(input, 'ArrowDown')
    pressKey(input, 'Enter')
    const tabEvent = pressKey(input, 'Tab')
    expect(tabEvent.defaultPrevented).toBe(false)
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(getValue(container)).toBe('null')
  })
})

describe('ProjectPicker позиционирование списка', () => {
  afterEach(() => {
    restoreViewport()
  })

  it('переворачивает список вверх при нехватке места снизу и возвращает вниз при появлении места', async () => {
    const onChangeSpy = vi.fn()
    const { container, input } = renderPicker({ onChangeSpy })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    setViewportHeight(800)
    mockRect(root, 703, 743)
    setScrollHeight(dropdown, 126)

    act(() => {
      window.dispatchEvent(new Event('resize'))
    })

    expect(dropdown.getAttribute('data-placement')).toBe('above')
    expect(dropdown.style.maxHeight).toBe('320px')

    mockRect(root, 300, 340)
    act(() => {
      document.body.dispatchEvent(new Event('scroll'))
    })
    await flushAnimationFrame()
    expect(dropdown.getAttribute('data-placement')).toBe('below')

    mockRect(root, 703, 743)
    act(() => {
      window.dispatchEvent(new Event('resize'))
    })
    expect(dropdown.getAttribute('data-placement')).toBe('above')

    pointerDown(getOptions(container)[0])
    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue(container)).toBe('42')
    expect(input.value).toBe('Северный аванпост')
  })

  it('ограничивает высоту доступным местом при тесном viewport', async () => {
    const { container, input } = renderPicker({ optional: true })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    setViewportHeight(400)
    mockRect(root, 240, 280)
    setScrollHeight(dropdown, 298)

    act(() => {
      window.dispatchEvent(new Event('resize'))
    })

    expect(dropdown.getAttribute('data-placement')).toBe('above')
    expect(dropdown.style.maxHeight).toBe('232px')
    expect(dropdown.querySelectorAll('[role="option"]').length).toBeGreaterThan(0)
  })

  it('учитывает высоту visualViewport для мобильного viewport', async () => {
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    setViewportHeight(1000, 400)
    mockRect(root, 240, 280)
    setScrollHeight(dropdown, 298)

    act(() => {
      window.dispatchEvent(new Event('resize'))
    })

    expect(dropdown.getAttribute('data-placement')).toBe('above')
    expect(dropdown.style.maxHeight).toBe('232px')
  })

  it('пересчитывает положение при изменении количества результатов', async () => {
    const singleProjectResponse: GlobalSearchResponseDTO = {
      sections: [
        {
          id: 'projects',
          title: 'Проекты',
          results: [projectResults[0]],
        },
      ],
    }
    searchGlobalMock.mockResolvedValueOnce(singleProjectResponse)

    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    setViewportHeight(800)
    mockRect(root, 703, 743)
    Object.defineProperty(dropdown, 'scrollHeight', {
      configurable: true,
      get: () => getOptions(container).length * 44,
    })

    act(() => {
      window.dispatchEvent(new Event('resize'))
    })
    expect(dropdown.getAttribute('data-placement')).toBe('below')

    act(() => {
      setInputValue(input, 'южный')
    })
    await waitForCallCount(2)
    await waitForText(container, 'Южный форт')

    expect(getOptions(container)).toHaveLength(2)
    await vi.waitFor(() => {
      expect(dropdown.getAttribute('data-placement')).toBe('above')
    })
  })

  it('прокручивает активный пункт в видимую область в переполненном списке', async () => {
    const manyResults = Array.from({ length: 12 }, (_, index) => ({
      id: String(100 + index),
      kind: 'project',
      glyph: 'minecraft:chest',
      title: `Проект ${index + 1}`,
      description: '',
      badge: '',
    }))
    searchGlobalMock.mockResolvedValueOnce({
      sections: [
        {
          id: 'projects',
          title: 'Проекты',
          results: manyResults,
        },
      ],
    })

    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'проект')
    })
    await waitForText(container, 'Проект 1')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    setViewportHeight(800)
    mockRect(root, 703, 743)
    setScrollHeight(dropdown, 12 * 44)

    act(() => {
      window.dispatchEvent(new Event('resize'))
    })

    expect(dropdown.getAttribute('data-placement')).toBe('above')
    expect(dropdown.style.maxHeight).toBe('320px')

    const options = getOptions(container)
    expect(options).toHaveLength(12)
    const scrollSpies = options.map((option) => {
      const spy = vi.fn()
      Object.defineProperty(option, 'scrollIntoView', {
        configurable: true,
        value: spy,
      })
      return spy
    })

    pressKey(input, 'ArrowUp')
    expect(scrollSpies[11]).toHaveBeenCalledWith({
      block: 'nearest',
      inline: 'nearest',
    })
    expect(scrollSpies[0]).not.toHaveBeenCalled()

    pressKey(input, 'ArrowDown')
    expect(scrollSpies[0]).toHaveBeenCalledWith({
      block: 'nearest',
      inline: 'nearest',
    })
  })

  it('повторно прокручивает активный пункт при изменении раскладки dropdown', async () => {
    const manyResults = Array.from({ length: 8 }, (_, index) => ({
      id: String(200 + index),
      kind: 'project',
      glyph: 'minecraft:chest',
      title: `Проект ${index + 1}`,
      description: '',
      badge: '',
    }))
    searchGlobalMock.mockResolvedValueOnce({
      sections: [
        {
          id: 'projects',
          title: 'Проекты',
          results: manyResults,
        },
      ],
    })

    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'проект')
    })
    await waitForText(container, 'Проект 1')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    setViewportHeight(800)
    mockRect(root, 703, 743)
    setScrollHeight(dropdown, 8 * 44)

    act(() => {
      window.dispatchEvent(new Event('resize'))
    })

    expect(dropdown.getAttribute('data-placement')).toBe('above')
    expect(dropdown.style.maxHeight).toBe('320px')

    const options = getOptions(container)
    const scrollSpies = options.map((option) => {
      const spy = vi.fn()
      Object.defineProperty(option, 'scrollIntoView', {
        configurable: true,
        value: spy,
      })
      return spy
    })

    pressKey(input, 'ArrowDown')
    expect(scrollSpies[0]).toHaveBeenCalledTimes(1)
    expect(scrollSpies[0]).toHaveBeenCalledWith({
      block: 'nearest',
      inline: 'nearest',
    })

    setViewportHeight(400)
    mockRect(root, 240, 280)
    act(() => {
      window.dispatchEvent(new Event('resize'))
    })
    await flushAnimationFrame()

    expect(dropdown.getAttribute('data-placement')).toBe('above')
    expect(dropdown.style.maxHeight).toBe('232px')
    expect(scrollSpies[0]).toHaveBeenCalledTimes(2)
  })

  it('коалесцирует несколько scroll в один trailing-замер в пределах кадра', async () => {
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    setViewportHeight(800)
    setScrollHeight(dropdown, 126)
    let rectTop = 703
    root.getBoundingClientRect = () => ({
      x: 0,
      y: rectTop,
      top: rectTop,
      left: 0,
      bottom: rectTop + 40,
      right: 300,
      width: 300,
      height: 40,
      toJSON: () => ({}),
    })
    const rectSpy = vi.spyOn(root, 'getBoundingClientRect')
    rectSpy.mockClear()

    act(() => {
      document.body.dispatchEvent(new Event('scroll'))
      document.body.dispatchEvent(new Event('scroll'))
      document.body.dispatchEvent(new Event('scroll'))
    })

    expect(rectSpy).toHaveBeenCalledTimes(1)
    expect(dropdown.getAttribute('data-placement')).toBe('above')

    rectTop = 300
    act(() => {
      document.body.dispatchEvent(new Event('scroll'))
    })
    expect(rectSpy).toHaveBeenCalledTimes(1)

    await flushAnimationFrame()

    expect(rectSpy).toHaveBeenCalledTimes(2)
    expect(dropdown.getAttribute('data-placement')).toBe('below')
    rectSpy.mockRestore()
  })

  it('не пересобирает клиппирующих предков через getComputedStyle при scroll', async () => {
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    setViewportHeight(800)
    setScrollHeight(dropdown, 126)
    mockRect(root, 703, 743)

    const originalGetComputedStyle = window.getComputedStyle.bind(window)
    const styleSpy = vi
      .spyOn(window, 'getComputedStyle')
      .mockImplementation((element) => originalGetComputedStyle(element))
    try {
      act(() => {
        document.body.dispatchEvent(new Event('scroll'))
      })
      expect(dropdown.getAttribute('data-placement')).toBe('above')

      mockRect(root, 300, 340)
      styleSpy.mockClear()
      act(() => {
        document.body.dispatchEvent(new Event('scroll'))
      })
      await flushAnimationFrame()

      expect(styleSpy).not.toHaveBeenCalled()
      expect(dropdown.getAttribute('data-placement')).toBe('below')
    } finally {
      styleSpy.mockRestore()
    }
  })

  it('учитывает границы клиппирующего scroll-предка при расчёте места', async () => {
    const { container, input } = renderPicker()

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown(container)
    const form = input.closest('form')
    if (!(form instanceof HTMLElement)) {
      throw new Error('Не найдена форма ProjectPicker')
    }

    setViewportHeight(800)
    mockRect(root, 500, 540)
    mockRect(form, 100, 600)
    setScrollHeight(dropdown, 126)

    const originalGetComputedStyle = window.getComputedStyle.bind(window)
    const styleSpy = vi
      .spyOn(window, 'getComputedStyle')
      .mockImplementation((element) => {
        if (element === form) {
          return { overflowY: 'auto' } as CSSStyleDeclaration
        }
        return originalGetComputedStyle(element)
      })

    try {
      act(() => {
        window.dispatchEvent(new Event('resize'))
      })
    } finally {
      styleSpy.mockRestore()
    }

    expect(dropdown.getAttribute('data-placement')).toBe('above')
    expect(dropdown.style.maxHeight).toBe('320px')
  })
})
