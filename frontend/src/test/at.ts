/** Element `index` of `items`, negative from the end; a missing one fails the test. */
export function at<T>(items: readonly T[], index: number): T {
  const item = items.at(index)
  if (item === undefined) {
    throw new Error(
      `no element at index ${String(index)}, length ${String(items.length)}`,
    )
  }
  return item
}

/** The first `n` elements of `items` as a tuple; a shorter list fails the test. */
export function erste<T>(items: readonly T[], n: 1): [T]
export function erste<T>(items: readonly T[], n: 2): [T, T]
export function erste<T>(items: readonly T[], n: 3): [T, T, T]
export function erste<T>(items: readonly T[], n: number): T[] {
  return Array.from({ length: n }, (_, index) => at(items, index))
}
