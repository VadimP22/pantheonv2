import { useCallback } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AnnouncementForm from '../../../entities/AnnouncementComponents/ui/AnnouncementForm.tsx'
import type { AnnouncementFormValues } from '../../../entities/AnnouncementComponents/ui/AnnouncementForm.tsx'
import { useAnnouncement } from '../../../entities/AnnouncementComponents/hooks/useAnnouncement.ts'
import { useAnnouncementMarkdown } from '../../../entities/AnnouncementComponents/hooks/useAnnouncementMarkdown.ts'
import {
  describeAnnouncementLoadError,
  isAnnouncementNotFound,
} from '../../../entities/AnnouncementComponents/lib/announcementErrors.ts'
import { useUpdateAnnouncement } from '../hooks/useUpdateAnnouncement.ts'
import styles from './EditAnnouncementPage.module.css'

const FORM_ID = 'edit-announcement-form'

export function EditAnnouncementPage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const isValidId = Number.isFinite(id) && id > 0

  const {
    data: announcement,
    isPending: isAnnouncementPending,
    isError: isAnnouncementError,
    error: announcementError,
  } = useAnnouncement(id)
  const hasProvidedContent = announcement?.content !== undefined
  const canLoadMarkdown =
    announcement != null && !hasProvidedContent && announcement.markdown_file_id > 0
  const {
    data: markdown,
    isPending: isMarkdownPending,
    isError: isMarkdownError,
    refetch: refetchMarkdown,
  } = useAnnouncementMarkdown(announcement?.markdown_file_id ?? 0, canLoadMarkdown)
  const content =
    announcement?.content !== undefined ? announcement.content : markdown?.content
  const contentReady =
    announcement != null && (hasProvidedContent || !canLoadMarkdown || markdown != null)

  const {
    mutate,
    isPending: isSaving,
    isError: isSaveError,
    error: saveError,
  } = useUpdateAnnouncement(id)

  const isNotFound =
    !isValidId || (isAnnouncementError && isAnnouncementNotFound(announcementError))

  const handleSave = useCallback(
    (values: AnnouncementFormValues) => {
      if (!isValidId || announcement == null || !contentReady || isSaving) return
      mutate(
        {
          input: {
            title: values.title,
            description: values.description,
            content: values.content,
          },
          previousMarkdownFileId: announcement.markdown_file_id,
        },
        { onSuccess: () => navigate(`/announcements/${id}`) },
      )
    },
    [announcement, contentReady, id, isSaving, isValidId, mutate, navigate],
  )

  const handleCancel = useCallback(() => {
    navigate(isValidId ? `/announcements/${id}` : '/announcements')
  }, [id, isValidId, navigate])

  const description = !isValidId
    ? 'Некорректный идентификатор объявления.'
    : isAnnouncementError
      ? describeAnnouncementLoadError(announcementError)
      : isAnnouncementPending || announcement == null
        ? 'Загрузка объявления…'
        : canLoadMarkdown && isMarkdownPending
          ? 'Загрузка содержимого объявления…'
          : canLoadMarkdown && isMarkdownError
            ? 'Не удалось загрузить содержимое объявления.'
            : 'Измените заголовок, описание и содержимое объявления.'

  const isSaveDisabled =
    !isValidId ||
    announcement == null ||
    !contentReady ||
    isSaving ||
    isAnnouncementError ||
    isMarkdownError ||
    (canLoadMarkdown && isMarkdownPending)

  const errorMessage = isSaveError ? `Ошибка: ${saveError?.message}` : null

  return (
    <section className={styles.root}>
      <PageHeader
        breadcrumbs={
          isNotFound ? 'Главная / Объявления / Не найдено' : 'Главная / Объявления / Редактирование'
        }
        title={isNotFound ? 'Объявление не найдено' : 'Редактировать объявление'}
        description={description}
        actions={
          isNotFound ? (
            <AppButton onClick={() => navigate('/announcements')}>{'К объявлениям'}</AppButton>
          ) : (
            <>
              <AppButton primary type="submit" form={FORM_ID} disabled={isSaveDisabled}>
                {'Сохранить'}
              </AppButton>
              <AppButton onClick={handleCancel}>{'Отмена'}</AppButton>
            </>
          )
        }
      />

      {isValidId && announcement && canLoadMarkdown && isMarkdownError && (
        <AppCard secondary>
          <div className={styles.errorBlock}>
            <AppText role="alert">{'Не удалось загрузить содержимое объявления.'}</AppText>
            <AppButton onClick={() => void refetchMarkdown()}>{'Повторить'}</AppButton>
          </div>
        </AppCard>
      )}

      {isValidId && announcement && contentReady && !isAnnouncementError && !isMarkdownError && (
        <AppCard secondary>
          <AnnouncementForm
            key={`${announcement.id}:${announcement.markdown_file_id}`}
            formId={FORM_ID}
            initialValues={{
              title: announcement.title,
              description: announcement.description,
              content: content ?? '',
            }}
            errorMessage={errorMessage}
            onSubmit={handleSave}
          />
        </AppCard>
      )}
    </section>
  )
}

export default EditAnnouncementPage
