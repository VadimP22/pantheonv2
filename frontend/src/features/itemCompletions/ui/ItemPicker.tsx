import { memo, useCallback, useEffect, useId, useMemo, useRef, useState } from 'react'
import type { ChangeEvent, KeyboardEvent, ReactNode } from 'react'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import { useItemCompletions } from '../hooks/useItemCompletions.ts'
import { useDebounce } from '../../../shared/lib/useDebounce.ts'
import styles from './ItemPicker.module.css'

interface ItemPickerProps {
  value: string | null
  onChange: (itemId: string | null) => void
  placeholder?: string
  className?: string
  disabled?: boolean
}

function sanitizeIdPart(value: string): string {
  return value.replace(/[^A-Za-z0-9_-]/g, '_')
}

function rowIdFor(baseId: string, itemId: string): string {
  return `${baseId}-option-${sanitizeIdPart(itemId)}`
}

function findKnownItem(
  normalizedDraft: string,
  items: string[],
  itemNames: Record<string, string> | undefined,
): string | null {
  const needle = normalizedDraft.trim().toLowerCase()
  if (needle === '') return null
  const idMatch = items.find((itemId) => itemId.trim().toLowerCase() === needle)
  if (idMatch != null) return idMatch
  return (
    items.find(
      (itemId) => (itemNames?.[itemId] ?? '').trim().toLowerCase() === needle,
    ) ?? null
  )
}

interface ItemPickerRowProps {
  id: string
  itemId: string
  name: string
  active: boolean
  selected: boolean
  onSelect: (itemId: string) => void
}

const ItemPickerRow = memo(function ItemPickerRow({
  id,
  itemId,
  name,
  active,
  selected,
  onSelect,
}: ItemPickerRowProps) {
  return (
    <div
      id={id}
      role="option"
      aria-selected={selected}
      className={`${styles.item} ${active ? styles.itemHighlighted : ''}`}
      onPointerDown={(e) => {
        e.preventDefault()
        onSelect(itemId)
      }}
    >
      <AppMinecraftIcon name={itemId} size={16} />
      <span className={styles.itemName}>{name}</span>
    </div>
  )
})

