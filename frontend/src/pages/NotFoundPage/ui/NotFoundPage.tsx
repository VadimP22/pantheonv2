import { useLocation, useNavigate } from 'react-router-dom'
import { Icon } from '@imumd/mcicons/react'
import barrier from '@imumd/mcicons/definitions/barrier'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import styles from './NotFoundPage.module.css'

export function NotFoundPage() {
  const navigate = useNavigate()
  const { pathname } = useLocation()

  return (
    <section className={styles.root} aria-label="Страница не найдена">
      <PageHeader
        breadcrumbs="Главная / 404"
        title="Страница не найдена"
        description="Возможно, ссылка устарела, страницу перенесли или в адресе опечатка."
      />
      <AppCard className={styles.card}>
        <div className={styles.body}>
          <div className={styles.codePanel}>
            <Icon icon={barrier} size={56} className={styles.icon} aria-hidden="true" />
            <AppTitle level={2} className={styles.code}>
              404
            </AppTitle>
            <AppText className={styles.codeCaption}>Маршрут не найден</AppText>
          </div>
          <div className={styles.content}>
            <AppTitle level={2} className={styles.heading}>
              Потерялись в штабе?
            </AppTitle>
            <AppText className={styles.message}>
              Такой страницы в Pantheon нет. Проверьте адрес или начните с обзора — там собраны все разделы клана.
            </AppText>
            <div className={styles.pathBlock}>
              <AppText className={styles.pathLabel}>Запрошенный путь</AppText>
              <code className={styles.path}>{pathname}</code>
            </div>
            <div className={styles.actions}>
              <AppButton primary onClick={() => navigate('/')}>
                На главную
              </AppButton>
            </div>
          </div>
        </div>
      </AppCard>
    </section>
  )
}

export default NotFoundPage
