// @vitest-environment jsdom

import { useEffect, useState } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import '@testing-library/jest-dom/vitest'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  GlobalSearchResponseDTO,
  GlobalSearchResultDTO,
} from '../../../shared/generated/dto.ts'
import { listProjects } from '../../../shared/api/projects.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import ProjectPicker from './ProjectPicker.tsx'

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

vi.mock('../../../shared/api/projects.ts', () => ({
  listProjects: vi.fn(),
}))

vi.mock('../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx', () => ({
  default: ({ name, size }: { name: string; size?: number | string }) => (
    <span data-testid="mc-icon" data-name={name} data-size={String(size)} />
  ),
}))

const searchGlobalMock = vi.mocked(searchGlobal)
const listProjectsMock = vi.mocked(listProjects)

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
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const result = render(
    <QueryClientProvider client={queryClient}>
      <ProjectPickerHarness {...options} />
    </QueryClientProvider>,
  )
  const input = screen.getByRole('combobox') as HTMLInputElement
  return { ...result, input, queryClient }
}

function changeInput(input: HTMLInputElement, value: string) {
  fireEvent.change(input, { target: { value } })
}

function blurInput(input: HTMLInputElement) {
  act(() => {
    input.blur()
  })
}

function pressKey(
  input: HTMLInputElement,
  key: string,
  init: { shiftKey?: boolean } = {},
) {
  const notPrevented = fireEvent.keyDown(input, { key, ...init })
  return { defaultPrevented: !notPrevented }
}

function pointerDown(element: Element, button = 0) {
  const notPrevented = fireEvent.pointerDown(element, { button })
  return { defaultPrevented: !notPrevented }
}

function getOptions() {
  return screen.queryAllByRole('option')
}

function getValue() {
  return screen.getByTestId('value').textContent
}

function getPickerRoot(input: HTMLInputElement) {
  const root = input.parentElement?.parentElement
  if (!(root instanceof HTMLElement)) {
    throw new Error('Не найден корень ProjectPicker')
  }
  return root
}

function getDropdown() {
  const dropdown = screen.getByRole('listbox').parentElement
  if (!(dropdown instanceof HTMLElement)) {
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

function waitForSearchCalls(count: number) {
  return waitFor(
    () => {
      expect(searchGlobalMock).toHaveBeenCalledTimes(count)
    },
    { timeout: 2000 },
  )
}

async function advanceFakeTime(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms)
  })
}

async function flushAnimationFrame() {
  await act(async () => {
    vi.advanceTimersToNextFrame()
  })
}

beforeEach(() => {
  searchGlobalMock.mockReset()
  searchGlobalMock.mockResolvedValue(projectResponse)
  listProjectsMock.mockReset()
  listProjectsMock.mockResolvedValue({
    items: [
      {
        id: 42,
        name: 'Северный аванпост',
        description: 'Поселение у горы',
        icon_id: 'minecraft:chest',
        priority: 3,
        task_count: 0,
        progress_percent: 0,
        updated_at: '2026-01-01T00:00:00Z',
      },
      {
        id: 7,
        name: 'Южный форт',
        description: '',
        icon_id: 'minecraft:emerald',
        priority: 1,
        task_count: 0,
        progress_percent: 0,
        updated_at: '2026-01-01T00:00:00Z',
      },
    ],
    total: 2,
    page: 1,
    page_size: 100,
    total_pages: 1,
  })
})

afterEach(cleanup)

afterEach(() => {
  vi.useRealTimers()
})

