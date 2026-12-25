import { memo, useCallback, useEffect, useId, useLayoutEffect, useMemo, useRef, useState } from 'react'
import type { ChangeEvent, FocusEvent, KeyboardEvent, MouseEvent, ReactNode } from 'react'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppBadge from '../../../shared/AppBadge/ui/AppBadge.tsx'
import { useDebounce } from '../../../shared/lib/useDebounce.ts'
import type { GlobalSearchResultDTO } from '../../../shared/generated/dto.ts'
import { useProjectSuggestions } from '../hooks/useProjectSuggestions.ts'
import styles from './ProjectPicker.module.css'

export interface ProjectPickerProps {
  value: string | null
  onChange: (projectId: string | null) => void
  optional?: boolean
  placeholder?: string
  className?: string
  disabled?: boolean
  ariaLabel?: string
  valueTitle?: string
}

type PickerOption =
  | { kind: 'none'; key: string; title: string }
  | { kind: 'project'; key: string; project: GlobalSearchResultDTO }

const NO_PROJECT_LABEL = 'Без проекта'
const DEBOUNCE_MS = 200
const MAX_DROPDOWN_HEIGHT = 320
const VIEWPORT_MARGIN = 8
const EMPTY_PROJECTS: GlobalSearchResultDTO[] = []
const EMPTY_OPTIONS: PickerOption[] = []

function clipsVerticalOverflow(overflowY: string): boolean {
  return overflowY !== '' && overflowY !== 'visible'
}

function collectClippingAncestors(root: HTMLElement): HTMLElement[] {
  const ancestors: HTMLElement[] = []
  let ancestor = root.parentElement
  while (ancestor) {
    const computedStyle = window.getComputedStyle(ancestor)
    const overflowY = computedStyle.overflowY || computedStyle.overflow
    if (clipsVerticalOverflow(overflowY)) {
      ancestors.push(ancestor)
    }
    ancestor = ancestor.parentElement
  }
  return ancestors
}

type DropdownPlacement = 'below' | 'above'

interface DropdownLayout {
  placement: DropdownPlacement
  maxHeight: number
}

function badgePriority(badge: string): number | null {
  if (badge === 'Низкий') return 1
  if (badge === 'Средний') return 2
  if (badge === 'Высокий') return 3
  return null
}

const ProjectPickerRow = memo(function ProjectPickerRow({
  option,
  optionId,
  isActive,
  selected,
  onSelect,
}: {
  option: PickerOption
  optionId: string
  isActive: boolean
  selected: boolean
  onSelect: (option: PickerOption) => void
}) {
  const project = option.kind === 'project' ? option.project : null
  const title = option.kind === 'none' ? option.title : option.project.title
  const description = project?.description.trim() ?? ''
  const badge = project?.badge?.trim() ?? ''
  const priority = badge !== '' ? badgePriority(badge) : null

  return (
    <div
      id={optionId}
      role="option"
      aria-selected={selected}
      className={`${styles.option} ${isActive ? styles.optionHighlighted : ''}`}
      onPointerDown={(event) => {
        event.preventDefault()
        onSelect(option)
      }}
      onClick={() => onSelect(option)}
    >
      {project ? (
        <AppMinecraftIcon name={project.glyph} size={16} />
      ) : (
        <span className={styles.iconSpacer} aria-hidden="true" />
      )}
      <span className={styles.optionText}>
        <span className={styles.optionTitle}>{title}</span>
        {description !== '' && (
          <span className={styles.optionDescription}>{description}</span>
        )}
      </span>
      {priority !== null ? (
        <AppBadge priority={priority} />
      ) : badge !== '' ? (
        <span className={styles.badgeNeutral}>{badge}</span>
      ) : null}
    </div>
  )
})

