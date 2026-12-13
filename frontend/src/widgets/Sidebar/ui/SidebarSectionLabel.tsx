import styles from './SidebarSectionLabel.module.css'

export interface SidebarSectionLabelProps {
  children: string
}

export function SidebarSectionLabel({ children }: SidebarSectionLabelProps) {
  return <div className={styles.label}>{children}</div>
}

export default SidebarSectionLabel
