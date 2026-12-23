import { memo } from 'react'
import { Icon } from '@imumd/mcicons/react'
import type { IconDefinition } from '@imumd/mcicons/svg'
import diamondPickaxe from '@imumd/mcicons/definitions/diamond-pickaxe'
import diamond from '@imumd/mcicons/definitions/diamond'
import ironIngot from '@imumd/mcicons/definitions/iron-ingot'
import book from '@imumd/mcicons/definitions/book'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import { useProjectsCount } from '../hooks/useProjectsCount.ts'
import { useTasksCount } from '../hooks/useTasksCount.ts'
import { useStockpilesCount } from '../hooks/useStockpilesCount.ts'
import { useUsersCount } from '../hooks/useUsersCount.ts'
import styles from './OverviewCards.module.css'

interface StatCardProps {
  icon: IconDefinition
  label: string
  value: number | string
}

const StatCard = memo(function StatCard({ icon, label, value }: StatCardProps) {
  return (
    <AppCard className={styles.card}>
      <Icon icon={icon} size={40} className={styles.icon} aria-hidden="true" />
      <AppTitle level={2} className={styles.number}>
        {value}
      </AppTitle>
      <AppText className={styles.label}>{label}</AppText>
    </AppCard>
  )
})

const ProjectsCard = memo(function ProjectsCard() {
  const { isPending, data } = useProjectsCount()
  return (
    <StatCard
      icon={diamondPickaxe}
      label="Активных проектов"
      value={isPending ? '…' : (data ?? 0)}
    />
  )
})

const TasksCard = memo(function TasksCard() {
  const { isPending, data } = useTasksCount()
  return (
    <StatCard
      icon={diamond}
      label="Открытых задач"
      value={isPending ? '…' : (data ?? 0)}
    />
  )
})

const StockpilesCard = memo(function StockpilesCard() {
  const { isPending, data } = useStockpilesCount()
  return (
    <StatCard
      icon={ironIngot}
      label="Складов клана"
      value={isPending ? '…' : (data ?? 0)}
    />
  )
})

const UsersCard = memo(function UsersCard() {
  const { isPending, data } = useUsersCount()
  return (
    <StatCard
      icon={book}
      label="Участников клана"
      value={isPending ? '…' : (data ?? 0)}
    />
  )
})

export function OverviewCards() {
  return (
    <section className={styles.root} aria-label="Сводка клана">
      <ProjectsCard />
      <TasksCard />
      <StockpilesCard />
      <UsersCard />
    </section>
  )
}

export default OverviewCards
