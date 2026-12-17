/**
 * A cached return value. Wrapped so that a memoized `undefined` (or any other
 * falsy value) is distinguishable from "nothing cached here".
 */
interface MemoEntry<U> {
  value: U;
}

/**
 * One node in the argument trie. Values inside the child stores are always
 * other nodes; the cached return value lives on the node itself via `entry`.
 */
interface MemoNode<U> {
  // Children keyed by object (or function) arguments. Weak so that once a
  // caller drops an argument object, its cached subtree can be garbage
  // collected too.
  weak: WeakMap<object, MemoNode<U>>;
  // Children keyed by primitive arguments (string, number, boolean, bigint,
  // symbol, null, undefined), which cannot be used as WeakMap keys.
  map: Map<any, MemoNode<U>>;
  // The cached return value for calls whose argument list ends at this node.
  // Only present after a call with this exact argument path has completed.
  entry?: MemoEntry<U>;
}

function isObjectLike(value: unknown): value is object {
  return (
    (value !== null && typeof value === "object") ||
    typeof value === "function"
  );
}

/**
 * @summary
 * Memoizes a functions input/outputs.
 * Functions must be pure.
 * This works best on long-running, expensive, or hot path functions. Benchmark
 * before reaching for this helper.
 *
 * Calls are keyed on the arguments themselves using Object.is semantics, so
 * passing the same object reference twice returns the memoized value. Passing
 * a structurally-equal-but-distinct object will miss the cache.
 *
 * @example
 * ```ts
 * class User {
 *   readonly getFriends = memo(() => {
 *     return injector(DbFacade).queryFriends(this.id);
 *   });
 * }
 *
 * const me = new User();
 *
 * console.log(me.getFriends());
 * // ^Will cause an expensive database query
 *
 * console.log(me.getFriends());
 * // ^Will use a memoized version
 * ```
 */
export function memo<const T extends unknown[], const U>(
  fn: (...args: T) => U,
) {
  const makeNode = (): MemoNode<U> => ({
    weak: new WeakMap(),
    map: new Map(),
  });

  const root = makeNode();

  return (...args: T): U => {
    // Walk down the trie, one level per argument. Note that we key on the
    // argument values, never on the `args` array, because rest args produce a
    // fresh array on every call and would never match a previous key.
    let node = root;
    for (const arg of args) {
      let child: MemoNode<U> | undefined;
      if (isObjectLike(arg)) {
        child = node.weak.get(arg);
        if (child === undefined) {
          child = makeNode();
          node.weak.set(arg, child);
        }
      } else {
        child = node.map.get(arg);
        if (child === undefined) {
          child = makeNode();
          node.map.set(arg, child);
        }
      }
      node = child;
    }

    if (node.entry !== undefined) {
      return node.entry.value;
    }

    const result = fn(...args);
    node.entry = { value: result };

    return result;
  };
}
