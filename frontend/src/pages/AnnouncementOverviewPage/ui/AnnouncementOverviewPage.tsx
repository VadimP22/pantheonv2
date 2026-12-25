import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import { AppMarkdown } from '../../../shared/AppMarkdown/ui/AppMarkdown.tsx'
import DeleteAnnouncementButton from '../../../entities/AnnouncementComponents/ui/DeleteAnnouncementButton.tsx'
import { useAnnouncement } from '../../../entities/AnnouncementComponents/hooks/useAnnouncement.ts'
import { useAnnouncementMarkdown } from '../../../entities/AnnouncementComponents/hooks/useAnnouncementMarkdown.ts'
import {
  describeAnnouncementLoadError,
  isAnnouncementNotFound,
} from '../../../entities/AnnouncementComponents/lib/announcementErrors.ts'
import styles from './AnnouncementOverviewPage.module.css'

export function AnnouncementOverviewPage() {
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

  const isNotFound =
    !isValidId || (isAnnouncementError && isAnnouncementNotFound(announcementError))

  const title = isNotFound
    ? 'Объявление не найдено'
    : announcement?.title ?? 'Обзор объявления'
  const description = !isValidId
    ? 'Некорректный идентификатор объявления.'
    : isAnnouncementError
      ? describeAnnouncementLoadError(announcementError)
      : isAnnouncementPending || announcement == null
        ? 'Загрузка объявления…'
        : announcement.description.trim() !== ''
          ? announcement.description
          : 'Описание не задано.'

  const isMarkdownLoading = canLoadMarkdown && isMarkdownPending
  const isMarkdownFailed = canLoadMarkdown && isMarkdownError
  const hasContent = content !== undefined && content.trim() !== ''

  return (
    <section className={styles.root}>
      <div className={styles.header}>
        <PageHeader
          breadcrumbs={
            isNotFound ? 'Главная / Объявления / Не найдено' : 'Главная / Объявления / Просмотр'
          }
          title={title}
          description={description}
        />
      </div>

      <div
        className={styles.actions}
        role="group"
        aria-label="Действия с объявлением"
      >
        {isNotFound ? (
          <AppButton onClick={() => navigate('/announcements')}>{'К объявлениям'}</AppButton>
        ) : announcement != null && isValidId ? (
          <>
            <AppButton primary onClick={() => navigate(`/announcements/${id}/edit`)}>
              {'Редактировать'}
            </AppButton>
            <DeleteAnnouncementButton
              announcement={announcement}
              onDeleted={() => navigate('/announcements')}
            />
            <AppButton onClick={() => navigate('/announcements')}>{'К объявлениям'}</AppButton>
          </>
        ) : (
          <AppButton onClick={() => navigate('/announcements')}>{'К объявлениям'}</AppButton>
        )}
      </div>

      {isValidId && announcement != null && !isAnnouncementError && (
        <AppCard>
          {isMarkdownLoading ? (
            <AppText role="status">{'Загрузка содержимого…'}</AppText>
          ) : isMarkdownFailed ? (
            <div className={styles.errorBlock}>
              <AppText role="alert">{'Не удалось загрузить содержимое объявления.'}</AppText>
              <AppButton onClick={() => void refetchMarkdown()}>{'Повторить'}</AppButton>
            </div>
          ) : hasContent ? (
            <AppMarkdown content={content ?? ''} />
          ) : (
            <AppText>{'Содержимое не задано.'}</AppText>
          )}
        </AppCard>
      )}
    </section>
  )
}

export default AnnouncementOverviewPage
