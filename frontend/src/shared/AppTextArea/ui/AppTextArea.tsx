import type { TextareaHTMLAttributes } from 'react'
import styles from './AppTextArea.module.css'

/**
 * Свойства многострочного текстового ввода.
 * Расширяет стандартные атрибуты `<textarea>`, поддерживая `value`/`onChange`/`placeholder`/`disabled` и т.д.
 */
export type AppTextAreaProps = TextareaHTMLAttributes<HTMLTextAreaElement>

export function AppTextArea({ className, rows = 6, ...rest }: AppTextAreaProps) {
  const rootClassName = className ? `${styles.root} ${className}` : styles.root

  return (
    <span className={rootClassName}>
      <span className={styles.topEdge} aria-hidden="true" />
      <textarea className={styles.area} rows={rows} {...rest} />
      <span className={styles.bottomEdge} aria-hidden="true" />
    </span>
  )
}

export default AppTextArea
