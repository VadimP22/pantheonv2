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
import { validateQuantity } from '../../../features/Stockpile/lib/quantity.ts'
import {
  describeDepositResourceError,
  describeStockpileLoadError,
} from '../../../features/Stockpile/lib/stockpileErrors.ts'
import styles from './DepositResourcePage.module.css'

const FORM_ID = 'deposit-resource-form'

interface DepositResourceFormProps {
  itemId: string
  countText: string
  countError: string | null
  onItemChange: (next: string | null) => void
  onCountChange: (next: string) => void
  onSubmit: (count: number) => void
  errorMessage: string | null
  isPending: boolean
}

const DepositResourceForm = memo(function DepositResourceForm({
  itemId,
  countText,
  countError,
  onItemChange,
  onCountChange,
  onSubmit,
  errorMessage,
  isPending,
}: DepositResourceFormProps) {
  const validation = validateQuantity(countText)

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    if (validation.value == null || isPending) return
    onSubmit(validation.value)
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit} noValidate>
      <div className={styles.preview}>
        <InventorySlotWithItem
          itemId={itemId || undefined}
          count={validation.value ?? undefined}
          selected={!!itemId}
        />
      </div>
      <div className={styles.field}>
        <label className={styles.itemLabel}>
          <span className={styles.label}>{'Предмет'}</span>
          <ItemPicker
            value={itemId || null}
            onChange={onItemChange}
            placeholder="Название предмета…"
            disabled={isPending}
          />
        </label>
      </div>
      <div className={styles.field}>
        <label htmlFor="deposit-count" className={styles.label}>
          {'Количество'}
        </label>
        <AppNumericInput
          id="deposit-count"
          value={countText}
          onChange={(event) => onCountChange(event.target.value)}
          min={1}
          step={1}
          disabled={isPending}
          aria-invalid={countError != null}
          aria-describedby={countError != null ? 'deposit-count-error' : undefined}
        />
        {countError != null && (
          <AppText id="deposit-count-error" role="alert" className={styles.error}>
            {countError}
          </AppText>
        )}
      </div>
      {errorMessage != null && (
        <AppText role="alert" className={styles.error}>
          {errorMessage}
        </AppText>
      )}
    </form>
  )
})

export function DepositResourcePage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const { data, isError: isStockpileError, error: stockpileError } = useStockpile(id)
  const {
    mutate,
    isPending: isMutating,
    isError: isMutationError,
    error: mutationError,
    reset,
  } = useDepositStockpileResource(id)
  const [itemId, setItemId] = useState('')
  const [countText, setCountText] = useState('1')
  const countValidation = validateQuantity(countText)
  const handleItemChange = useCallback(
    (next: string | null) => {
      setItemId(next ?? '')
      reset()
    },
    [reset],
  )
  const handleCountChange = useCallback(
    (next: string) => {
      setCountText(next)
      reset()
    },
    [reset],
  )

  const isValidId = Number.isFinite(id) && id > 0
  const loaded = isValidId && !isStockpileError && data !== undefined
  const headerState = !isValidId
    ? { title: 'Внесение ресурса', description: 'Некорректный идентификатор склада.' }
    : isStockpileError
      ? describeStockpileLoadError(stockpileError, id)
      : data !== undefined
        ? {
            title: data.name,
            description: `Внести ресурс на склад «${data.name}»`,
          }
        : { title: 'Внесение ресурса', description: 'Загрузка данных склада…' }

  const isValidForm = itemId.trim() !== '' && countValidation.error == null
  const errorMessage = isMutationError ? describeDepositResourceError(mutationError) : null
  const handleSubmit = useCallback(
    (count: number) => {
      if (!isValidForm || isMutating) return
      mutate(
        { item_id: itemId.trim(), count },
        { onSuccess: () => navigate(`/stockpiles/${id}`) },
      )
    },
    [id, isValidForm, isMutating, itemId, mutate, navigate],
  )

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Склады / Обзор / Внесение ресурса"
        title={headerState.title}
        description={headerState.description}
        actions={
          <>
            {loaded && (
              <AppButton primary type="submit" form={FORM_ID} disabled={isMutating || !isValidForm}>
                {'Внести'}
              </AppButton>
            )}
            {loaded ? (
              <AppButton onClick={() => navigate(`/stockpiles/${id}`)}>{'Отмена'}</AppButton>
            ) : (
              <AppButton onClick={() => navigate('/stockpiles')}>{'К складам'}</AppButton>
            )}
          </>
        }
      />

      {loaded && data && (
        <AppCard secondary>
          <DepositResourceForm
            itemId={itemId}
            countText={countText}
            countError={countValidation.error}
            onItemChange={handleItemChange}
            onCountChange={handleCountChange}
            onSubmit={handleSubmit}
            errorMessage={errorMessage}
            isPending={isMutating}
          />
        </AppCard>
      )}
    </section>
  )
}

export default DepositResourcePage
