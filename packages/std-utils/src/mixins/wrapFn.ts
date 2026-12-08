/**
 * @summary
 * Creates a new "wrapped" function that performs some action before executing
 * the original callback.
 */
export function wrapFn<const T extends unknown[], const U>(
  fn: (...args: T) => U,
  ...beforeFns: ((...args: NoInfer<T>) => void)[]
) {
  return (...args: T): U => {
    beforeFns.forEach((hook) => hook(...args));
    return fn(...args);
  };
}