describe('ProjectPicker загрузка подсказок', () => {
  it('при пустом и пробельном вводе показывает список без запроса поиска', async () => {
    const { input } = renderPicker({ optional: true })

    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(input).toHaveAttribute('aria-expanded', 'false')

    fireEvent.focus(input)
    await screen.findByText('Северный аванпост')
    expect(listProjectsMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
    expect(screen.getByRole('option', { name: 'Без проекта' })).toBeInTheDocument()
    expect(screen.getByRole('option', { name: /Южный форт/ })).toBeInTheDocument()

    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      changeInput(input, '   ')
      await advanceFakeTime(260)
    } finally {
      vi.useRealTimers()
    }

    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(input).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByRole('option', { name: /Северный аванпост/ })).toBeInTheDocument()
  })

  it('открывает все проекты по фокусу и клику для обязательного поля', async () => {
    const user = userEvent.setup()
    const { input } = renderPicker()
    await user.click(input)

    await screen.findByText('Северный аванпост')
    expect(listProjectsMock).toHaveBeenCalled()
    expect(screen.getByRole('option', { name: /Южный форт/ })).toBeInTheDocument()
    expect(screen.queryByText('Без проекта')).not.toBeInTheDocument()
  })

  it('догружает все страницы списка проектов', async () => {
    listProjectsMock
      .mockResolvedValueOnce({
        items: [
          {
            id: 42,
            name: 'Северный аванпост',
            description: '',
            icon_id: 'minecraft:chest',
            priority: 3,
            task_count: 0,
            progress_percent: 0,
            updated_at: '2026-01-01T00:00:00Z',
          },
        ],
        total: 2,
        page: 1,
        page_size: 100,
        total_pages: 2,
      })
      .mockResolvedValueOnce({
        items: [
          {
            id: 7,
            name: 'Южный форт',
            description: '',
            icon_id: 'minecraft:emerald',
            priority: 1,
            task_count: 0,
            progress_percent: 0,
            updated_at: '2026-01-01T00:00:00Z',
          },
        ],
        total: 2,
        page: 2,
        page_size: 100,
        total_pages: 2,
      })
    const { input } = renderPicker({ optional: true })
    fireEvent.focus(input)

    await screen.findByText('Южный форт')
    expect(listProjectsMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
    expect(listProjectsMock).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
    expect(screen.getByRole('option', { name: /Северный аванпост/ })).toBeInTheDocument()
  })

  it('отправляет обрезанный запрос с категорией projects только после дебаунса', async () => {
    const { input } = renderPicker()

    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      changeInput(input, '  север  ')
      expect(searchGlobalMock).not.toHaveBeenCalled()
      await advanceFakeTime(199)
      expect(searchGlobalMock).not.toHaveBeenCalled()
      await advanceFakeTime(1)
    } finally {
      vi.useRealTimers()
    }

    await waitForSearchCalls(1)

    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'север',
      categories: ['projects'],
    })
  })

  it('склеивает быстрый ввод в один запрос по итоговому значению', async () => {
    const { input } = renderPicker()

    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      changeInput(input, 'с')
      changeInput(input, 'се')
      changeInput(input, 'сев')
      await advanceFakeTime(260)
    } finally {
      vi.useRealTimers()
    }

    await waitForSearchCalls(1)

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

    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    changeInput(input, 'юг')

    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')
    expect(screen.queryByText('Северный аванпост')).not.toBeInTheDocument()
    expect(searchGlobalMock).toHaveBeenCalledTimes(1)

    await waitForSearchCalls(2)
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'юг',
      categories: ['projects'],
    })
    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')
    expect(screen.queryByText('Северный аванпост')).not.toBeInTheDocument()

    resolveSecond({ sections: [] })

    await screen.findByText('Ничего не найдено')
  })

  it('показывает ошибку загрузки и пустой результат', async () => {
    searchGlobalMock.mockRejectedValueOnce(new Error('boom'))
    const failed = renderPicker()

    changeInput(failed.input, 'ошибка')

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Не удалось загрузить список')

    failed.unmount()

    searchGlobalMock.mockResolvedValueOnce({ sections: [] })
    const empty = renderPicker()

    changeInput(empty.input, 'пусто')

    const status = await screen.findByText('Ничего не найдено')
    expect(status).toHaveAttribute('role', 'status')
    expect(status).toHaveTextContent('Ничего не найдено')
  })
})

