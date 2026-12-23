import { memo, useCallback, useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppNumericInput from '../../../shared/AppNumericInput/ui/AppNumericInput.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import InventorySlotWithItem from '../../../entities/InventoryComponents/ui/InventorySlotWithItem.tsx'
import { useStockpile } from '../../../features/Stockpile/hooks/useStockpile.ts'
import { useDepositStockpileResource } from '../../../features/Stockpile/hooks/useDepositStockpileResource.ts'
import styles from './DepositSpecifiedResourcePage.module.css'

const FORM_ID = 'deposit-specified-resource-form'

interface DepositSpecifiedResourceFormProps {
  itemId: string
  onSubmit: (count: number) => void
  errorMessage: string | null
}

const DepositSpecifiedResourceForm = memo(function DepositSpecifiedResourceForm({
  itemId,
  onSubmit,
  errorMessage,
}: DepositSpecifiedResourceFormProps) {
  const [countText, setCountText] = useState('1')
  const count = Math.max(1, Math.floor(Number(countText) || 0))

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    onSubmit(count)
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <div className={styles.preview}>
        <InventorySlotWithItem itemId={itemId} count={count} selected={!!itemId} />
      </div>
      <div className={styles.field}>
        <AppText className={styles.label}>{'Количество'}</AppText>
        <AppNumericInput value={countText} onChange={(e) => setCountText(e.target.value)} />
      </div>
      {errorMessage != null && <AppText className={styles.error}>{errorMessage}</AppText>}
    </form>
  )
})

export function DepositSpecifiedResourcePage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const itemId = params.item_id ?? ''
  const { data } = useStockpile(id)
  const { mutate, isPending, isError, error } = useDepositStockpileResource(id)
  const handleSubmit = useCallback(
    (count: number) => {
      mutate(
        { item_id: itemId, count },
        { onSuccess: () => navigate(`/stockpiles/${id}`) },
      )
    },
    [itemId, id, mutate, navigate],
  )
  const errorMessage = isError ? `Ошибка: ${error?.message}` : null

  const isValidId = Number.isFinite(id) && id > 0
  const title = data?.name ?? 'Внесение ресурса'
  const description = !isValidId
    ? 'Некорректный идентификатор склада.'
    : data
      ? `Внести ресурс «${itemId}» на склад «${data.name}»`
      : 'Загрузка данных склада…'

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Склады / Обзор / Внесение ресурса"
        title={title}
        description={description}
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={isPending || !itemId}>
              {'Внести'}
            </AppButton>
            <AppButton onClick={() => navigate(`/stockpiles/${id}`)}>{'Отмена'}</AppButton>
          </>
        }
      />

      <AppCard secondary>
        <DepositSpecifiedResourceForm
          itemId={itemId}
          onSubmit={handleSubmit}
          errorMessage={errorMessage}
        />
      </AppCard>
    </section>
  )
}

export default DepositSpecifiedResourcePage
