import { memo, useCallback, useEffect, useMemo, useRef, useState } from 'react'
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

function sanitizeItemId(itemId: string): string {
  return 'item-picker-option-' + itemId.replace(/[^A-Za-z0-9_-]/g, '_')
}

interface ItemPickerRowProps {
  itemId: string
  name: string
  active: boolean
  onSelect: (itemId: string) => void
}

const ItemPickerRow = memo(function ItemPickerRow({
  itemId,
  name,
  active,
  onSelect,
}: ItemPickerRowProps) {
  const rowId = sanitizeItemId(itemId)
  return (
    <div
      id={rowId}
      role="option"
      className={`${styles.item} ${active ? styles.itemHighlighted : ''}`}
      onPointerDown={(e) => { e.preventDefault(); onSelect(itemId); }}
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
  const rootRef = useRef<HTMLSpanElement>(null)
  const previousValueRef = useRef(value)

  const displayValue = draft

  const debouncedQuery = useDebounce(draft, 200)
  const trimmedQuery = debouncedQuery.trim()
  const activeQuery = open ? trimmedQuery : ''
  const { data, isPending, isError, isSuccess } = useItemCompletions(activeQuery, 10)
  const items = useMemo(() => data?.items ?? [], [data])
  const itemNames = data?.item_names

  useEffect(() => {
    if (previousValueRef.current === value) return
    previousValueRef.current = value
    setDraft(value ?? '')
  }, [value])

  const handleInputChange = useCallback((e: ChangeEvent<HTMLInputElement>) => {
    const next = e.target.value;
    setDraft(next);
    setOpen(next.trim() !== '' && !disabled);
  }, [disabled])

  const handleBlur = useCallback(() => {
    setOpen(false);
    setDraft(value ?? '');
    setActiveIndex(-1);
  }, [value])

  const handleItemClick = useCallback((itemId: string) => {
    onChange(itemId);
    setOpen(false);
    setActiveIndex(-1);
    setDraft(itemId);
  }, [onChange])

  const handleKeyDown = useCallback((e: KeyboardEvent<HTMLInputElement>) => {
    if (disabled) return

    switch (e.key) {
      case 'Tab': {
        if (open && trimmedQuery !== '' && items.length >= 1) {
          e.preventDefault()
          onChange(items[0])
          setOpen(false)
          setActiveIndex(-1)
          setDraft(items[0])
        }
        break
      }
      case 'ArrowDown': {
        if (!open) return
        e.preventDefault()
        if (items.length === 0) return
        setActiveIndex(prev => prev >= items.length - 1 ? 0 : prev + 1)
        break
      }
      case 'ArrowUp': {
        if (!open) return
        e.preventDefault()
        if (items.length === 0) return
        setActiveIndex(prev => {
          if (prev >= items.length) return items.length - 1
          return prev <= 0 ? items.length - 1 : prev - 1
        })
        break
      }
      case 'Enter': {
        if (!open) return
        e.preventDefault()
        if (activeIndex >= 0 && items.length > activeIndex) {
          const itemId = items[activeIndex]
          onChange(itemId)
          setOpen(false)
          setActiveIndex(-1)
          setDraft(itemId)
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
  }, [activeIndex, disabled, items, onChange, open, trimmedQuery])

  useEffect(() => {
    if (activeIndex >= items.length) {
      setActiveIndex(-1)
    }
  }, [items, activeIndex])

  useEffect(() => {
    if (!open) return;
    const onPointer = (e: Event) => {
      const target = e.target as Node | null;
      if (rootRef.current && target && !rootRef.current.contains(target)) {
        setOpen(false);
        setActiveIndex(-1);
      }
    };
    document.addEventListener('pointerdown', onPointer);
    return () => document.removeEventListener('pointerdown', onPointer);
  }, [open]);

  const showDropdown = open && trimmedQuery !== '' && !disabled;

  let dropdownContent: ReactNode = null;
  if (showDropdown) {
    if (isPending && items.length === 0) {
      dropdownContent = <div className={styles.statusLine}>Поиск…</div>;
    } else if (isError) {
      dropdownContent = <div className={styles.statusLine}>Не удалось загрузить список</div>;
    } else if (isSuccess && items.length === 0) {
      dropdownContent = <div className={styles.statusLine}>Ничего не найдено</div>;
    } else if (items.length > 0) {
      dropdownContent = (
        <div className={styles.dropdown} role="listbox" id="item-picker-dropdown">
          {items.map((itemId, index) => (
            <ItemPickerRow
              key={itemId}
              itemId={itemId}
              name={itemNames?.[itemId] ?? itemId}
              active={activeIndex === index}
              onSelect={handleItemClick}
            />
          ))}
        </div>
      );
    }
  }

  return (
    <span ref={rootRef} className={`${styles.root} ${className ?? ''}`}>
      <AppTextInput
        value={displayValue}
        onChange={handleInputChange}
        onBlur={handleBlur}
        onKeyDown={handleKeyDown}
        placeholder={placeholder}
        disabled={disabled}
        role="combobox"
        aria-expanded={open && showDropdown}
        aria-activedescendant={
          activeIndex >= 0 && items.length > activeIndex
            ? sanitizeItemId(items[activeIndex])
            : undefined
        }
        aria-controls={showDropdown ? 'item-picker-dropdown' : undefined}
      />
      {showDropdown && dropdownContent}
    </span>
  );
})

export default ItemPicker;