describe('ProjectPicker отображение и optional', () => {
  it('показывает иконку, название, описание и бейдж проекта', async () => {
    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const options = getOptions()
    expect(options).toHaveLength(2)

    const first = options[0]
    const firstIcon = within(first).getByTestId('mc-icon')
    expect(firstIcon).toHaveAttribute('data-name', 'minecraft:chest')
    expect(firstIcon).toHaveAttribute('data-size', '16')
    expect(within(first).getByText('Северный аванпост')).toBeInTheDocument()
    expect(within(first).getByText('Поселение у горы')).toBeInTheDocument()
    expect(within(first).getByText('Высокий')).toBeInTheDocument()

    const second = options[1]
    const secondIcon = within(second).getByTestId('mc-icon')
    expect(secondIcon).toHaveAttribute('data-name', 'minecraft:emerald')
    expect(within(second).getByText('Южный форт')).toBeInTheDocument()
    expect(within(second).getByText('Низкий')).toBeInTheDocument()
    expect(within(second).queryByText('Поселение у горы')).not.toBeInTheDocument()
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
    changeInput(loading.input, 'север')

    expect(getOptions()[0]).toHaveTextContent('Без проекта')
    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')
    await waitForSearchCalls(1)
    expect(getOptions()[0]).toHaveTextContent('Без проекта')
    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')

    resolveSearch({ sections: [] })
    await screen.findByText('Ничего не найдено')
    expect(getOptions()[0]).toHaveTextContent('Без проекта')
    expect(getOptions()).toHaveLength(1)

    loading.unmount()

    searchGlobalMock.mockRejectedValueOnce(new Error('boom'))
    const failed = renderPicker({ optional: true })
    changeInput(failed.input, 'ошибка')
    await screen.findByRole('alert')
    expect(getOptions()[0]).toHaveTextContent('Без проекта')

    failed.unmount()

    const filled = renderPicker({ optional: true })
    changeInput(filled.input, 'север')
    await screen.findByText('Северный аванпост')
    expect(getOptions()[0]).toHaveTextContent('Без проекта')
    expect(getOptions()[1]).toHaveTextContent('Северный аванпост')
  })

  it('не показывает «Без проекта» при optional=false', async () => {
    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    expect(screen.queryByText('Без проекта')).not.toBeInTheDocument()
    expect(getOptions()).toHaveLength(2)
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
    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Срочно')

    expect(getOptions()[0]).toHaveTextContent('Срочно')
  })

  it('показывает текущий проект первым после «Без проекта» и отмечает его выбранным', async () => {
    const { input } = renderPicker({
      optional: true,
      initialValue: '7',
      valueTitle: 'Южный форт',
    })
    fireEvent.focus(input)

    await screen.findByText('Северный аванпост')
    const options = getOptions()
    expect(
      options.map((option) =>
        option.querySelector('[class*="optionTitle"]')?.textContent?.trim(),
      ),
    ).toEqual(['Без проекта', 'Южный форт', 'Северный аванпост'])
    expect(options[0]).toHaveAttribute('aria-selected', 'false')
    expect(options[1]).toHaveAttribute('aria-selected', 'true')
    expect(options[2]).toHaveAttribute('aria-selected', 'false')
  })

  it('синтезирует текущий проект из valueTitle, если его нет в списке', async () => {
    listProjectsMock.mockResolvedValueOnce({
      items: [
        {
          id: 7,
          name: 'Южный форт',
          description: '',
          icon_id: 'minecraft:emerald',
          priority: 1,
          task_count: 0,
          progress_percent: 0,
          updated_at: '2026-01-01T00:00:00Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 100,
      total_pages: 1,
    })
    const { input } = renderPicker({
      optional: true,
      initialValue: '42',
      valueTitle: 'Северный аванпост',
    })
    fireEvent.focus(input)

    await screen.findByText('Южный форт')
    const options = getOptions()
    expect(
      options.map((option) =>
        option.querySelector('[class*="optionTitle"]')?.textContent?.trim(),
      ),
    ).toEqual(['Без проекта', 'Северный аванпост', 'Южный форт'])
    expect(options[1]).toHaveAttribute('aria-selected', 'true')
  })

  it('не синтезирует текущий проект при непустом фильтре, если он не найден', async () => {
    searchGlobalMock.mockResolvedValueOnce({
      sections: [
        {
          id: 'projects',
          title: 'Проекты',
          results: [projectResults[1]],
        },
      ],
    })
    const { input } = renderPicker({
      optional: true,
      initialValue: '42',
      valueTitle: 'Северный аванпост',
    })
    changeInput(input, 'юж')
    await waitForSearchCalls(1)
    await screen.findByText('Южный форт')
    expect(
      getOptions().map((option) =>
        option.querySelector('[class*="optionTitle"]')?.textContent?.trim(),
      ),
    ).toEqual(['Без проекта', 'Южный форт'])
  })
})

describe('ProjectPicker выбор, blur и внешнее значение', () => {
  it('выбирает проект, сохраняет значение при вводе без выбора и восстанавливает название при blur', async () => {
    const user = userEvent.setup()
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ onChangeSpy })
    await user.click(input)

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    pointerDown(getOptions()[0])

    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue()).toBe('42')
    expect(input).toHaveValue('Северный аванпост')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    changeInput(input, 'другой текст')
    expect(getValue()).toBe('42')

    changeInput(input, '')
    expect(getValue()).toBe('42')

    blurInput(input)
    expect(input).toHaveValue('Северный аванпост')
    expect(getValue()).toBe('42')
  })

  it('оставляет поле пустым после blur, если проект не выбран', async () => {
    const user = userEvent.setup()
    const { input } = renderPicker()
    await user.click(input)

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    blurInput(input)

    expect(input).toHaveValue('')
    expect(getValue()).toBe('null')
  })

  it('выбор «Без проекта» очищает значение и поле', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ optional: true, onChangeSpy })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')
    pointerDown(getOptions()[1])
    expect(getValue()).toBe('42')

    changeInput(input, 'се')
    await waitForSearchCalls(2)
    await screen.findByText('Северный аванпост')

    pointerDown(getOptions()[0])

    expect(onChangeSpy).toHaveBeenLastCalledWith(null)
    expect(getValue()).toBe('null')
    expect(input).toHaveValue('')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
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

    expect(initial.input).toHaveValue('')

    changeInput(initial.input, 'север')
    await screen.findByText('Северный аванпост')

    pointerDown(getOptions()[1])
    expect(getValue()).toBe('7')
    expect(initial.input).toHaveValue('Южный форт')

    act(() => {
      externalSetValue?.('99')
    })

    expect(getValue()).toBe('99')
    expect(initial.input).toHaveValue('')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    changeInput(initial.input, 'север')
    await screen.findByText('Северный аванпост')

    act(() => {
      externalSetValue?.(null)
    })

    expect(getValue()).toBe('null')
    expect(initial.input).toHaveValue('')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('при неизвестном внешнем непустом value показывает пустое поле и позволяет искать', async () => {
    const user = userEvent.setup()
    const { input } = renderPicker({ initialValue: '42' })
    await user.click(input)

    expect(input).toHaveValue('')

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    blurInput(input)

    expect(input).toHaveValue('')
    expect(getValue()).toBe('42')
  })

  it('показывает valueTitle для внешнего значения и восстанавливает его при blur', async () => {
    const user = userEvent.setup()
    const { input } = renderPicker({
      initialValue: '42',
      valueTitle: 'Северный аванпост',
    })
    await user.click(input)

    expect(input).toHaveValue('Северный аванпост')

    changeInput(input, 'север')
    await screen.findByText('Поселение у горы')

    blurInput(input)

    expect(input).toHaveValue('Северный аванпост')
    expect(getValue()).toBe('42')
  })

  it('синхронизирует внешние value и valueTitle', async () => {
    let externalSetValue: ((value: string | null) => void) | null = null
    let externalSetTitle: ((value: string | undefined) => void) | null = null
    const { input } = renderPicker({
      initialValue: '42',
      valueTitle: 'Северный аванпост',
      onValueSetter: (setter) => {
        externalSetValue = setter
      },
      onTitleSetter: (setter) => {
        externalSetTitle = setter
      },
    })

    expect(input).toHaveValue('Северный аванпост')

    act(() => {
      externalSetValue?.('7')
      externalSetTitle?.('Южный форт')
    })

    expect(getValue()).toBe('7')
    expect(input).toHaveValue('Южный форт')

    act(() => {
      externalSetTitle?.('Новое название')
    })
    expect(input).toHaveValue('Новое название')

    act(() => {
      externalSetValue?.(null)
      externalSetTitle?.('')
    })

    expect(getValue()).toBe('null')
    expect(input).toHaveValue('')
  })

  it('отдаёт приоритет внешнему valueTitle после локального выбора даже при blur', async () => {
    const user = userEvent.setup()
    let externalSetTitle: ((value: string | undefined) => void) | null = null
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({
      onChangeSpy,
      onTitleSetter: (setter) => {
        externalSetTitle = setter
      },
    })
    await user.click(input)

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')
    pointerDown(getOptions()[0])

    expect(getValue()).toBe('42')
    expect(input).toHaveValue('Северный аванпост')

    act(() => {
      externalSetTitle?.('Обновлённое название')
    })

    expect(input).toHaveValue('Обновлённое название')

    changeInput(input, 'другой')
    blurInput(input)

    expect(input).toHaveValue('Обновлённое название')
    expect(getValue()).toBe('42')
  })

  it('не перетирает ввод при изменении valueTitle в открытом списке и восстанавливает новый заголовок', async () => {
    const user = userEvent.setup()
    let externalSetTitle: ((value: string | undefined) => void) | null = null
    const { input } = renderPicker({
      initialValue: '42',
      valueTitle: 'Северный аванпост',
      onTitleSetter: (setter) => {
        externalSetTitle = setter
      },
    })
    await user.click(input)

    changeInput(input, 'север')
    await screen.findByText('Поселение у горы')

    expect(input).toHaveValue('север')

    act(() => {
      externalSetTitle?.('Новое название')
    })

    expect(input).toHaveValue('север')

    blurInput(input)

    expect(input).toHaveValue('Новое название')
    expect(getValue()).toBe('42')
  })

  it('выбирает проект по синтетическому click', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ onChangeSpy })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    fireEvent.click(getOptions()[0])

    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue()).toBe('42')
    expect(input).toHaveValue('Северный аванпост')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })
})

