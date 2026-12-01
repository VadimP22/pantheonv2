import { useState } from 'react'
import type { InputHTMLAttributes } from 'react'
import styles from './AppTextInput.module.css'

/**
 * Свойства однострочного текстового ввода.
 * Расширяет стандартные атрибуты `<input>`, поддерживая `value`/`onChange`/`placeholder`/`disabled` и т.д.
 */
export type AppTextInputProps = InputHTMLAttributes<HTMLInputElement>

/** Пиксельная иконка «глаз» (пароль скрыт). */
function EyeIcon() {
  return (
    <svg viewBox="0 0 9 9" width="18" height="18" shapeRendering="crispEdges" aria-hidden="true" focusable="false">
      <g fill="currentColor">
        <rect x="3" y="1" width="3" height="1" />
        <rect x="2" y="2" width="1" height="1" />
        <rect x="6" y="2" width="1" height="1" />
        <rect x="1" y="3" width="1" height="3" />
        <rect x="7" y="3" width="1" height="3" />
        <rect x="2" y="6" width="1" height="1" />
        <rect x="6" y="6" width="1" height="1" />
        <rect x="3" y="7" width="3" height="1" />
        <rect x="4" y="3" width="1" height="1" />
        <rect x="3" y="4" width="1" height="1" />
        <rect x="4" y="4" width="1" height="1" />
        <rect x="5" y="4" width="1" height="1" />
        <rect x="4" y="5" width="1" height="1" />
      </g>
    </svg>
  )
}

/** Пиксельная иконка «перечёркнутый глаз» (пароль показан). */
function EyeOffIcon() {
  return (
    <svg viewBox="0 0 9 9" width="18" height="18" shapeRendering="crispEdges" aria-hidden="true" focusable="false">
      <g fill="currentColor">
        <rect x="3" y="1" width="3" height="1" />
        <rect x="2" y="2" width="1" height="1" />
        <rect x="6" y="2" width="1" height="1" />
        <rect x="1" y="3" width="1" height="3" />
        <rect x="7" y="3" width="1" height="3" />
        <rect x="2" y="6" width="1" height="1" />
        <rect x="6" y="6" width="1" height="1" />
        <rect x="3" y="7" width="3" height="1" />
        <rect x="4" y="3" width="1" height="1" />
        <rect x="3" y="4" width="1" height="1" />
        <rect x="4" y="4" width="1" height="1" />
        <rect x="5" y="4" width="1" height="1" />
        <rect x="4" y="5" width="1" height="1" />
        <rect x="1" y="7" width="1" height="1" />
        <rect x="2" y="6" width="1" height="1" />
        <rect x="3" y="5" width="1" height="1" />
        <rect x="4" y="4" width="1" height="1" />
        <rect x="5" y="3" width="1" height="1" />
        <rect x="6" y="2" width="1" height="1" />
        <rect x="7" y="1" width="1" height="1" />
      </g>
    </svg>
  )
}

export function AppTextInput({ className, type = 'text', ...rest }: AppTextInputProps) {
  // Видимость пароля: относится только к полям type="password".
  const [revealed, setRevealed] = useState(false)
  const isPassword = type === 'password'

  const rootClassName = className ? `${styles.root} ${className}` : styles.root

  return (
    <span className={rootClassName}>
      <span className={styles.topEdge} aria-hidden="true" />
      <input
        type={isPassword ? (revealed ? 'text' : 'password') : type}
        className={styles.input}
        {...rest}
      />
      {isPassword && (
        <button
          type="button"
          className={styles.toggle}
          aria-label={revealed ? 'Скрыть пароль' : 'Показать пароль'}
          aria-pressed={revealed}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => setRevealed((v) => !v)}
        >
          {revealed ? <EyeOffIcon /> : <EyeIcon />}
        </button>
      )}
      <span className={styles.bottomEdge} aria-hidden="true" />
    </span>
  )
}

export default AppTextInput
