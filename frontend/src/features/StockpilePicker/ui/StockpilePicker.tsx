import { memo, useCallback, useEffect, useId, useMemo, useRef, useState } from 'react'
import type { ChangeEvent, FocusEvent, KeyboardEvent, MouseEvent } from 'react'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import type { GlobalSearchResultDTO } from '../../../shared/generated/dto.ts'
import { useStockpileSearch } from '../hooks/useStockpileSearch.ts'
import styles from './StockpilePicker.module.css'

interface SelectedStockpile {
  id: string
  title: string
  glyph: string
}

type PickerOption =
  | { kind: 'none' }
  | { kind: 'stockpile'; result: GlobalSearchResultDTO }

const NONE_OPTION: PickerOption = { kind: 'none' }
const DEFAULT_PLACEHOLDER = 'Выберите склад…'
const EMPTY_RESULTS: GlobalSearchResultDTO[] = []

function normalizeGlyph(glyph: string | undefined): string | undefined {
  const trimmed = glyph?.trim() ?? ''
  return trimmed === '' ? undefined : trimmed
}

export interface StockpilePickerProps {
  value: string | null
  onChange: (stockpileId: string | null) => void
  optional?: boolean
  placeholder?: string
  className?: string
  disabled?: boolean
  invalid?: boolean
  ariaLabel?: string
  ariaDescribedBy?: string
  valueTitle?: string
}

