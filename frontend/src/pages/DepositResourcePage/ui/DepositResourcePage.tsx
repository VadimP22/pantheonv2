import { memo, useCallback, useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppNumericInput from '../../../shared/AppNumericInput/ui/AppNumericInput.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import InventorySlotWithItem from '../../../entities/InventoryComponents/ui/InventorySlotWithItem.tsx'
import ItemPicker from '../../../features/itemCompletions/ui/ItemPicker.tsx'
import { useStockpile } from '../../../features/Stockpile/hooks/useStockpile.ts'
import { useDepositStockpileResource } from '../../../features/Stockpile/hooks/useDepositStockpileResource.ts'
import styles from './DepositResourcePage.module.css'

const FORM_ID = 'deposit-resource-form'

interface DepositItemFieldProps {
  value: string
  onChange: (next: string | null) => void
}

const DepositItemField = memo(function DepositItemField({
  value,
  onChange,
}: DepositItemFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{'Предмет'}</AppText>
      <ItemPicker
        value={value || null}
        onChange={onChange}
        placeholder="Название предмета…"
      />
    </div>
  )
})

interface DepositResourceFormProps {
  itemId: string
  onItemChange: (next: string | null) => void
  onSubmit: (count: number) => void
  errorMessage: string | null
}

const DepositResourceForm = memo(function DepositResourceForm({
  itemId,
  onItemChange,
  onSubmit,
  errorMessage,
}: DepositResourceFormProps) {
  const [countText, setCountText] = useState('1')
  const count = Math.max(1, Math.floor(Number(countText) || 0))

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    onSubmit(count)
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <div className={styles.preview}>
        <InventorySlotWithItem itemId={itemId || undefined} count={count} selected={!!itemId} />
      </div>
      <DepositItemField value={itemId} onChange={onItemChange} />
      <div className={styles.field}>
        <AppText className={styles.label}>{'Количество'}</AppText>
        <AppNumericInput value={countText} onChange={(e) => setCountText(e.target.value)} />
      </div>
      {errorMessage != null && <AppText className={styles.error}>{errorMessage}</AppText>}
    </form>
  )
})

export function DepositResourcePage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const { data } = useStockpile(id)
  const { mutate, isPending, isError, error } = useDepositStockpileResource(id)
  const [itemId, setItemId] = useState('')
  const handleItemChange = useCallback((next: string | null) => {
    setItemId(next ?? '')
  }, [])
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
      ? `Внести ресурс на склад «${data.name}»`
      : 'Загрузка данных склада…'

  const isValidForm = !!itemId

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Склады / Обзор / Внесение ресурса"
        title={title}
        description={description}
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={isPending || !isValidForm}>
              {'Внести'}
            </AppButton>
            <AppButton onClick={() => navigate(`/stockpiles/${id}`)}>{'Отмена'}</AppButton>
          </>
        }
      />

      <AppCard secondary>
        <DepositResourceForm
          itemId={itemId}
          onItemChange={handleItemChange}
          onSubmit={handleSubmit}
          errorMessage={errorMessage}
        />
      </AppCard>
    </section>
  )
}

export default DepositResourcePage
