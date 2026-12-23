import { memo, useCallback, useMemo } from 'react'
import { Icon } from '@imumd/mcicons/react'
import writtenBook from '@imumd/mcicons/definitions/written-book'
import type { IconDefinition } from '@imumd/mcicons/svg'
import { useLocation, useNavigate } from 'react-router-dom'
import type { NavigateFunction } from 'react-router-dom'
import emerald from '@imumd/mcicons/definitions/emerald'
import ironPickaxe from '@imumd/mcicons/definitions/iron-pickaxe'
import chestMinecart from '@imumd/mcicons/definitions/chest-minecart'
import writableBook from '@imumd/mcicons/definitions/writable-book'
import { SidebarButton } from '../../../entities/SidebarComponents/ui/sidebarButton.tsx'
import AppThemeSwitcher from '../../../features/theme/ui/AppThemeSwitcher.tsx'
import SidebarSectionLabel from './SidebarSectionLabel.tsx'
import SidebarUserCard from './SidebarUserCard.tsx'
import styles from './Sidebar.module.css'

export type SidebarSection = 'overview' | 'projects' | 'tasks' | 'announcements' | 'stockpiles'

const sections: { id: SidebarSection; to: string; label: string; icon: IconDefinition }[] = [
  { id: 'overview', to: '/', label: 'Обзор', icon: emerald },
  { id: 'projects', to: '/projects', label: 'Проекты', icon: ironPickaxe },
  { id: 'tasks', to: '/tasks', label: 'Задачи', icon: writableBook },
  { id: 'announcements', to: '/announcements', label: 'Объявления', icon: writtenBook },
  { id: 'stockpiles', to: '/stockpiles', label: 'Склады', icon: chestMinecart },
]

interface SidebarNavItemProps {
  to: string
  label: string
  icon: IconDefinition
  selected: boolean
  navigate: NavigateFunction
}

const SidebarNavItem = memo(function SidebarNavItem({
  to,
  label,
  icon,
  selected,
  navigate,
}: SidebarNavItemProps) {
  const handleClick = useCallback(() => {
    navigate(to)
  }, [navigate, to])
  const iconNode = useMemo(() => <Icon icon={icon} size={20} />, [icon])

  return (
    <SidebarButton
      label={label}
      icon={iconNode}
      selected={selected}
      onClick={handleClick}
    />
  )
})

export const Sidebar = memo(function Sidebar() {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const active: SidebarSection = pathname.startsWith('/projects')
    ? 'projects'
    : pathname.startsWith('/stockpiles')
      ? 'stockpiles'
      : pathname.startsWith('/tasks')
        ? 'tasks'
        : pathname.startsWith('/announcements')
          ? 'announcements'
          : 'overview'

  return (
    <nav className={styles.sidebar} aria-label="Навигация">
      <div className={styles.header}>
        <span className={styles.title}>PANTHEON</span>
        <span className={styles.subtitle}>Штаб вашего клана</span>
      </div>
      <SidebarSectionLabel>Управление</SidebarSectionLabel>
      <div className={styles.navGroup}>
        {sections.map(({ id, to, label, icon }) => (
          <SidebarNavItem
            key={id}
            to={to}
            label={label}
            icon={icon}
            selected={active === id}
            navigate={navigate}
          />
        ))}
      </div>
      <SidebarSectionLabel>Система</SidebarSectionLabel>
      <div className={styles.systemGroup}>
        <AppThemeSwitcher />
      </div>
      <div className={styles.userArea}>
        <div className={styles.divider} />
        <SidebarUserCard />
      </div>
    </nav>
  )
})

export default Sidebar
