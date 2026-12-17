export function state<T extends typeof state, U>(
  args: T[],
  fn: (...args: T[]) => U,
) {
    return fn.call(args);
}
