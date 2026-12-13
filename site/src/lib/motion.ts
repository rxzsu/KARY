const ease = [0.22, 1, 0.36, 1] as const

/** Появление блока при попадании во вьюпорт. */
export function fadeUp(delay = 0, distance = 26) {
  return {
    initial: { opacity: 0, y: distance },
    whileInView: { opacity: 1, y: 0 },
    inViewOptions: { once: true, amount: 0.2 },
    transition: { duration: 0.7, delay, ease },
  }
}

/** То же, но с лёгким масштабом — для карточек и панелей. */
export function fadeScale(delay = 0) {
  return {
    initial: { opacity: 0, y: 22, scale: 0.98 },
    whileInView: { opacity: 1, y: 0, scale: 1 },
    inViewOptions: { once: true, amount: 0.2 },
    transition: { duration: 0.65, delay, ease },
  }
}

export const springy = { type: 'spring', stiffness: 320, damping: 24 } as const
