import { memo, useCallback, useEffect, useId, useLayoutEffect, useMemo, useRef } from 'react'
import type { ChangeEvent, KeyboardEvent, MouseEvent } from 'react'
import { createPortal } from 'react-dom'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import { SearchResultRow } from './SearchResultRow.tsx'
import { SearchKeycap } from './SearchKeycap.tsx'
import type { GlobalSearchResultDTO, GlobalSearchSectionDTO } from '../../../shared/generated/dto.ts'
import { acquireModalLayer } from '../lib/modalLayer.ts'
import styles from './GlobalSearchDialog.module.css'

const MemoizedSearchResultRow = memo(SearchResultRow)
const MemoizedSearchKeycap = memo(SearchKeycap)
const MemoizedAppTextInput = memo(AppTextInput)

const emptySections: readonly GlobalSearchSectionDTO[] = []
const SECTION_RESULT_CAP = 50

export type GlobalSearchFilterId =
  | 'everywhere'
  | 'projects'
  | 'tasks'
  | 'stockpiles'

export interface GlobalSearchDialogProps {
  query: string
  onQueryChange: (value: string) => void
  activeFilter: GlobalSearchFilterId
  onFilterChange: (filter: GlobalSearchFilterId) => void
  sections: readonly GlobalSearchSectionDTO[]
  activeIndex: number
  onActiveIndexChange: (index: number) => void
  onOpenResult: (result: GlobalSearchResultDTO) => void
  onClose: () => void
  returnFocusTarget: HTMLElement | null
  className?: string
  isLoading: boolean
  isFetching?: boolean
  isError: boolean
  errorMessage?: string | null
}

const chipOptions: { value: GlobalSearchFilterId; label: string }[] = [
  { value: 'everywhere', label: 'Везде' },
  { value: 'projects', label: 'Проекты' },
  { value: 'tasks', label: 'Задачи' },
  { value: 'stockpiles', label: 'Склады' },
]

const focusableSelector =
  'button:not([disabled]):not([tabindex="-1"]), input:not([disabled]):not([tabindex="-1"]), [href]:not([tabindex="-1"]), [tabindex]:not([tabindex="-1"])'

function plural(count: number, one: string, few: string, many: string): string {
  const mod10 = count % 10
  const mod100 = count % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few
  return many
}

function SearchGlyph({ size }: { size: number }) {
  return (
    <svg
      viewBox="0 0 14 14"
      width={size}
      height={size}
      aria-hidden="true"
      focusable="false"
    >
      <circle cx="6" cy="6" r="4.2" fill="none" stroke="currentColor" strokeWidth="1.6" />
      <line
        x1="9.2"
        y1="9.2"
        x2="12.5"
        y2="12.5"
        stroke="currentColor"
        strokeWidth="1.6"
        strokeLinecap="round"
      />
    </svg>
  )
}

