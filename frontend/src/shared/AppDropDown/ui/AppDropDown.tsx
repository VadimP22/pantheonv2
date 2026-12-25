import { useId } from 'react'
import type { SelectHTMLAttributes, ReactNode } from 'react'
import styles from './AppDropDown.module.css'

export interface AppDropDownProps extends SelectHTMLAttributes<HTMLSelectElement> {
  label?: ReactNode
  placeholder?: string
}

export function AppDropDown({ label, placeholder, className, children, id, ...rest }: AppDropDownProps) {
  const generatedId = useId()
  const selectId = id ?? generatedId
  const rootClassName = className ? `${styles.root} ${className}` : styles.root

  return (
    <span className={rootClassName}>
      {label ? <label className={styles.label} htmlFor={selectId}>{label}</label> : null}
      <span className={styles.selectWrapper}>
        <span className={styles.topEdge} aria-hidden="true" />
        <select id={selectId} className={styles.select} {...rest}>
          {placeholder ? <option value="">{placeholder}</option> : null}
          {children}
        </select>
        <span className={styles.bottomEdge} aria-hidden="true" />
      </span>
    </span>
  )
}

export default AppDropDown
