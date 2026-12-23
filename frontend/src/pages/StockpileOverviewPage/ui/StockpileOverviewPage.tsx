import { useCallback } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import { formatCoordinates } from '../../../shared/lib/formatCoordinates.ts'
import Inventory from '../../../widgets/Inventory/ui/Inventory.tsx'
import StockpileInfoSidebar from '../../../widgets/StockpileInfoSidebar/ui/StockpileInfoSidebar.tsx'
import { useStockpile } from '../../../features/Stockpile/hooks/useStockpile.ts'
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
  const handleCreateDeposit = useCallback(
    () => navigate(`/stockpiles/${id}/deposit`),
    [navigate, id],
  )
  const handleBack = useCallback(() => navigate('/stockpiles'), [navigate])

  const isValidId = Number.isFinite(id) && id > 0
  const title = data?.name ?? 'Обзор склада'
  const description = !isValidId
    ? 'Некорректный идентификатор склада.'
    : isError
      ? `Не удалось загрузить склад: ${error.message}`
      : data
        ? `${data.dimension} · ${formatCoordinates(data.x, data.y, data.z)}`
        : 'Загрузка данных склада…'

  return (
    <section className={styles.root}>
      <PageHeader
        breadcrumbs="Главная / Склады / Обзор"
        title={title}
        description={description}
        actions={
          <>
            <AppButton primary onClick={handleCreateDeposit}>
              {'Внести ресурс'}
            </AppButton>
            <AppButton onClick={handleBack}>{'К складам'}</AppButton>
          </>
        }
      />
      <div className={styles.layout}>
        <div className={styles.main}>
          <Inventory stockpileId={id} onDeposit={handleDeposit} />
        </div>
        {data && (
          <aside className={styles.aside} aria-label="Сведения о складе">
            <StockpileInfoSidebar stockpile={data} />
          </aside>
        )}
      </div>
    </section>
  )
}

export default StockpileOverviewPage