export function GlobalSearchDialog({
  query,
  onQueryChange,
  activeFilter,
  onFilterChange,
  sections,
  activeIndex,
  onActiveIndexChange,
  onOpenResult,
  onClose,
  returnFocusTarget,
  className,
  isLoading,
  isFetching = false,
  isError,
  errorMessage,
}: GlobalSearchDialogProps) {
  const titleId = useId()
  const resultsListId = useId()
  const dialogRef = useRef<HTMLDivElement>(null)
  const backdropRef = useRef<HTMLDivElement>(null)

  useLayoutEffect(() => {
    const root = backdropRef.current
    if (root == null) return
    return acquireModalLayer(root)
  }, [])

  useEffect(() => {
    return () => {
      if (returnFocusTarget != null && returnFocusTarget.isConnected) {
        returnFocusTarget.focus()
      }
    }
  }, [returnFocusTarget])

  useLayoutEffect(() => {
    const queryInput = dialogRef.current?.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по штабу"]',
    )
    queryInput?.focus()
  }, [])

  useEffect(() => {
    const handleGlobalKeyDown = (event: globalThis.KeyboardEvent) => {
      if (event.key !== 'Escape') return
      event.preventDefault()
      event.stopPropagation()
      onClose()
    }

    window.addEventListener('keydown', handleGlobalKeyDown, true)
    return () => window.removeEventListener('keydown', handleGlobalKeyDown, true)
  }, [onClose])

  const isBusy = isLoading || isFetching
  const { visibleSections, flatResults, sectionStarts } = useMemo(() => {
    const nextVisibleSections = isError || isBusy ? emptySections : sections
    const nextFlatResults: GlobalSearchResultDTO[] = []
    const nextSectionStarts: number[] = []

    for (const section of nextVisibleSections) {
      nextSectionStarts.push(nextFlatResults.length)
      for (const result of section.results) {
        nextFlatResults.push(result)
      }
    }

    return {
      visibleSections: nextVisibleSections,
      flatResults: nextFlatResults,
      sectionStarts: nextSectionStarts,
    }
  }, [isBusy, isError, sections])
  const total = flatResults.length
  const rowHandlers = useMemo(
    () =>
      flatResults.map((result, flatIndex) => ({
        onSelect: () => onActiveIndexChange(flatIndex),
        onOpen: () => onOpenResult(result),
      })),
    [flatResults, onActiveIndexChange, onOpenResult],
  )
  const activeOptionId =
    activeIndex >= 0 && activeIndex < total
      ? `${resultsListId}-option-${activeIndex}`
      : undefined
  const hasCappedSection = visibleSections.some(
    (section) => section.results.length >= SECTION_RESULT_CAP,
  )
  const resultsLabel = `${total} ${plural(total, 'совпадение', 'совпадения', 'совпадений')}`
  const sectionsLabel = `${visibleSections.length} ${plural(visibleSections.length, 'раздел', 'раздела', 'разделов')}`
  const baseSummary = hasCappedSection
    ? `Показано ${resultsLabel} · ${sectionsLabel}`
    : `${resultsLabel} · ${sectionsLabel}`
  const summary = isBusy ? 'Ищем…' : baseSummary

  useEffect(() => {
    if (activeOptionId == null) return
    const scrollActiveOptionIntoView = () => {
      document.getElementById(activeOptionId)?.scrollIntoView?.({
        block: 'nearest',
        inline: 'nearest',
      })
    }
    scrollActiveOptionIntoView()
    window.addEventListener('resize', scrollActiveOptionIntoView)
    return () => window.removeEventListener('resize', scrollActiveOptionIntoView)
  }, [activeOptionId])

  const handleQueryChange = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      onQueryChange(event.target.value)
    },
    [onQueryChange],
  )

  const handleClear = useCallback(() => {
    onQueryChange('')
  }, [onQueryChange])

  const handleBackdropClick = (event: MouseEvent<HTMLDivElement>) => {
    if (event.target === event.currentTarget) onClose()
  }

  const handleTabTrap = (event: KeyboardEvent<HTMLDivElement>) => {
    const dialog = dialogRef.current
    if (dialog == null) return
    const focusable = Array.from(
      dialog.querySelectorAll<HTMLElement>(focusableSelector),
    ).filter((element) => element.offsetParent !== null)
    if (focusable.length === 0) return
    const first = focusable[0]
    const last = focusable[focusable.length - 1]
    const active = document.activeElement
    const outside = active == null || !dialog.contains(active)
    if (event.shiftKey && (active === first || outside)) {
      event.preventDefault()
      last.focus()
    } else if (!event.shiftKey && (active === last || outside)) {
      event.preventDefault()
      first.focus()
    }
  }

  const focusQueryInput = () => {
    const queryInput = dialogRef.current?.querySelector<HTMLInputElement>(
      'input[role="combobox"]',
    )
    if (queryInput != null && document.activeElement !== queryInput) {
      queryInput.focus()
    }
  }

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      if (total === 0) return
      onActiveIndexChange(activeIndex < 0 ? 0 : (activeIndex + 1) % total)
      focusQueryInput()
      return
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault()
      if (total === 0) return
      onActiveIndexChange(
        activeIndex < 0 ? total - 1 : (activeIndex - 1 + total) % total,
      )
      focusQueryInput()
      return
    }
    if (event.key === 'Enter') {
      if (event.defaultPrevented) return
      const target = event.target as HTMLElement | null
      const button = target?.closest('button') ?? null
      const isFilterChip =
        button?.hasAttribute('data-global-search-chip') ?? false
      const hasActiveResult = activeIndex >= 0 && activeIndex < total
      if (button != null && !isFilterChip) return
      if (isFilterChip && !hasActiveResult) return
      event.preventDefault()
      if (!hasActiveResult) return
      onOpenResult(flatResults[activeIndex])
      return
    }
    if (event.key === 'Tab') {
      handleTabTrap(event)
    }
  }

  return createPortal(
    <div
      ref={backdropRef}
      className={styles.backdrop}
      onClick={handleBackdropClick}
    >
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className={className ? `${styles.root} ${className}` : styles.root}
        onKeyDown={handleKeyDown}
      >
        <span className={styles.topEdge} aria-hidden="true" />
        <span className={styles.bottomEdge} aria-hidden="true" />

        <div className={styles.header}>
          <span className={styles.brandIcon}>
            <SearchGlyph size={14} />
          </span>
          <span className={styles.brandLabel}>ГЛОБАЛЬНЫЙ ПОИСК</span>
        </div>
        <MemoizedSearchKeycap className={styles.escKeycap} width={48} height={26} fontSize={10}>
          ESC
        </MemoizedSearchKeycap>
        <button
          type="button"
          className={styles.closeButton}
          aria-label="Закрыть поиск"
          onClick={onClose}
        >
          ×
        </button>
        <div className={styles.headerDivider} aria-hidden="true" />

        <h2 id={titleId} className={styles.title}>
          Поиск по штабу
        </h2>
        <p className={styles.subtitle}>
          Проекты, задачи и склады клана — в одном месте.
        </p>

        <div className={styles.searchField}>
          <MemoizedAppTextInput
            className={styles.searchInput}
            value={query}
            onChange={handleQueryChange}
            aria-label="Поиск по штабу"
            role="combobox"
            aria-autocomplete="list"
            aria-expanded={total > 0}
            aria-controls={resultsListId}
            aria-activedescendant={activeOptionId}
          />
          <span className={styles.fieldIcon} aria-hidden="true">
            <SearchGlyph size={24} />
          </span>
          {query !== '' ? (
            <button
              type="button"
              className={styles.clearButton}
              aria-label="Очистить запрос"
              onClick={handleClear}
            >
              ×
            </button>
          ) : null}
          <MemoizedSearchKeycap className={styles.ctrlKeycap} width={56} height={26} fontSize={10}>
            Ctrl K
          </MemoizedSearchKeycap>
          <span className={styles.fieldTopEdge} aria-hidden="true" />
          <span className={styles.fieldBottomEdge} aria-hidden="true" />
          <span className={styles.focusLine} aria-hidden="true" />
        </div>


        <div className={styles.chipsSlot}>
          <button
            type="button"
            className={styles.sectionsButton}
            aria-disabled="true"
            tabIndex={-1}
            disabled
          >
            Все разделы
          </button>
          <div className={styles.chips} role="group" aria-label="Фильтр по разделам">
            {chipOptions.map((option) => {
              const active = activeFilter === option.value
              return (
                <button
                  key={option.value}
                  type="button"
                  className={active ? `${styles.chip} ${styles.chipActive}` : styles.chip}
                  aria-pressed={active}
                  data-global-search-chip=""
                  onClick={() => onFilterChange(option.value)}
                >
                  {option.label}
                </button>
              )
            })}
          </div>
        </div>

        <div className={styles.resultsMeta}>
          <span className={styles.resultsLabel}>РЕЗУЛЬТАТЫ ПО РАЗДЕЛАМ</span>
          <span className={styles.resultsCount}>{summary}</span>
        </div>

        <div className={styles.resultsScroll}>
          <div
            id={resultsListId}
            className={styles.resultsList}
            role="listbox"
            aria-label="Результаты поиска"
          >
            {visibleSections.map((section, sectionIndex) => (
              <div
                key={section.id}
                className={styles.section}
                role="group"
                aria-label={section.title}
              >
                <div className={styles.sectionHeader} role="presentation">
                  <span className={styles.sectionTitle}>{section.title}</span>
                  {section.results.length >= SECTION_RESULT_CAP ? (
                    <span className={styles.sectionCapNote}>
                      Показаны первые 50 совпадений
                    </span>
                  ) : null}
                  <span className={styles.sectionCount}>{section.results.length}</span>
                </div>
                {section.results.map((result, localIndex) => {
                  const flatIndex = sectionStarts[sectionIndex] + localIndex
                  return (
                    <MemoizedSearchResultRow
                      key={result.id}
                      id={`${resultsListId}-option-${flatIndex}`}
                      kind={result.kind}
                      icon={result.glyph}
                      name={result.title}
                      description={result.description}
                      badge={result.badge}
                      meta={result.meta}
                      selected={flatIndex === activeIndex}
                      onSelect={rowHandlers[flatIndex]?.onSelect}
                      onOpen={rowHandlers[flatIndex]?.onOpen}
                    />
                  )
                })}
              </div>
            ))}
          </div>
          {isError ? (
            <div className={styles.emptyState} role="alert">
              {errorMessage?.trim()
                ? errorMessage
                : 'Не удалось выполнить поиск. Попробуйте ещё раз.'}
            </div>
          ) : isBusy ? (
            <div className={styles.emptyState} role="status">
              Ищем…
            </div>
          ) : total === 0 ? (
            <div className={styles.emptyState} role="status">
              {query.trim() === '' ? 'Введите запрос для поиска.' : 'Ничего не найдено'}
            </div>
          ) : null}
        </div>

        <div className={styles.footerDivider} aria-hidden="true" />
        <div className={styles.footer}>
          <MemoizedSearchKeycap className={styles.footerKey} width={24} height={24} fontSize={12}>
            ↑
          </MemoizedSearchKeycap>
          <MemoizedSearchKeycap className={styles.footerKeyNext} width={24} height={24} fontSize={12}>
            ↓
          </MemoizedSearchKeycap>
          <span className={styles.footerLabel}>Навигация</span>
          <MemoizedSearchKeycap className={styles.footerEnter} width={28} height={24} fontSize={14}>
            ↵
          </MemoizedSearchKeycap>
          <span className={styles.footerLabelNext}>Открыть</span>
        </div>
        <span className={styles.help}>↑↓ навигация · ↵ открыть · esc закрыть</span>
      </div>
    </div>,
    document.body,
  )
}

export default GlobalSearchDialog
