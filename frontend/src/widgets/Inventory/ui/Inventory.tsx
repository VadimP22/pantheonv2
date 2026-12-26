import { memo, useCallback, useEffect, useMemo, useState } from 'react'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import AppOverflowTitle from '../../../shared/AppOverflowTitle/ui/AppOverflowTitle.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import InventorySlotWithItem from '../../../entities/InventoryComponents/ui/InventorySlotWithItem.tsx'
import { useStockpileResources } from '../../../features/Stockpile/hooks/useStockpileResources.ts'
import { formatItemStacks } from '../../../features/Stockpile/lib/formatItemStacks.ts'
import { useDebounce } from '../../../shared/lib/useDebounce.ts'
import { useItemLocalization } from '../../../features/localization/hooks/useItemLocalization.ts'
import type { StockpileResourceDTO } from '../../../shared/generated/dto.ts'
import styles from './Inventory.module.css'

export interface InventoryItem {
  itemId: string
  count: number
}

export interface InventoryProps {
  stockpileId: number
  pageSize?: number
  className?: string
  onDeposit?: (itemId: string) => void
  onWithdraw?: (itemId: string) => void
}

interface InventorySearchProps {
  onQueryChange: (query: string) => void
}

const InventorySearch = memo(function InventorySearch({
  onQueryChange,
}: InventorySearchProps) {
  const [searchInput, setSearchInput] = useState('')
  const debouncedQuery = useDebounce(searchInput, 200)
  const trimmedQuery = debouncedQuery.trim()

  useEffect(() => {
    onQueryChange(trimmedQuery)
  }, [trimmedQuery, onQueryChange])

  return (
    <AppTextInput
      className={styles.search}
      placeholder="⌕  Название ресурса..."
      aria-label="Поиск предмета"
      value={searchInput}
      onChange={(event) => setSearchInput(event.target.value)}
    />
  )
})

interface InventoryGridCellProps {
  item?: InventoryItem
  selected: boolean
  onToggle: (itemId: string) => void
}

const InventoryGridCell = memo(function InventoryGridCell({
  item,
  selected,
  onToggle,
}: InventoryGridCellProps) {
  const handleClick = useCallback(() => {
    if (item != null) onToggle(item.itemId)
  }, [item, onToggle])

  return (
    <InventorySlotWithItem
      itemId={item?.itemId}
      count={item?.count}
      selected={selected}
      onClick={item != null ? handleClick : undefined}
      ariaLabel={item != null ? `${item.itemId}, ${item.count} шт.` : undefined}
    />
  )
})

interface InventoryGridProps {
  pageItems: InventoryItem[]
  pageSize: number
  selectedItemId: string | null
  onToggle: (itemId: string) => void
}

const InventoryGrid = memo(function InventoryGrid({
  pageItems,
  pageSize,
  selectedItemId,
  onToggle,
}: InventoryGridProps) {
  return (
    <div className={styles.grid} role="group" aria-label="Предметы склада">
      {Array.from({ length: pageSize }, (_, index) => {
        const item = pageItems[index]
        return (
          <InventoryGridCell
            key={index}
            item={item}
            selected={item?.itemId === selectedItemId}
            onToggle={onToggle}
          />
        )
      })}
    </div>
  )
})

interface InventoryDetailProps {
  selectedItem: InventoryItem | null
  onDeposit?: (itemId: string) => void
  onWithdraw?: (itemId: string) => void
}

const InventoryDetail = memo(function InventoryDetail({
  selectedItem,
  onDeposit,
  onWithdraw,
}: InventoryDetailProps) {
  const { data: localization, isPending: isLocPending } = useItemLocalization(
    selectedItem?.itemId ?? null,
  )
  const selectedItemName = isLocPending
    ? 'загрузка...'
    : (localization?.item_name ?? selectedItem?.itemId ?? '')
  const handleDeposit = useCallback(() => {
    if (selectedItem) onDeposit?.(selectedItem.itemId)
  }, [selectedItem, onDeposit])
  const handleWithdraw = useCallback(() => {
    if (selectedItem) onWithdraw?.(selectedItem.itemId)
  }, [selectedItem, onWithdraw])

  return (
    <AppCard className={styles.detail} aria-label="Выбранный предмет">
      {selectedItem ? (
        <div className={styles.detailColumn}>
          <div className={styles.detailIcon}>
            <AppMinecraftIcon name={selectedItem.itemId} size={48} />
          </div>

          <AppOverflowTitle className={styles.detailTitle}>{selectedItemName}</AppOverflowTitle>
          <AppText className={styles.detailId}>{selectedItem.itemId}</AppText>

          <AppTitle className={styles.detailQty}>{selectedItem.count}</AppTitle>
          <AppText className={styles.detailStacks}>
            {formatItemStacks(selectedItem.count)}
          </AppText>

          <div className={styles.detailActions}>
            <AppButton disabled={!selectedItem} onClick={handleWithdraw}>
              {'Списать'}
            </AppButton>
            <AppButton disabled={!selectedItem} onClick={handleDeposit}>
              {'Внести'}
            </AppButton>
          </div>
        </div>
      ) : null}
    </AppCard>
  )
})