describe('ProjectPicker клавиатура и закрытие', () => {
  it('выбирает активный проект стрелками и Enter, Escape закрывает список', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ optional: true, onChangeSpy })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const options = getOptions()
    expect(options[0]).toHaveAttribute('aria-selected', 'true')
    expect(options[1]).toHaveAttribute('aria-selected', 'false')
    expect(options[2]).toHaveAttribute('aria-selected', 'false')

    pressKey(input, 'ArrowUp')
    expect(input).toHaveAttribute('aria-activedescendant', options[2]?.id)
    expect(options[2]).toHaveAttribute('aria-selected', 'false')

    pressKey(input, 'ArrowDown')
    expect(input).toHaveAttribute('aria-activedescendant', options[0]?.id)
    pressKey(input, 'ArrowDown')
    expect(input).toHaveAttribute('aria-activedescendant', options[1]?.id)
    expect(options[1]).toHaveAttribute('aria-selected', 'false')

    pressKey(input, 'Enter')

    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue()).toBe('42')
    expect(input).toHaveValue('Северный аванпост')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const reopenedOptions = getOptions()
    expect(reopenedOptions[0]).toHaveAttribute('aria-selected', 'false')
    expect(reopenedOptions[1]).toHaveAttribute('aria-selected', 'true')

    const escapeEvent = pressKey(input, 'Escape')

    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue('Северный аванпост')
    expect(getValue()).toBe('42')
  })

  it('Escape восстанавливает выбранное название при вводе', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({
      optional: true,
      initialValue: '42',
      valueTitle: 'Северный аванпост',
      onChangeSpy,
    })

    changeInput(input, 'север')
    await screen.findByText('Поселение у горы')

    const escapeEvent = pressKey(input, 'Escape')

    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue('Северный аванпост')
    expect(getValue()).toBe('42')
  })

  it('Enter в открытом списке не отправляет форму, даже без активного пункта', async () => {
    const onSubmitSpy = vi.fn()
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ onSubmitSpy, onChangeSpy })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const enterEvent = pressKey(input, 'Enter')

    expect(enterEvent.defaultPrevented).toBe(true)
    expect(onSubmitSpy).not.toHaveBeenCalled()
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(screen.getByRole('listbox')).toBeInTheDocument()

    pressKey(input, 'ArrowDown')
    pressKey(input, 'Enter')

    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(onSubmitSpy).not.toHaveBeenCalled()
  })

  it('Tab закрывает список и не выбирает первый проект', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ optional: true, onChangeSpy })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const tabEvent = pressKey(input, 'Tab')

    expect(tabEvent.defaultPrevented).toBe(false)
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(getValue()).toBe('null')
    expect(input).toHaveValue('')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('Tab не перехватывается, если реальных проектов нет', async () => {
    searchGlobalMock.mockResolvedValueOnce({ sections: [] })
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ optional: true, onChangeSpy })

    changeInput(input, 'пусто')
    await screen.findByText('Ничего не найдено')

    const tabEvent = pressKey(input, 'Tab')

    expect(tabEvent.defaultPrevented).toBe(false)
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(getValue()).toBe('null')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('Shift+Tab закрывает список и не выбирает проект', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ optional: true, onChangeSpy })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const tabEvent = pressKey(input, 'Tab', { shiftKey: true })

    expect(tabEvent.defaultPrevented).toBe(false)
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(getValue()).toBe('null')
    expect(input).toHaveValue('')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('выбирает «Без проекта» с клавиатуры', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ optional: true, onChangeSpy })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    pressKey(input, 'ArrowDown')
    const options = getOptions()
    expect(input).toHaveAttribute('aria-activedescendant', options[0]?.id)
    pressKey(input, 'Enter')

    expect(onChangeSpy).toHaveBeenLastCalledWith(null)
    expect(getValue()).toBe('null')
    expect(input).toHaveValue('')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('закрывает список по pointerdown вне компонента и поддерживает Enter при закрытом списке', async () => {
    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')
    expect(screen.getByRole('listbox')).toBeInTheDocument()

    pointerDown(document.body)

    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    const enterEvent = pressKey(input, 'Enter')
    expect(enterEvent.defaultPrevented).toBe(false)
  })
})

