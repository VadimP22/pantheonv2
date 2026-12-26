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
import { useStockpileResources } from '../../../features/Stockpile/hooks/useStockpileResources.ts'
import { useWithdrawStockpileResource } from '../../../features/Stockpile/hooks/useWithdrawStockpileResource.ts'
import { validateQuantity } from '../../../features/Stockpile/lib/quantity.ts'
import {
  describeStockpileLoadError,
  describeWithdrawResourceError,
} from '../../../features/Stockpile/lib/stockpileErrors.ts'
import { ApiError } from '../../../shared/api/http.ts'
import styles from './WithdrawSpecifiedResourcePage.module.css'

const FORM_ID = 'withdraw-specified-resource-form'

interface WithdrawSpecifiedResourceFormProps {
  itemId: string
  countText: string
  countError: string | null
  available: number
  onCountChange: (next: string) => void
  onSubmit: (count: number) => void
  errorMessage: string | null
  isPending: boolean
}

const WithdrawSpecifiedResourceForm = memo(function WithdrawSpecifiedResourceForm({
  itemId,
  countText,
  countError,
  available,
  onCountChange,
  onSubmit,
  errorMessage,
  isPending,
}: WithdrawSpecifiedResourceFormProps) {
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
        <label htmlFor="withdraw-count" className={styles.label}>
          {'Количество'}
        </label>
        <AppNumericInput
          id="withdraw-count"
          value={countText}
          onChange={(event) => onCountChange(event.target.value)}
          min={1}
          step={1}
          disabled={isPending}
          aria-invalid={countError != null}
          aria-describedby={countError != null ? 'withdraw-count-error' : undefined}
        />
        <AppText className={styles.available}>{`Доступно: ${available}`}</AppText>
        {countError != null && (
          <AppText id="withdraw-count-error" role="alert" className={styles.error}>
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

export function WithdrawSpecifiedResourcePage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const itemId = params.item_id ?? ''
  const { data, isError: isStockpileError, error: stockpileError } = useStockpile(id)
  const {
    data: resources,
    isError: isResourcesError,
    isFetching: isResourcesFetching,
    refetch: refetchResources,
  } = useStockpileResources(id)
  const {
    mutate,
    isPending: isMutating,
    isError: isMutationError,
    error: mutationError,
    reset,
  } = useWithdrawStockpileResource(id)
  const [countText, setCountText] = useState('1')
  const countValidation = validateQuantity(countText)
  const handleCountChange = useCallback(
    (next: string) => {
      setCountText(next)
      reset()
    },
    [reset],
  )

  const isValidId = Number.isFinite(id) && id > 0
  const stockpileLoaded = isValidId && !isStockpileError && data !== undefined
  const hasResources = resources !== undefined
  const resourcesReady = stockpileLoaded && hasResources
  const resourcesLoading = stockpileLoaded && !hasResources && !isResourcesError
  const resourcesLoadError = stockpileLoaded && !hasResources && isResourcesError
  const available =
    resources?.find((resource) => resource.item_id === itemId.trim())?.item_count ?? 0
  const overAvailableError =
    countValidation.value != null && countValidation.value > available
      ? `Недостаточно ресурсов: доступно ${available}.`
      : null
  const countError = countValidation.error ?? overAvailableError
  const hasItemId = itemId.trim() !== ''
  const isValidForm = hasItemId && countValidation.value != null && countError == null

  const headerState = !isValidId
    ? { title: 'Списание ресурса', description: 'Некорректный идентификатор склада.' }
    : isStockpileError
      ? describeStockpileLoadError(stockpileError, id)
      : data !== undefined
        ? {
            title: data.name,
            description: `Списать ресурс «${itemId}» со склада «${data.name}»`,
          }
        : { title: 'Списание ресурса', description: 'Загрузка данных склада…' }

  const errorMessage = isMutationError
    ? describeWithdrawResourceError(mutationError)
    : null
  const handleSubmit = useCallback(
    (count: number) => {
      if (!isValidForm || isMutating) return
      mutate(
        { item_id: itemId.trim(), count },
        {
          onSuccess: () => navigate(`/stockpiles/${id}`),
          onError: (error) => {
            if (error instanceof ApiError && error.status === 409) {
              void refetchResources()
            }
          },
        },
      )
    },
    [id, isValidForm, isMutating, itemId, mutate, navigate, refetchResources],
  )

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Склады / Обзор / Списание ресурса"
        title={headerState.title}
        description={headerState.description}
        actions={
          <>
            {resourcesReady && (
              <AppButton
                primary
                type="submit"
                form={FORM_ID}
                disabled={isMutating || !isValidForm}
              >
                {'Списать'}
              </AppButton>
            )}
            {stockpileLoaded ? (
              <AppButton onClick={() => navigate(`/stockpiles/${id}`)}>{'Отмена'}</AppButton>
            ) : (
              <AppButton onClick={() => navigate('/stockpiles')}>{'К складам'}</AppButton>
            )}
          </>
        }
      />

      {resourcesLoading && (
        <AppText role="status" className={styles.stateText}>
          {'Загрузка ресурсов склада…'}
        </AppText>
      )}

      {resourcesLoadError && (
        <div className={styles.state}>
          <AppText role="alert" className={styles.error}>
            {'Не удалось загрузить ресурсы склада.'}
          </AppText>
          <AppButton
            onClick={() => {
              void refetchResources()
            }}
            disabled={isResourcesFetching}
          >
            {'Повторить'}
          </AppButton>
        </div>
      )}

      {resourcesReady && (
        <AppCard secondary>
          <WithdrawSpecifiedResourceForm
            itemId={itemId}
            countText={countText}
            countError={countError}
            available={available}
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

export default WithdrawSpecifiedResourcePage
