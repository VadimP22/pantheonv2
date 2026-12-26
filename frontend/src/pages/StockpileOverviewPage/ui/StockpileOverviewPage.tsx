import { useCallback } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import { formatCoordinates } from '../../../shared/lib/formatCoordinates.ts'
import Inventory from '../../../widgets/Inventory/ui/Inventory.tsx'
import StockpileInfoSidebar from '../../../widgets/StockpileInfoSidebar/ui/StockpileInfoSidebar.tsx'
import { useStockpile } from '../../../features/Stockpile/hooks/useStockpile.ts'
import { describeStockpileLoadError } from '../../../features/Stockpile/lib/stockpileErrors.ts'
import StockpileDeleteAction from '../../../features/Stockpile/ui/StockpileDeleteAction.tsx'
import styles from './StockpileOverviewPage.module.css'

export function StockpileOverviewPage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const { data, isError, error } = useStockpile(id)
  const handleDeposit = useCallback(
    (itemId: string) => navigate(`/stockpiles/${id}/deposit/${itemId}`),
    [navigate, id],
  )
  const handleWithdraw = useCallback(
    (itemId: string) => navigate(`/stockpiles/${id}/withdraw/${itemId}`),
    [navigate, id],
  )
  const handleCreateDeposit = useCallback(
    () => navigate(`/stockpiles/${id}/deposit`),
    [navigate, id],
  )
  const handleBack = useCallback(() => navigate('/stockpiles'), [navigate])

  const isValidId = Number.isFinite(id) && id > 0
  const loaded = isValidId && !isError && data !== undefined
  const loadState = !isValidId
    ? { title: 'Обзор склада', description: 'Некорректный идентификатор склада.' }
    : isError
      ? describeStockpileLoadError(error, id)
      : data !== undefined
        ? {
            title: data.name,
            description: `${data.dimension} · ${formatCoordinates(data.x, data.y, data.z)}`,
          }
        : { title: 'Обзор склада', description: 'Загрузка данных склада…' }

  return (
    <section className={styles.root}>
      <PageHeader
        breadcrumbs="Главная / Склады / Обзор"
        title={loadState.title}
        description={loadState.description}
        actions={
          <>
            {loaded && (
              <AppButton primary onClick={handleCreateDeposit}>
                {'Внести ресурс'}
              </AppButton>
            )}
            {loaded && data && <StockpileDeleteAction stockpile={data} />}
            <AppButton onClick={handleBack}>{'К складам'}</AppButton>
          </>
        }
      />
      {loaded && data && (
        <div className={styles.layout}>
          <div className={styles.main}>
            <Inventory
              stockpileId={id}
              onDeposit={handleDeposit}
              onWithdraw={handleWithdraw}
            />
          </div>
          <aside className={styles.aside} aria-label="Сведения о складе">
            <StockpileInfoSidebar stockpile={data} />
          </aside>
        </div>
      )}
    </section>
  )
}

export default StockpileOverviewPage