export const ItemPicker = memo(function ItemPicker({
  value,
  onChange,
  placeholder = 'Название предмета…',
  className,
  disabled,
}: ItemPickerProps) {
  const [draft, setDraft] = useState(value ?? '')
  const [open, setOpen] = useState(false)
  const [activeIndex, setActiveIndex] = useState(-1)
  const [invalid, setInvalid] = useState(false)
  const [queryActive, setQueryActive] = useState(false)
  const [pendingValidation, setPendingValidation] = useState<string | null>(null)
  const rootRef = useRef<HTMLSpanElement>(null)
  const previousValueRef = useRef(value)
  const invalidRef = useRef(false)
  const confirmedValueRef = useRef<string | null>(null)
  const baseId = useId().replace(/[^A-Za-z0-9_-]/g, '_')
  const listboxId = `${baseId}-listbox`
  const errorId = `${baseId}-error`

  const setInvalidState = useCallback((next: boolean) => {
    invalidRef.current = next
    setInvalid(next)
  }, [])

  const debouncedQuery = useDebounce(draft, 200)
  const trimmedQuery = debouncedQuery.trim()
  const isDebouncePending =
    draft.trim().toLowerCase() !== trimmedQuery.toLowerCase()
  const completionQuery =
    !isDebouncePending && (open || queryActive) ? trimmedQuery : ''
  const { data, isPending, isError, isSuccess, isPlaceholderData } = useItemCompletions(completionQuery, 10)
  const items = useMemo(() => data?.items ?? [], [data])
  const itemNames = data?.item_names
  const normalizedDraft = draft.trim()
  const draftMatchesQuery =
    !isDebouncePending &&
    normalizedDraft !== '' &&
    normalizedDraft.toLowerCase() === trimmedQuery.toLowerCase() &&
    completionQuery !== ''
  const freshCompletionReady =
    draftMatchesQuery && !isPlaceholderData && !isPending && isSuccess
  const freshCompletionError =
    draftMatchesQuery && !isPlaceholderData && isError
  const isStaleData = isDebouncePending || isPlaceholderData || isError
  const isStaleDataRef = useRef(isStaleData)
  isStaleDataRef.current = isStaleData
  const actionableItems = useMemo(
    () => (isStaleData ? [] : items),
    [isStaleData, items],
  )

  useEffect(() => {
    if (previousValueRef.current === value) return
    previousValueRef.current = value
    if (value !== confirmedValueRef.current) {
      confirmedValueRef.current = null
    }
    setPendingValidation(null)
    setQueryActive(false)
    if (value === null && invalidRef.current) return
    setDraft(value ?? '')
    setInvalidState(false)
  }, [value, setInvalidState])

  const handleInputChange = useCallback(
    (e: ChangeEvent<HTMLInputElement>) => {
      const next = e.target.value
      setDraft(next)
      setInvalidState(false)
      setOpen(next.trim() !== '' && !disabled)
      setQueryActive(next.trim() !== '')
      setActiveIndex(-1)
      setPendingValidation(null)
    },
    [disabled, setInvalidState],
  )

  const selectItem = useCallback(
    (itemId: string) => {
      if (isStaleDataRef.current) return
      confirmedValueRef.current = itemId
      onChange(itemId)
      setDraft(itemId)
      setOpen(false)
      setActiveIndex(-1)
      setInvalidState(false)
      setPendingValidation(null)
      setQueryActive(false)
    },
    [onChange, setInvalidState],
  )

  const handleBlur = useCallback(() => {
    setOpen(false)
    setActiveIndex(-1)
    if (normalizedDraft === '') {
      confirmedValueRef.current = null
      setInvalidState(true)
      setPendingValidation(null)
      setQueryActive(false)
      if (value !== null) onChange(null)
      return
    }
    const confirmedValue = confirmedValueRef.current
    if (
      confirmedValue != null &&
      normalizedDraft.toLowerCase() === confirmedValue.trim().toLowerCase()
    ) {
      setInvalidState(false)
      setDraft(value ?? confirmedValue)
      setPendingValidation(null)
      setQueryActive(false)
      return
    }
    if (freshCompletionReady) {
      setPendingValidation(null)
      setQueryActive(false)
      const matchedId = findKnownItem(normalizedDraft, items, itemNames)
      if (matchedId != null) {
        confirmedValueRef.current = matchedId
        setInvalidState(false)
        setDraft(matchedId)
        if (matchedId !== value) onChange(matchedId)
        return
      }
      confirmedValueRef.current = null
      setInvalidState(true)
      if (value !== null) onChange(null)
      return
    }
    if (freshCompletionError) {
      setPendingValidation(null)
      setQueryActive(false)
      confirmedValueRef.current = null
      setInvalidState(true)
      if (value !== null) onChange(null)
      return
    }
    setPendingValidation(normalizedDraft)
    setQueryActive(true)
  }, [
    normalizedDraft,
    freshCompletionReady,
    freshCompletionError,
    items,
    itemNames,
    value,
    onChange,
    setInvalidState,
  ])

  useEffect(() => {
    if (pendingValidation == null) return
    if (
      normalizedDraft === '' ||
      normalizedDraft.toLowerCase() !== pendingValidation.toLowerCase()
    ) {
      return
    }
    if (!draftMatchesQuery) return
    if (freshCompletionError) {
      setPendingValidation(null)
      setQueryActive(false)
      confirmedValueRef.current = null
      setInvalidState(true)
      if (value !== null) onChange(null)
      return
    }
    if (!freshCompletionReady) return
    setPendingValidation(null)
    setQueryActive(false)
    const matchedId = findKnownItem(normalizedDraft, items, itemNames)
    if (matchedId != null) {
      confirmedValueRef.current = matchedId
      setInvalidState(false)
      setDraft(matchedId)
      if (matchedId !== value) onChange(matchedId)
      return
    }
    confirmedValueRef.current = null
    setInvalidState(true)
    if (value !== null) onChange(null)
  }, [
    pendingValidation,
    normalizedDraft,
    draftMatchesQuery,
    freshCompletionError,
    freshCompletionReady,
    items,
    itemNames,
    value,
    onChange,
    setInvalidState,
  ])

  const handleKeyDown = useCallback(
    (e: KeyboardEvent<HTMLInputElement>) => {
      if (disabled) return

      switch (e.key) {
        case 'Tab': {
          if (open) {
            setOpen(false)
            setActiveIndex(-1)
          }
          break
        }
        case 'ArrowDown': {
          if (!open) return
          e.preventDefault()
          if (actionableItems.length === 0) return
          setActiveIndex((prev) =>
            prev >= actionableItems.length - 1 ? 0 : prev + 1,
          )
          break
        }
        case 'ArrowUp': {
          if (!open) return
          e.preventDefault()
          if (actionableItems.length === 0) return
          setActiveIndex((prev) => {
            if (prev >= actionableItems.length) return actionableItems.length - 1
            return prev <= 0 ? actionableItems.length - 1 : prev - 1
          })
          break
        }
        case 'Enter': {
          if (!open) return
          e.preventDefault()
          if (activeIndex >= 0 && actionableItems.length > activeIndex) {
            const itemId = actionableItems[activeIndex]
            if (itemId != null) selectItem(itemId)
          }
          break
        }
        case 'Escape': {
          if (!open) return
          e.preventDefault()
          setOpen(false)
          setActiveIndex(-1)
          break
        }
      }
    },
    [activeIndex, actionableItems, disabled, open, selectItem],
  )

  useEffect(() => {
    if (isStaleData && activeIndex !== -1) {
      setActiveIndex(-1)
      return
    }
    if (activeIndex >= actionableItems.length) {
      setActiveIndex(-1)
    }
  }, [actionableItems, activeIndex, isStaleData])

  useEffect(() => {
    if (!open) return
    const onPointer = (e: Event) => {
      const target = e.target as Node | null
      if (rootRef.current && target && !rootRef.current.contains(target)) {
        setOpen(false)
        setActiveIndex(-1)
      }
    }
    document.addEventListener('pointerdown', onPointer)
    return () => document.removeEventListener('pointerdown', onPointer)
  }, [open])

  const showDropdown = open && draft.trim() !== '' && !disabled
  const hasListbox = showDropdown && actionableItems.length > 0
  const activeItemId =
    hasListbox && activeIndex >= 0 && actionableItems.length > activeIndex
      ? actionableItems[activeIndex]
      : undefined
  const activeDescendant =
    activeItemId != null ? rowIdFor(baseId, activeItemId) : undefined

  let dropdownContent: ReactNode = null
  if (showDropdown) {
    if (
      isDebouncePending ||
      isPlaceholderData ||
      (isPending && actionableItems.length === 0)
    ) {
      dropdownContent = <div className={styles.statusLine}>Поиск…</div>
    } else if (isError) {
      dropdownContent = <div className={styles.statusLine}>Не удалось загрузить список</div>
    } else if (isSuccess && actionableItems.length === 0) {
      dropdownContent = <div className={styles.statusLine}>Ничего не найдено</div>
    } else if (actionableItems.length > 0) {
      dropdownContent = (
        <div className={styles.dropdown} role="listbox" id={listboxId}>
          {actionableItems.map((itemId, index) => (
            <ItemPickerRow
              key={itemId}
              id={rowIdFor(baseId, itemId)}
              itemId={itemId}
              name={itemNames?.[itemId] ?? itemId}
              active={activeIndex === index}
              selected={value === itemId}
              onSelect={selectItem}
            />
          ))}
        </div>
      )
    }
  }

  return (
    <span ref={rootRef} className={`${styles.root} ${className ?? ''}`}>
      <AppTextInput
        value={draft}
        onChange={handleInputChange}
        onBlur={handleBlur}
        onKeyDown={handleKeyDown}
        placeholder={placeholder}
        disabled={disabled}
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={showDropdown}
        aria-controls={hasListbox ? listboxId : undefined}
        aria-activedescendant={activeDescendant}
        aria-invalid={invalid || undefined}
        aria-describedby={invalid ? errorId : undefined}
      />
      {invalid && (
        <span id={errorId} className={styles.error} role="alert">
          Выберите предмет из списка
        </span>
      )}
      {showDropdown && dropdownContent}
    </span>
  )
})

export default ItemPicker