describe('ProjectPicker доступность и disabled', () => {
  it('связывает доступное имя поля и списка и ARIA-состояния', async () => {
    const { input } = renderPicker({ ariaLabel: 'Проект' })

    expect(input).toHaveAttribute('aria-label', 'Проект')

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const listbox = screen.getByRole('listbox', {
      name: 'Проект: список вариантов',
    })
    expect(input).toHaveAttribute('aria-expanded', 'true')
    expect(input).toHaveAttribute('aria-controls', listbox.id)
  })

  it('не выставляет aria-expanded=true, пока listbox не отрендерен при optional=false', async () => {
    let resolveSearch: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSearch = resolve
        }),
    )
    const { input } = renderPicker({ ariaLabel: 'Проект' })

    changeInput(input, 'север')
    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')
    await waitForSearchCalls(1)

    expect(input).toHaveAttribute('aria-expanded', 'false')
    expect(input).not.toHaveAttribute('aria-controls')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    resolveSearch(projectResponse)
    await screen.findByText('Северный аванпост')

    const listbox = screen.getByRole('listbox')
    expect(input).toHaveAttribute('aria-expanded', 'true')
    expect(input).toHaveAttribute('aria-controls', listbox.id)
  })

  it('использует fallback-имя списка без ariaLabel', async () => {
    const { input } = renderPicker()

    expect(input).not.toHaveAttribute('aria-label')

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    expect(
      screen.getByRole('listbox', { name: 'Список проектов' }),
    ).toBeInTheDocument()
  })

  it('не открывает список и не отправляет запрос при disabled', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({
      disabled: true,
      optional: true,
      onChangeSpy,
    })

    expect(input).toBeDisabled()

    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      changeInput(input, 'север')
      await advanceFakeTime(260)
    } finally {
      vi.useRealTimers()
    }

    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(input).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    pressKey(input, 'ArrowDown')
    pressKey(input, 'Enter')
    const tabEvent = pressKey(input, 'Tab')
    expect(tabEvent.defaultPrevented).toBe(false)
    expect(onChangeSpy).not.toHaveBeenCalled()
    expect(getValue()).toBe('null')
  })
})