const StockpilePickerRow = memo(function StockpilePickerRow({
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
  const iconGlyph =
    option.kind === 'stockpile'
      ? normalizeGlyph(option.result.glyph)
      : undefined

  return (
    <div
      id={optionId}
      role="option"
      aria-selected={selected}
      className={
        isActive ? `${styles.item} ${styles.itemHighlighted}` : styles.item
      }
      onPointerDown={(event) => {
        event.preventDefault()
        if (event.button !== 0) return
        onSelect(option)
      }}
    >
      <span className={styles.itemIconSlot}>
        {iconGlyph != null && (
          <span data-testid="stockpile-picker-option-icon">
            <AppMinecraftIcon name={iconGlyph} size={16} />
          </span>
        )}
      </span>
      <span className={styles.itemName}>
        {option.kind === 'none' ? 'Без склада' : option.result.title}
      </span>
    </div>
  )
})

export const StockpilePicker = memo(function StockpilePicker({
  value,
  onChange,
  optional = false,
  placeholder = DEFAULT_PLACEHOLDER,
  className,
  disabled = false,
  invalid = false,
  ariaLabel,
  ariaDescribedBy,
  valueTitle,
}: StockpilePickerProps) {
  const [selected, setSelected] = useState<SelectedStockpile | null>(null)
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState('')
  const [open, setOpen] = useState(false)
  const [activeIndex, setActiveIndex] = useState(-1)
  const rootRef = useRef<HTMLSpanElement>(null)
  const previousValueRef = useRef(value)
  const selectAfterRenderRef = useRef(false)
  const baseId = useId()
  const listboxId = `${baseId}-listbox`

  const selectedForValue =
    value != null && value !== '' && selected != null && selected.id === value
      ? selected
      : null
  const displayedValue = editing
    ? draft
    : (selectedForValue?.title ??
      (valueTitle !== undefined ? valueTitle : (value ?? '')))
  const displayedGlyph = editing
    ? undefined
    : normalizeGlyph(selectedForValue?.glyph)
  const searchText = open && editing && !disabled ? draft : ''
  const {
    options: results,
    isLoading,
    isError,
    isSuccess,
  } = useStockpileSearch(searchText, open && !disabled)
  const stableResults = results.length === 0 ? EMPTY_RESULTS : results
  const activeSearch = searchText.trim() !== ''
  const showDropdown = open && !disabled

  const resultOptions = useMemo<PickerOption[]>(
    () =>
      stableResults.map((result) => ({
        kind: 'stockpile',
        result,
      })),
    [stableResults],
  )

  const currentResultOption = useMemo<PickerOption | null>(() => {
    if (value == null || value === '') return null
    const found = resultOptions.find(
      (option) => option.kind === 'stockpile' && option.result.id === value,
    )
    if (found != null) return found
    if (activeSearch) return null
    const title = selectedForValue?.title ?? valueTitle ?? value
    if (title === '') return null
    return {
      kind: 'stockpile',
      result: {
        id: value,
        kind: 'stockpile',
        glyph: selected?.glyph ?? '',
        title,
        description: '',
        meta: '',
      },
    }
  }, [
    activeSearch,
    resultOptions,
    selected?.glyph,
    selectedForValue?.title,
    value,
    valueTitle,
  ])

  const otherResultOptions = useMemo<PickerOption[]>(
    () =>
      resultOptions.filter(
        (option) => option.kind === 'stockpile' && option.result.id !== value,
      ),
    [resultOptions, value],
  )

  const pickerOptions = useMemo<PickerOption[]>(
    () => [
      ...(optional ? [NONE_OPTION] : []),
      ...(currentResultOption != null ? [currentResultOption] : []),
      ...otherResultOptions,
    ],
    [optional, currentResultOption, otherResultOptions],
  )

  const hasListbox = showDropdown && pickerOptions.length > 0
  const validActiveIndex =
    activeIndex >= 0 && activeIndex < pickerOptions.length ? activeIndex : -1
  const activeOptionId =
    showDropdown && validActiveIndex >= 0
      ? `${baseId}-option-${validActiveIndex}`
      : undefined

  useEffect(() => {
    if (previousValueRef.current === value) return
    previousValueRef.current = value
    setEditing(false)
    setDraft('')
    setOpen(false)
    setActiveIndex(-1)
  }, [value])

  useEffect(() => {
    if (activeIndex >= pickerOptions.length) {
      setActiveIndex(-1)
    }
  }, [activeIndex, pickerOptions.length])

  useEffect(() => {
    if (!selectAfterRenderRef.current) return
    selectAfterRenderRef.current = false
    const input = rootRef.current?.querySelector('input')
    if (input != null && document.activeElement === input) {
      input.select()
    }
  }, [displayedValue, editing, open])

  useEffect(() => {
    if (activeOptionId == null) return
    document
      .getElementById(activeOptionId)
      ?.scrollIntoView?.({ block: 'nearest' })
  }, [activeOptionId])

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

  const selectOption = useCallback(
    (option: PickerOption) => {
      if (option.kind === 'none') {
        selectAfterRenderRef.current = false
        setSelected(null)
        onChange(null)
      } else {
        selectAfterRenderRef.current = true
        setSelected({
          id: option.result.id,
          title: option.result.title,
          glyph: option.result.glyph,
        })
        onChange(option.result.id)
      }
      setEditing(false)
      setDraft('')
      setOpen(false)
      setActiveIndex(-1)
    },
    [onChange],
  )

  const handleInputChange = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      const next = event.target.value
      setEditing(true)
      setDraft(next)
      setActiveIndex(-1)
      setOpen(!disabled)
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

  const handleKeyDown = useCallback(
    (event: KeyboardEvent<HTMLInputElement>) => {
      if (disabled) return

      if (event.key === 'Tab') {
        if (open || editing) {
          closeAndReset()
        }
        return
      }

      if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        if (!showDropdown) return
        event.preventDefault()
        if (pickerOptions.length === 0) return
        setActiveIndex((prev) => {
          const current =
            prev >= 0 && prev < pickerOptions.length ? prev : -1
          if (event.key === 'ArrowDown') {
            return current < 0 ? 0 : (current + 1) % pickerOptions.length
          }
          return current < 0
            ? pickerOptions.length - 1
            : (current - 1 + pickerOptions.length) % pickerOptions.length
        })
        return
      }

      if (event.key === 'Enter') {
        if (!showDropdown) return
        event.preventDefault()
        if (validActiveIndex >= 0) {
          const option = pickerOptions[validActiveIndex]
          if (option != null) selectOption(option)
        }
        return
      }

      if (event.key === 'Escape') {
        if (!open && !editing) return
        event.preventDefault()
        const restoredValue = selectedForValue?.title ?? valueTitle ?? value ?? ''
        if (restoredValue !== '') {
          selectAfterRenderRef.current = true
        }
        closeAndReset()
      }
    },
    [
      disabled,
      showDropdown,
      pickerOptions,
      validActiveIndex,
      selectOption,
      closeAndReset,
      open,
      editing,
      selectedForValue,
      value,
      valueTitle,
    ],
  )

  const rootClassName = className ? `${styles.root} ${className}` : styles.root
  const inputClassName = displayedGlyph != null ? styles.inputWithIcon : undefined

  return (
    <span ref={rootRef} className={rootClassName}>
      <span className={styles.field}>
        {displayedGlyph != null && (
          <span
            className={styles.fieldIcon}
            aria-hidden="true"
            data-testid="stockpile-picker-icon"
          >
            <AppMinecraftIcon name={displayedGlyph} size={16} />
          </span>
        )}
        <AppTextInput
          className={inputClassName}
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
          aria-label={ariaLabel}
          aria-autocomplete="list"
          aria-expanded={showDropdown}
          aria-controls={hasListbox ? listboxId : undefined}
          aria-activedescendant={activeOptionId}
          aria-invalid={invalid || undefined}
          aria-describedby={ariaDescribedBy}
          autoComplete="off"
        />
      </span>
      {showDropdown && (
        <div className={styles.dropdown}>
          {pickerOptions.length > 0 && (
            <div
              id={listboxId}
              role="listbox"
              className={styles.list}
              aria-label={ariaLabel}
            >
              {pickerOptions.map((option, index) => {
                const isChosen =
                  option.kind === 'none'
                    ? value == null || value === ''
                    : option.result.id === value
                return (
                  <StockpilePickerRow
                    key={
                      option.kind === 'none'
                        ? 'none'
                        : `stockpile-${option.result.id}`
                    }
                    option={option}
                    optionId={`${baseId}-option-${index}`}
                    isActive={index === validActiveIndex}
                    selected={isChosen}
                    onSelect={selectOption}
                  />
                )
              })}
            </div>
          )}
          {isLoading && (
            <div className={styles.statusLine} role="status">
              Поиск…
            </div>
          )}
          {isError && (
            <div className={styles.statusLine} role="status">
              Не удалось загрузить список
            </div>
          )}
          {isSuccess && results.length === 0 && (
            <div className={styles.statusLine} role="status">
              Ничего не найдено
            </div>
          )}
        </div>
      )}
    </span>
  )
})

export default StockpilePicker
