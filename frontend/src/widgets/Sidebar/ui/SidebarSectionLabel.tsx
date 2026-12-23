import { memo } from 'react'
import styles from './SidebarSectionLabel.module.css'

export interface SidebarSectionLabelProps {
  children: string
}

export const SidebarSectionLabel = memo(function SidebarSectionLabel({ children }: SidebarSectionLabelProps) {
  return <div className={styles.label}>{children}</div>
})

export default SidebarSectionLabel