export const ProjectPicker = memo(function ProjectPicker({
  value,
  onChange,
  optional = false,
  placeholder = 'Выберите проект…',
  className,
  disabled = false,
  ariaLabel,
  valueTitle,
}: ProjectPickerProps) {
  const [draft, setDraft] = useState('')
  const [editing, setEditing] = useState(false)
  const [open, setOpen] = useState(false)
  const [activeIndex, setActiveIndex] = useState(-1)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [selectedTitle, setSelectedTitle] = useState('')
  const rootRef = useRef<HTMLSpanElement>(null)
  const dropdownRef = useRef<HTMLDivElement>(null)
  const previousValueRef = useRef(value)
  const listboxId = useId()
  const [dropdownLayout, setDropdownLayout] = useState<DropdownLayout>({
    placement: 'below',
    maxHeight: MAX_DROPDOWN_HEIGHT,
  })

  const effectiveSelectedTitle =
    value === null
      ? ''
      : valueTitle !== undefined
        ? valueTitle
        : value === selectedId
          ? selectedTitle
          : ''
  const displayedValue = editing ? draft : effectiveSelectedTitle

  useEffect(() => {
    if (previousValueRef.current === value) return
    previousValueRef.current = value
    if (value !== null && value === selectedId) return
    setSelectedId(null)
    setSelectedTitle('')
    setDraft('')
    setEditing(false)
    setOpen(false)
    setActiveIndex(-1)
  }, [value, selectedId])

  const rawQuery = editing ? draft : ''
  const debouncedQuery = useDebounce(rawQuery, DEBOUNCE_MS)
  const trimmedDraft = rawQuery.trim()
  const trimmedDebounced = debouncedQuery.trim()
  const isDebouncing = trimmedDraft !== '' && trimmedDraft !== trimmedDebounced
  const showDropdown = open && !disabled
  const hookQuery = trimmedDraft === '' ? '' : trimmedDebounced
  const hookActive = showDropdown && !isDebouncing
  const { data, isPending, isFetching, isError, isSuccess } =
    useProjectSuggestions(hookQuery, hookActive)

  const projects = useMemo(
    () =>
      data?.sections
        .flatMap((section) => section.results)
        .filter((result) => result.kind === 'project') ?? EMPTY_PROJECTS,
    [data?.sections],
  )

  const isLoading = showDropdown && (isDebouncing || isPending || isFetching)

  useEffect(() => {
    if (!open) return
    const handlePointerDown = (event: Event) => {
      const target = event.target as Node | null
      if (rootRef.current && target && !rootRef.current.contains(target)) {
        setOpen(false)
        setActiveIndex(-1)
        setEditing(false)
        setDraft('')
      }
    }
    document.addEventListener('pointerdown', handlePointerDown)
    return () => document.removeEventListener('pointerdown', handlePointerDown)
  }, [open])

  const closeAndReset = useCallback(() => {
    setOpen(false)
    setActiveIndex(-1)
    setEditing(false)
    setDraft('')
  }, [])

  const selectProject = useCallback(
    (project: GlobalSearchResultDTO) => {
      setSelectedId(project.id)
      setSelectedTitle(project.title)
      setEditing(false)
      setDraft('')
      setOpen(false)
      setActiveIndex(-1)
      onChange(project.id)
    },
    [onChange],
  )

  const selectOption = useCallback(
    (option: PickerOption) => {
      if (option.kind === 'none') {
        setSelectedId(null)
        setSelectedTitle('')
        setEditing(false)
        setDraft('')
        setOpen(false)
        setActiveIndex(-1)
        onChange(null)
        return
      }
      selectProject(option.project)
    },
    [onChange, selectProject],
  )

  const handleInputChange = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      const next = event.target.value
      setEditing(true)
      setDraft(next)
      setOpen(!disabled)
      setActiveIndex(-1)
    },
    [disabled],
  )

  const handleFocus = useCallback(
    (event: FocusEvent<HTMLInputElement>) => {
      if (disabled) return
      setOpen(true)
      setActiveIndex(-1)
      if (!editing && event.currentTarget.value !== '') {
        event.currentTarget.select()
      }
    },
    [disabled, editing],
  )

  const handleMouseDown = useCallback(
    (event: MouseEvent<HTMLInputElement>) => {
      if (event.button !== 0) {
        if (!editing) {
          event.preventDefault()
        }
        return
      }
      if (disabled || editing) return
      event.preventDefault()
      const input = event.currentTarget
      if (document.activeElement !== input) {
        input.focus()
      }
      if (input.value !== '') {
        input.select()
      }
      if (!open) {
        setOpen(true)
        setActiveIndex(-1)
      }
    },
    [disabled, editing, open],
  )

  const handleClick = useCallback(
    (event: MouseEvent<HTMLInputElement>) => {
      if (event.button !== 0 || disabled || editing) return
      const input = event.currentTarget
      if (
        input.value !== '' &&
        (input.selectionStart !== 0 || input.selectionEnd !== input.value.length)
      ) {
        input.select()
      }
      if (!open) {
        setOpen(true)
        setActiveIndex(-1)
      }
    },
    [disabled, editing, open],
  )

  const handleBlur = useCallback(() => {
    closeAndReset()
  }, [closeAndReset])

  const currentProject = useMemo(() => {
    if (value === null) return null
    const found = projects.find((project) => project.id === value)
    if (found != null) return found
    if (trimmedDraft === '' && effectiveSelectedTitle !== '') {
      return {
        id: value,
        kind: 'project',
        glyph: '',
        title: effectiveSelectedTitle,
        description: '',
        badge: '',
      }
    }
    return null
  }, [effectiveSelectedTitle, projects, trimmedDraft, value])

  const availableProjects =
    showDropdown && !isLoading && !isError ? projects : EMPTY_PROJECTS

  const options = useMemo<PickerOption[]>(() => {
    if (!showDropdown) return EMPTY_OPTIONS
    const next: PickerOption[] = []
    if (optional) {
      next.push({ kind: 'none', key: 'none-option', title: NO_PROJECT_LABEL })
    }
    if (currentProject != null) {
      next.push({
        kind: 'project',
        key: `project-${currentProject.id}`,
        project: currentProject,
      })
    }
    for (const project of availableProjects) {
      if (currentProject != null && project.id === currentProject.id) continue
      next.push({
        kind: 'project',
        key: `project-${project.id}`,
        project,
      })
    }
    return next
  }, [showDropdown, optional, currentProject, availableProjects])

  const optionsCount = options.length

  useEffect(() => {
    if (activeIndex >= optionsCount) {
      setActiveIndex(-1)
    }
  }, [optionsCount, activeIndex])

  useEffect(() => {
    if (!showDropdown || activeIndex < 0 || activeIndex >= optionsCount) return
    const option = document.getElementById(`${listboxId}-option-${activeIndex}`)
    option?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
  }, [
    activeIndex,
    dropdownLayout.maxHeight,
    dropdownLayout.placement,
    listboxId,
    optionsCount,
    showDropdown,
  ])

  useLayoutEffect(() => {
    if (!showDropdown) return

    let frameId: number | null = null
    let frameOpen = false
    let trailingPending = false
    let trailingRebuild = false
    let clippingAncestors: HTMLElement[] | null = null

    const measure = (rebuildAncestors: boolean) => {
      const root = rootRef.current
      const dropdown = dropdownRef.current
      if (!root || !dropdown) return

      const rect = root.getBoundingClientRect()
      const visualViewport = window.visualViewport
      const viewportHeight =
        visualViewport != null && visualViewport.height > 0
          ? visualViewport.height
          : window.innerHeight
      const viewportTop = visualViewport?.offsetTop ?? 0

      let clipTop = viewportTop
      let clipBottom = viewportTop + viewportHeight

      const ancestors =
        rebuildAncestors || clippingAncestors === null
          ? collectClippingAncestors(root)
          : clippingAncestors
      clippingAncestors = ancestors

      for (const ancestor of ancestors) {
        const ancestorRect = ancestor.getBoundingClientRect()
        clipTop = Math.max(clipTop, ancestorRect.top)
        clipBottom = Math.min(clipBottom, ancestorRect.bottom)
      }

      const availableBelow = Math.max(
        0,
        clipBottom - rect.bottom - VIEWPORT_MARGIN,
      )
      const availableAbove = Math.max(
        0,
        rect.top - clipTop - VIEWPORT_MARGIN,
      )

      const contentHeight = Math.min(
        dropdown.scrollHeight + 2,
        MAX_DROPDOWN_HEIGHT,
      )
      const fitsBelow = contentHeight <= availableBelow
      const fitsAbove = contentHeight <= availableAbove

      let placement: DropdownPlacement = 'below'
      if (!fitsBelow && (fitsAbove || availableAbove > availableBelow)) {
        placement = 'above'
      }

      const available =
        placement === 'above' ? availableAbove : availableBelow
      const maxHeight = Math.max(
        0,
        Math.min(MAX_DROPDOWN_HEIGHT, available),
      )

      setDropdownLayout((prev) =>
        prev.placement === placement && prev.maxHeight === maxHeight
          ? prev
          : { placement, maxHeight },
      )
    }

    const scheduleMeasure = (rebuildAncestors: boolean) => {
      if (!frameOpen) {
        frameOpen = true
        trailingPending = false
        trailingRebuild = false
        measure(rebuildAncestors)
        frameId = requestAnimationFrame(() => {
          frameId = null
          frameOpen = false
          if (!trailingPending) return
          const rebuild = trailingRebuild
          trailingPending = false
          trailingRebuild = false
          measure(rebuild)
        })
        return
      }
      trailingPending = true
      if (rebuildAncestors) trailingRebuild = true
    }

    measure(true)

    const handleScroll = () => {
      scheduleMeasure(false)
    }
    const handleResize = () => {
      scheduleMeasure(true)
    }

    const scrollOptions: AddEventListenerOptions = {
      capture: true,
      passive: true,
    }
    document.addEventListener('scroll', handleScroll, scrollOptions)
    window.addEventListener('resize', handleResize)
    const visualViewport = window.visualViewport
    visualViewport?.addEventListener('resize', handleResize)
    visualViewport?.addEventListener('scroll', handleScroll)

    return () => {
      if (frameId !== null) cancelAnimationFrame(frameId)
      document.removeEventListener('scroll', handleScroll, true)
      window.removeEventListener('resize', handleResize)
      visualViewport?.removeEventListener('resize', handleResize)
      visualViewport?.removeEventListener('scroll', handleScroll)
    }
  }, [
    showDropdown,
    optionsCount,
    isLoading,
    isError,
    isSuccess,
    projects.length,
  ])

  const handleKeyDown = useCallback(
    (event: KeyboardEvent<HTMLInputElement>) => {
      if (disabled) return
      switch (event.key) {
      case 'Tab': {
        if (open || editing) {
          closeAndReset()
        }
        break
      }
      case 'ArrowDown': {
        if (!showDropdown) return
        event.preventDefault()
        if (optionsCount === 0) return
        setActiveIndex((prev) => (prev >= optionsCount - 1 ? 0 : prev + 1))
        break
      }
      case 'ArrowUp': {
        if (!showDropdown) return
        event.preventDefault()
        if (optionsCount === 0) return
        setActiveIndex((prev) =>
          prev < 0 || prev >= optionsCount
            ? optionsCount - 1
            : prev === 0
              ? optionsCount - 1
              : prev - 1,
        )
        break
      }
      case 'Enter': {
        if (!showDropdown) return
        event.preventDefault()
        if (activeIndex < 0 || activeIndex >= optionsCount) return
        const option = options[activeIndex]
        if (option) selectOption(option)
        break
      }
      case 'Escape': {
        if (!showDropdown && !editing) return
        event.preventDefault()
        closeAndReset()
        break
      }
      }
    },
    [
      disabled,
      open,
      editing,
      showDropdown,
      optionsCount,
      options,
      activeIndex,
      selectOption,
      closeAndReset,
    ],
  )

  let statusNode: ReactNode = null
  if (showDropdown) {
    if (isLoading) {
      statusNode = (
        <div className={styles.statusLine} role="status">
          Поиск…
        </div>
      )
    } else if (isError) {
      statusNode = (
        <div className={styles.statusLine} role="alert">
          Не удалось загрузить список
        </div>
      )
    } else if (isSuccess && projects.length === 0) {
      statusNode = (
        <div className={styles.statusLine} role="status">
          Ничего не найдено
        </div>
      )
    }
  }

  const hasListbox = options.length > 0
  const isExpanded = showDropdown && hasListbox
  const listboxLabel = ariaLabel
    ? `${ariaLabel}: список вариантов`
    : 'Список проектов'
  const activeOptionId =
    isExpanded && activeIndex >= 0 && activeIndex < options.length
      ? `${listboxId}-option-${activeIndex}`
      : undefined

  return (
    <span
      ref={rootRef}
      className={className ? `${styles.root} ${className}` : styles.root}
    >
      <AppTextInput
        value={displayedValue}
        onChange={handleInputChange}
        onFocus={handleFocus}
        onBlur={handleBlur}
        onMouseDown={handleMouseDown}
        onClick={handleClick}
        onKeyDown={handleKeyDown}
        placeholder={placeholder}
        disabled={disabled}
        role="combobox"
        aria-autocomplete="list"
        aria-label={ariaLabel}
        aria-expanded={isExpanded}
        aria-activedescendant={activeOptionId}
        aria-controls={isExpanded ? listboxId : undefined}
      />
      {showDropdown && (
        <div
          ref={dropdownRef}
          className={styles.dropdown}
          data-placement={dropdownLayout.placement}
          style={{ maxHeight: dropdownLayout.maxHeight }}
        >
          {hasListbox && (
            <div
              id={listboxId}
              role="listbox"
              aria-label={listboxLabel}
              className={styles.listbox}
            >
              {options.map((option, index) => (
                <ProjectPickerRow
                  key={option.key}
                  optionId={`${listboxId}-option-${index}`}
                  option={option}
                  isActive={activeIndex === index}
                  selected={
                    option.kind === 'none'
                      ? value === null
                      : option.project.id === value
                  }
                  onSelect={selectOption}
                />
              ))}
            </div>
          )}
          {statusNode}
        </div>
      )}
    </span>
  )
})

export default ProjectPicker
