import { useEffect, useLayoutEffect } from 'react'
import type { RefObject } from 'react'

const focusableSelector =
  'button:not([disabled]):not([tabindex="-1"]), input:not([disabled]):not([tabindex="-1"]), select:not([disabled]):not([tabindex="-1"]), textarea:not([disabled]):not([tabindex="-1"]), [contenteditable]:not([contenteditable="false"]):not([tabindex="-1"]), [href]:not([tabindex="-1"]), [tabindex]:not([tabindex="-1"])'

function getFocusableElements(dialog: HTMLElement): HTMLElement[] {
  return Array.from(dialog.querySelectorAll<HTMLElement>(focusableSelector)).filter(
    (element) => element.offsetParent !== null,
  )
}

export interface UseDialogFocusTrapOptions {
  dialogRef: RefObject<HTMLElement | null>
  initialFocusSelector?: string
  returnFocusTarget: HTMLElement | null
  onEscape: () => void
  escapeDisabled: boolean
}

export function useDialogFocusTrap({
  dialogRef,
  initialFocusSelector,
  returnFocusTarget,
  onEscape,
  escapeDisabled,
}: UseDialogFocusTrapOptions) {
  useEffect(() => {
    return () => {
      if (returnFocusTarget != null && returnFocusTarget.isConnected) {
        returnFocusTarget.focus()
      }
    }
  }, [returnFocusTarget])

  useLayoutEffect(() => {
    const dialog = dialogRef.current
    if (dialog == null) return
    const preferred =
      initialFocusSelector != null
        ? dialog.querySelector<HTMLElement>(initialFocusSelector)
        : null
    const focusable = getFocusableElements(dialog)
    const target = preferred ?? focusable[0] ?? dialog
    target.focus()
  }, [dialogRef, initialFocusSelector])

  useEffect(() => {
    const handleGlobalKeyDown = (event: globalThis.KeyboardEvent) => {
      if (event.defaultPrevented) return
      if (event.key === 'Escape') {
        event.preventDefault()
        if (!escapeDisabled) onEscape()
        return
      }
      if (event.key !== 'Tab') return
      const dialog = dialogRef.current
      if (dialog == null) return
      const focusable = getFocusableElements(dialog)
      if (focusable.length === 0) {
        event.preventDefault()
        dialog.focus()
        return
      }
      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      const active = document.activeElement
      const index = active instanceof HTMLElement ? focusable.indexOf(active) : -1
      if (index === -1) {
        event.preventDefault()
        ;(event.shiftKey ? last : first).focus()
      } else if (event.shiftKey && index === 0) {
        event.preventDefault()
        last.focus()
      } else if (!event.shiftKey && index === focusable.length - 1) {
        event.preventDefault()
        first.focus()
      }
    }
    window.addEventListener('keydown', handleGlobalKeyDown)
    return () => window.removeEventListener('keydown', handleGlobalKeyDown)
  }, [dialogRef, escapeDisabled, onEscape])
}
