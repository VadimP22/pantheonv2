type ElementSnapshot = {
  inert: string | null
  ariaHidden: string | null
}

type BodyOverflowSnapshot = {
  overflow: string
  overflowPriority: string
  overflowX: string
  overflowXPriority: string
  overflowY: string
  overflowYPriority: string
}

const activeRoots = new Set<Element>()
const snapshots = new Map<Element, ElementSnapshot>()
let bodyOverflowSnapshot: BodyOverflowSnapshot | null = null

function snapshotElement(element: Element): ElementSnapshot {
  return {
    inert: element.getAttribute('inert'),
    ariaHidden: element.getAttribute('aria-hidden'),
  }
}

function restoreElement(element: Element, snapshot: ElementSnapshot) {
  if (snapshot.inert === null) {
    element.removeAttribute('inert')
  } else {
    element.setAttribute('inert', snapshot.inert)
  }
  if (snapshot.ariaHidden === null) {
    element.removeAttribute('aria-hidden')
  } else {
    element.setAttribute('aria-hidden', snapshot.ariaHidden)
  }
}

function hideElement(element: Element) {
  if (!snapshots.has(element)) {
    snapshots.set(element, snapshotElement(element))
  }
  element.setAttribute('inert', '')
  element.setAttribute('aria-hidden', 'true')
}

function restoreElementAndForget(element: Element) {
  const snapshot = snapshots.get(element)
  if (snapshot == null) return
  restoreElement(element, snapshot)
  snapshots.delete(element)
}

function applyBackgroundIsolation() {
  for (const element of Array.from(document.body.children)) {
    if (activeRoots.has(element)) continue
    hideElement(element)
  }
}

function captureBodyOverflow(): BodyOverflowSnapshot {
  const style = document.body.style
  return {
    overflow: style.getPropertyValue('overflow'),
    overflowPriority: style.getPropertyPriority('overflow'),
    overflowX: style.getPropertyValue('overflow-x'),
    overflowXPriority: style.getPropertyPriority('overflow-x'),
    overflowY: style.getPropertyValue('overflow-y'),
    overflowYPriority: style.getPropertyPriority('overflow-y'),
  }
}

function lockBodyScroll() {
  bodyOverflowSnapshot = captureBodyOverflow()
  document.body.style.setProperty('overflow', 'hidden', 'important')
}

function restoreBodyOverflow(snapshot: BodyOverflowSnapshot) {
  const style = document.body.style
  const restoreProperty = (property: string, value: string, priority: string) => {
    if (value === '') {
      style.removeProperty(property)
    } else {
      style.setProperty(property, value, priority)
    }
  }
  restoreProperty('overflow', snapshot.overflow, snapshot.overflowPriority)
  restoreProperty('overflow-x', snapshot.overflowX, snapshot.overflowXPriority)
  restoreProperty('overflow-y', snapshot.overflowY, snapshot.overflowYPriority)
}

export function acquireModalLayer(root: Element): () => void {
  activeRoots.add(root)
  restoreElementAndForget(root)
  if (activeRoots.size === 1) {
    lockBodyScroll()
  }
  applyBackgroundIsolation()

  let released = false
  return () => {
    if (released) return
    released = true
    activeRoots.delete(root)
    if (activeRoots.size === 0) {
      for (const [element, snapshot] of Array.from(snapshots.entries())) {
        restoreElement(element, snapshot)
      }
      snapshots.clear()
      if (bodyOverflowSnapshot != null) {
        restoreBodyOverflow(bodyOverflowSnapshot)
        bodyOverflowSnapshot = null
      }
      return
    }
    applyBackgroundIsolation()
  }
}
