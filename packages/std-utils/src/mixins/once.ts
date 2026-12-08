import { wrapFn } from "./wrapFn";

const invokedCallbacks = new WeakSet<any>();

/**
 * @summary
 * Creates a function that can only be called once.
 *
 * @returns
 * Base function return type if the base function is executed.
 * undefined if the function has already been called before.
 *
 * @example
 * ```ts
 * readonly loginUser = once((user) => {
 *   // Do logic with user object
 * });
 * ```
 */
export function once<const T extends unknown[], U>(
  fn: (...args: T) => U,
): (...args: T) => U | undefined {
  const onceBeforeFn = () => {
    if (invokedCallbacks.has(fn)) return undefined;
    invokedCallbacks.add(fn);
  };

  return wrapFn(fn, onceBeforeFn);
}
