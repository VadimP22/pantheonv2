import { Icon } from '@imumd/mcicons/react'
import playerHead from '@imumd/mcicons/definitions/player-head'
import { useMe } from '../../../features/Auth/hooks/useMe.ts'
import { useLogout } from '../../../features/Auth/hooks/useLogout.ts'
import styles from './SidebarUserCard.module.css'

/** Карточка текущего пользователя внизу сайдбара: аватар, никнейм, роль и выход. */
export function SidebarUserCard() {
  const { data } = useMe()
  const logoutMutation = useLogout()

  return (
    <div className={styles.root}>
      <div className={styles.row}>
        <span className={styles.avatar}>
          <Icon icon={playerHead} size={32} />
        </span>
        <span className={styles.identity}>
          <span className={styles.nickname}>{data?.nickname ?? ''}</span>
          <span className={styles.role}>Участник</span>
        </span>
        <button
          type="button"
          className={styles.logout}
          aria-label="Выйти"
          onClick={() => logoutMutation.mutate()}
          disabled={logoutMutation.isPending}
        >
          ↪
        </button>
      </div>
      {logoutMutation.error != null && (
        <span className={styles.error}>{logoutMutation.error.message}</span>
      )}
    </div>
  )
}

export default SidebarUserCard
