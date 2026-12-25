import { useCallback, useState } from 'react'
import type { MouseEvent } from 'react'
import AppTextButton from '../../../shared/AppTextButton/ui/AppTextButton.tsx'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { useDeleteAnnouncement } from '../hooks/useDeleteAnnouncement.ts'
import DeleteAnnouncementDialog from './DeleteAnnouncementDialog.tsx'

export interface DeleteAnnouncementButtonProps {
  announcement: Pick<AnnouncementDTO, 'id' | 'title' | 'markdown_file_id'>
  onDeleted?: () => void
  className?: string
}

export function DeleteAnnouncementButton({
  announcement,
  onDeleted,
  className,
}: DeleteAnnouncementButtonProps) {
  const { mutate, isPending, isError, error, reset } = useDeleteAnnouncement()
  const [open, setOpen] = useState(false)
  const [returnFocusTarget, setReturnFocusTarget] = useState<HTMLElement | null>(null)

  const handleOpen = useCallback(
    (event: MouseEvent<HTMLButtonElement>) => {
      reset()
      setReturnFocusTarget(event.currentTarget)
      setOpen(true)
    },
    [reset],
  )

  const handleClose = useCallback(() => {
    if (isPending) return
    reset()
    setOpen(false)
  }, [isPending, reset])

  const handleConfirm = useCallback(() => {
    if (isPending) return
    mutate(
      { id: announcement.id, markdownFileId: announcement.markdown_file_id },
      {
        onSuccess: () => {
          reset()
          setOpen(false)
          onDeleted?.()
        },
      },
    )
  }, [announcement.id, announcement.markdown_file_id, isPending, mutate, onDeleted, reset])

  const errorMessage = isError ? error.message : null

  return (
    <>
      <AppTextButton
        variant="danger"
        className={className}
        aria-label={`Удалить объявление «${announcement.title}»`}
        onClick={handleOpen}
      >
        {'Удалить'}
      </AppTextButton>
      {open && (
        <DeleteAnnouncementDialog
          open={open}
          title={announcement.title}
          busy={isPending}
          errorMessage={errorMessage}
          onClose={handleClose}
          onConfirm={handleConfirm}
          returnFocusTarget={returnFocusTarget}
        />
      )}
    </>
  )
}

export default DeleteAnnouncementButton
