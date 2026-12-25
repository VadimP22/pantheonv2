import { memo, useMemo } from 'react'
import { Icon } from '@imumd/mcicons/react'
import writtenBook from '@imumd/mcicons/definitions/written-book'
import type { IconDefinition } from '@imumd/mcicons/svg'
import { useLocation } from 'react-router-dom'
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

function decodeSegment(segment: string): string | null {
  try {
    return decodeURIComponent(segment).toLowerCase()
  } catch {
    return null
  }
}

function getActiveSection(pathname: string): SidebarSection | null {
  if (pathname === '/') return 'overview'
  const normalized = pathname.length > 1 ? pathname.replace(/\/+$/, '') : pathname
  if (normalized === '' || normalized === '/') return null
  const rawSegments = normalized.split('/').slice(1)
  const segments: string[] = []
  for (const rawSegment of rawSegments) {
    const decoded = decodeSegment(rawSegment)
    if (decoded === null) return null
    segments.push(decoded)
  }
  const [first, second, third, fourth] = segments
  const hasSecond = second !== undefined && second !== ''
  if (first === 'projects') {
    if (segments.length === 1) return 'projects'
    if (segments.length === 2 && hasSecond) return 'projects'
    if (segments.length === 3 && hasSecond && third === 'edit') return 'projects'
    return null
  }
  if (first === 'tasks') {
    if (segments.length === 1) return 'tasks'
    if (segments.length === 2 && hasSecond) return 'tasks'
    if (
      segments.length === 3 &&
      hasSecond &&
      (third === 'edit' || third === 'deposit')
    ) {
      return 'tasks'
    }
    return null
  }
  if (first === 'announcements') {
    if (segments.length === 1) return 'announcements'
    if (segments.length === 2 && second === 'create') return 'announcements'
    return null
  }
  if (first === 'stockpiles') {
    if (segments.length === 1) return 'stockpiles'
    if (segments.length === 2 && hasSecond) return 'stockpiles'
    if (segments.length === 3 && hasSecond && third === 'deposit') {
      return 'stockpiles'
    }
    if (
      segments.length === 4 &&
      hasSecond &&
      third === 'deposit' &&
      fourth !== undefined &&
      fourth !== ''
    ) {
      return 'stockpiles'
    }
    return null
  }
  return null
}

interface SidebarNavItemProps {
  to: string
  label: string
  icon: IconDefinition
  selected: boolean
}

const SidebarNavItem = memo(function SidebarNavItem({
  to,
  label,
  icon,
  selected,
}: SidebarNavItemProps) {
  const iconNode = useMemo(() => <Icon icon={icon} size={20} />, [icon])

  return (
    <SidebarButton
      to={to}
      label={label}
      icon={iconNode}
      selected={selected}
    />
  )
})

export const Sidebar = memo(function Sidebar() {
  const { pathname } = useLocation()
  const active = getActiveSection(pathname)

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