export function Inventory({
  stockpileId,
  pageSize = 27,
  className,
  onDeposit,
  onWithdraw,
}: InventoryProps) {
  const fullQuery = useStockpileResources(stockpileId)
  const [trimmedQuery, setTrimmedQuery] = useState('')
  const [page, setPage] = useState(1)
  const [selectedItemId, setSelectedItemId] = useState<string | null>(null)
  const searchQuery = useStockpileResources(stockpileId, trimmedQuery)
  const isSearchActive = trimmedQuery !== ''
  const activeQuery = isSearchActive ? searchQuery : fullQuery
  const handleQueryChange = useCallback((nextQuery: string) => {
    setTrimmedQuery(nextQuery)
    setPage(1)
  }, [])
  const handleToggleItem = useCallback((itemId: string) => {
    setSelectedItemId((current) => (current === itemId ? null : itemId))
  }, [])
  const handleRetry = useCallback(() => {
    void activeQuery.refetch()
  }, [activeQuery])

  const fullItems = useMemo<StockpileResourceDTO[]>(
    () => fullQuery.data ?? [],
    [fullQuery.data],
  )
  const hasCounts = fullQuery.data !== undefined
  const countsLabel = useMemo(() => {
    const itemTypeCount = fullItems.length
    const itemTotalCount = fullItems.reduce((sum, resource) => sum + resource.item_count, 0)
    return `${itemTypeCount} видов · ${itemTotalCount.toLocaleString('ru-RU')} предметов`
  }, [fullItems])
  const activeData = activeQuery.data
  const items = useMemo<InventoryItem[]>(
    () =>
      (activeData ?? []).map((resource) => ({
        itemId: resource.item_id,
        count: resource.item_count,
      })),
    [activeData],
  )
  const selectedItem = useMemo(
    () =>
      selectedItemId === null
        ? null
        : (items.find((item) => item.itemId === selectedItemId) ?? null),
    [items, selectedItemId],
  )
  const effectiveSelectedItemId = selectedItem?.itemId ?? null

  useEffect(() => {
    if (selectedItemId !== null && selectedItem === null) {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setSelectedItemId(null)
    }
  }, [selectedItemId, selectedItem])

  const totalPages = useMemo(
    () => Math.max(1, Math.ceil(items.length / pageSize)),
    [items.length, pageSize],
  )
  const currentPage = Math.min(page, totalPages)
  const start = (currentPage - 1) * pageSize
  const pageItems = useMemo(
    () => items.slice(start, start + pageSize),
    [items, start, pageSize],
  )
  const showError = activeQuery.isError
  const showLoading =
    !showError &&
    ((activeQuery.isPending && activeData === undefined) ||
      (activeQuery.isFetching && items.length === 0))
  const showEmpty = !showError && !showLoading && items.length === 0
  const showSearchStatus = !showError && isSearchActive && activeQuery.isFetching && items.length > 0
  const loadingLabel = isSearchActive ? 'Поиск…' : 'Загрузка ресурсов…'
  const emptyLabel = isSearchActive ? 'Ничего не найдено' : 'На складе пока нет ресурсов.'
  const wrapperClassName = className ? `${styles.wrapper} ${className}` : styles.wrapper

  return (
    <div className={wrapperClassName}>
      <AppCard secondary className={styles.root}>
        <div className={styles.header}>
          <div className={styles.titleBlock}>
            <AppTitle level={2} className={styles.title}>{'Инвентарь'}</AppTitle>
            {hasCounts && <AppText className={styles.counts}>{countsLabel}</AppText>}
          </div>
          <InventorySearch onQueryChange={handleQueryChange} />
        </div>
        {showError ? (
          <div className={styles.state}>
            <AppText role="alert" className={styles.stateText}>
              {'Не удалось загрузить ресурсы склада.'}
            </AppText>
            <AppButton onClick={handleRetry} disabled={activeQuery.isFetching}>
              {'Повторить'}
            </AppButton>
          </div>
        ) : showLoading ? (
          <AppText role="status" className={styles.stateText}>
            {loadingLabel}
          </AppText>
        ) : showEmpty ? (
          <AppText className={styles.stateText}>{emptyLabel}</AppText>
        ) : (
          <>
            {showSearchStatus && (
              <AppText role="status" className={styles.searchStatus}>
                {'Поиск…'}
              </AppText>
            )}
            <InventoryGrid
              pageItems={pageItems}
              pageSize={pageSize}
              selectedItemId={effectiveSelectedItemId}
              onToggle={handleToggleItem}
            />
            <nav className={styles.paginator} aria-label="Пагинация инвентаря">
              <AppButton
                disabled={currentPage <= 1}
                onClick={() => setPage(Math.max(1, currentPage - 1))}
              >
                {'‹ Назад'}
              </AppButton>
              <AppText className={styles.pageIndicator}>
                {currentPage} / {totalPages}
              </AppText>
              <AppButton
                primary
                disabled={currentPage >= totalPages}
                onClick={() => setPage(Math.min(totalPages, currentPage + 1))}
              >
                {'Вперёд ›'}
              </AppButton>
            </nav>
          </>
        )}
      </AppCard>
      <InventoryDetail
        selectedItem={selectedItem}
        onDeposit={onDeposit}
        onWithdraw={onWithdraw}
      />
    </div>
  )
}

export default Inventory
