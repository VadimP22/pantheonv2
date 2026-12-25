import { memo, useCallback, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import HeaderSearchBar from '../../../entities/HeaderComponents/HeaderSearchBar/ui/HeaderSearchBar.tsx'
import GlobalSearchDialog from '../../../entities/GlobalSearchComponents/ui/GlobalSearchDialog.tsx'
import type { GlobalSearchFilterId } from '../../../entities/GlobalSearchComponents/ui/GlobalSearchDialog.tsx'
import type { GlobalSearchResultDTO } from '../../../shared/generated/dto.ts'
import { useGlobalSearch } from '../hooks/useGlobalSearch.ts'

const MemoizedHeaderSearchBar = memo(HeaderSearchBar)

const pathsByKind: Record<string, string | undefined> = {
  project: '/projects',
  task: '/tasks',
  stockpile: '/stockpiles',
}

export function GlobalSearch() {
  const [isOpen, setIsOpen] = useState(false)
  const isOpenRef = useRef(false)
  const [query, setQuery] = useState('')
  const [activeFilter, setActiveFilter] = useState<GlobalSearchFilterId>('everywhere')
  const [activeIndex, setActiveIndex] = useState(-1)
  const [returnFocusTarget, setReturnFocusTarget] = useState<HTMLElement | null>(null)
  const searchButtonRef = useRef<HTMLButtonElement>(null)
  const navigate = useNavigate()
  const { sections, isLoading, isFetching, isError, errorMessage } = useGlobalSearch(query, activeFilter, isOpen)

  const handleOpen = useCallback(() => {
    if (isOpenRef.current) return
    if (document.querySelector('[role="dialog"][aria-modal="true"]') != null) return
    const active = document.activeElement
    const target =
      active != null && active !== document.body && active instanceof HTMLElement
        ? active
        : searchButtonRef.current
    isOpenRef.current = true
    setReturnFocusTarget(target)
    setIsOpen(true)
  }, [])

  const handleClose = useCallback(() => {
    isOpenRef.current = false
    setIsOpen(false)
    setQuery('')
    setActiveFilter('everywhere')
    setActiveIndex(-1)
  }, [])

  const handleQueryChange = useCallback((value: string) => {
    setQuery(value)
    setActiveIndex(-1)
  }, [])

  const handleFilterChange = useCallback((filter: GlobalSearchFilterId) => {
    setActiveFilter(filter)
    setActiveIndex(-1)
  }, [])

  const handleOpenResult = useCallback(
    (result: GlobalSearchResultDTO) => {
      const base = pathsByKind[result.kind]
      if (base != null) navigate(`${base}/${result.id}`)
      handleClose()
    },
    [navigate, handleClose],
  )

  return (
    <>
      <MemoizedHeaderSearchBar onClick={handleOpen} buttonRef={searchButtonRef} />
      {isOpen ? (
        <GlobalSearchDialog
          query={query}
          onQueryChange={handleQueryChange}
          activeFilter={activeFilter}
          onFilterChange={handleFilterChange}
          sections={sections}
          activeIndex={activeIndex}
          onActiveIndexChange={setActiveIndex}
          onOpenResult={handleOpenResult}
          onClose={handleClose}
          returnFocusTarget={returnFocusTarget}
          isLoading={isLoading}
          isFetching={isFetching}
          isError={isError}
          errorMessage={errorMessage}
        />
      ) : null}
    </>
  )
}

export default GlobalSearch
