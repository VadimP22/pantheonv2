import { useEffect, useRef, useState } from 'react';
import type { ChangeEvent, KeyboardEvent, ReactNode } from 'react';
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx';
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx';
import { useItemLocalization } from '../../../features/localization/hooks/useItemLocalization.ts';
import { useItemCompletions } from '../hooks/useItemCompletions.ts';
import { useDebounce } from '../../../shared/lib/useDebounce.ts';
import styles from './ItemPicker.module.css';

/** Пропсы компонента ItemPicker. */
interface ItemPickerProps {
  /** Выбранный item_id; null — ничего не выбрано. */
  value: string | null;
  /** Вызывается ТОЛЬКО при клике по пункту списка. Никогда при вводе/очистке/blur. */
  onChange: (itemId: string | null) => void;
  /** Подсказка в пустом поле. По умолчанию — "Название предмета…". */
  placeholder?: string;
  /** Дополнительный CSS-класс на корневом span. */
  className?: string;
  /** Если true — поле неактивно, список не открывается, имя выбранного предмета показывается. */
  disabled?: boolean;
}

function sanitizeItemId(itemId: string): string {
  return 'item-picker-option-' + itemId.replace(/[^A-Za-z0-9_-]/g, '_')
}

function ItemPickerRow({ itemId, index, activeIndex, onSelect }: { itemId: string; index: number; activeIndex: number; onSelect: () => void }) {
  const { data: loc } = useItemLocalization(itemId);
  const name = loc?.item_name ?? itemId;
  const rowId = sanitizeItemId(itemId);
  const isActive = activeIndex === index;
  return (
    <div
      id={rowId}
      role="option"
      className={`${styles.item} ${isActive ? styles.itemHighlighted : ''}`}
      onPointerDown={(e) => { e.preventDefault(); onSelect(); }}
    >
      <AppMinecraftIcon name={itemId} size={16} />
      <span className={styles.itemName}>{name}</span>
    </div>
  );
}

export function ItemPicker({
  value,
  onChange,
  placeholder = 'Название предмета…',
  className,
  disabled,
}: ItemPickerProps) {
  const [draft, setDraft] = useState('');
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(-1);
  const rootRef = useRef<HTMLSpanElement>(null);

  // open=true — показываем ввод (печать никогда не игнорируется при value!==null);
  // open=false — показываем value (item id) при value!==null, иначе пусто.
  const displayValue = draft;

  const debouncedQuery = useDebounce(draft, 200);
  const trimmedQuery = debouncedQuery.trim();
  const activeQuery = open ? trimmedQuery : '';
  const { data, isPending, isError, isSuccess } = useItemCompletions(activeQuery, 10);
  const items = data?.items ?? [];

  const handleInputChange = (e: ChangeEvent<HTMLInputElement>) => {
    const next = e.target.value;
    setDraft(next);
    setOpen(next.trim() !== '' && !disabled);
  };

  const handleBlur = () => {
    setOpen(false);
    setDraft(value ?? '');
    setActiveIndex(-1);
  };

  const handleItemClick = (itemId: string) => {
    onChange(itemId);
    setOpen(false);
    setActiveIndex(-1);
    setDraft(itemId);
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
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
  }

  // Сброс activeIndex при изменении items (новый запрос).
  useEffect(() => {
    if (activeIndex >= items.length) {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setActiveIndex(-1)
    }
  }, [items, activeIndex])

  // Click-outside (D2: disable ставим на строку useEffect, если правило сработает)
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
              index={index}
              activeIndex={activeIndex}
              onSelect={() => handleItemClick(itemId)}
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
}

export default ItemPicker;