describe('ProjectPicker позиционирование списка', () => {
  beforeEach(() => {
    vi.useFakeTimers({
      toFake: ['requestAnimationFrame', 'cancelAnimationFrame'],
    })
  })

  afterEach(() => {
    vi.useRealTimers()
    restoreViewport()
  })

  it('переворачивает список вверх при нехватке места снизу и возвращает вниз при появлении места', async () => {
    const onChangeSpy = vi.fn()
    const { input } = renderPicker({ onChangeSpy })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
    setViewportHeight(800)
    mockRect(root, 703, 743)
    setScrollHeight(dropdown, 126)

    fireEvent(window, new Event('resize'))

    expect(dropdown).toHaveAttribute('data-placement', 'above')
    expect(dropdown).toHaveStyle({ maxHeight: '320px' })

    mockRect(root, 300, 340)
    fireEvent(document.body, new Event('scroll'))
    await flushAnimationFrame()
    await waitFor(() => {
      expect(dropdown).toHaveAttribute('data-placement', 'below')
    })

    mockRect(root, 703, 743)
    fireEvent(window, new Event('resize'))
    expect(dropdown).toHaveAttribute('data-placement', 'above')

    pointerDown(getOptions()[0])
    expect(onChangeSpy).toHaveBeenCalledWith('42')
    expect(getValue()).toBe('42')
    expect(input).toHaveValue('Северный аванпост')
  })

  it('ограничивает высоту доступным местом при тесном viewport', async () => {
    const { input } = renderPicker({ optional: true })

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
    setViewportHeight(400)
    mockRect(root, 240, 280)
    setScrollHeight(dropdown, 298)

    fireEvent(window, new Event('resize'))

    expect(dropdown).toHaveAttribute('data-placement', 'above')
    expect(dropdown).toHaveStyle({ maxHeight: '232px' })
    expect(getOptions().length).toBeGreaterThan(0)
  })

  it('учитывает высоту visualViewport для мобильного viewport', async () => {
    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
    setViewportHeight(1000, 400)
    mockRect(root, 240, 280)
    setScrollHeight(dropdown, 298)

    fireEvent(window, new Event('resize'))

    expect(dropdown).toHaveAttribute('data-placement', 'above')
    expect(dropdown).toHaveStyle({ maxHeight: '232px' })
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

    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
    setViewportHeight(800)
    mockRect(root, 703, 743)
    Object.defineProperty(dropdown, 'scrollHeight', {
      configurable: true,
      get: () => getOptions().length * 44,
    })

    fireEvent(window, new Event('resize'))
    expect(dropdown).toHaveAttribute('data-placement', 'below')

    changeInput(input, 'южный')
    await waitForSearchCalls(2)
    await screen.findByText('Южный форт')

    expect(getOptions()).toHaveLength(2)
    await waitFor(() => {
      expect(dropdown).toHaveAttribute('data-placement', 'above')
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

    const { input } = renderPicker()

    changeInput(input, 'проект')
    await screen.findByText('Проект 1')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
    setViewportHeight(800)
    mockRect(root, 703, 743)
    setScrollHeight(dropdown, 12 * 44)

    fireEvent(window, new Event('resize'))

    expect(dropdown).toHaveAttribute('data-placement', 'above')
    expect(dropdown).toHaveStyle({ maxHeight: '320px' })

    const options = getOptions()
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

    const { input } = renderPicker()

    changeInput(input, 'проект')
    await screen.findByText('Проект 1')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
    setViewportHeight(800)
    mockRect(root, 703, 743)
    setScrollHeight(dropdown, 8 * 44)

    fireEvent(window, new Event('resize'))

    expect(dropdown).toHaveAttribute('data-placement', 'above')
    expect(dropdown).toHaveStyle({ maxHeight: '320px' })

    const options = getOptions()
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
    fireEvent(window, new Event('resize'))
    await flushAnimationFrame()

    await waitFor(() => {
      expect(dropdown).toHaveStyle({ maxHeight: '232px' })
      expect(scrollSpies[0]).toHaveBeenCalledTimes(2)
    })
    expect(dropdown).toHaveAttribute('data-placement', 'above')
  })

  it('коалесцирует несколько scroll в один trailing-замер в пределах кадра', async () => {
    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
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
    try {
      rectSpy.mockClear()

      fireEvent(document.body, new Event('scroll'))
      fireEvent(document.body, new Event('scroll'))
      fireEvent(document.body, new Event('scroll'))

      expect(rectSpy).toHaveBeenCalledTimes(1)
      expect(dropdown).toHaveAttribute('data-placement', 'above')

      rectTop = 300
      fireEvent(document.body, new Event('scroll'))
      expect(rectSpy).toHaveBeenCalledTimes(1)

      await flushAnimationFrame()

      await waitFor(() => {
        expect(dropdown).toHaveAttribute('data-placement', 'below')
      })
      expect(rectSpy).toHaveBeenCalledTimes(2)
    } finally {
      rectSpy.mockRestore()
    }
  })

  it('не пересобирает клиппирующих предков через getComputedStyle при scroll', async () => {
    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
    setViewportHeight(800)
    setScrollHeight(dropdown, 126)
    mockRect(root, 703, 743)

    const originalGetComputedStyle = window.getComputedStyle.bind(window)
    const styleSpy = vi
      .spyOn(window, 'getComputedStyle')
      .mockImplementation((element) => originalGetComputedStyle(element))
    try {
      fireEvent(document.body, new Event('scroll'))
      expect(dropdown).toHaveAttribute('data-placement', 'above')

      mockRect(root, 300, 340)
      styleSpy.mockClear()
      fireEvent(document.body, new Event('scroll'))
      await flushAnimationFrame()

      await waitFor(() => {
        expect(dropdown).toHaveAttribute('data-placement', 'below')
      })
      expect(styleSpy).not.toHaveBeenCalled()
    } finally {
      styleSpy.mockRestore()
    }
  })

  it('учитывает границы клиппирующего scroll-предка при расчёте места', async () => {
    const { input } = renderPicker()

    changeInput(input, 'север')
    await screen.findByText('Северный аванпост')

    const root = getPickerRoot(input)
    const dropdown = getDropdown()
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
      fireEvent(window, new Event('resize'))
    } finally {
      styleSpy.mockRestore()
    }

    expect(dropdown).toHaveAttribute('data-placement', 'above')
    expect(dropdown).toHaveStyle({ maxHeight: '320px' })
  })
})
