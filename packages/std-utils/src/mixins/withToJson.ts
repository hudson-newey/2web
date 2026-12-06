import type { Constructor } from "../../../typescript";

/**
 * @summary
 *  Supports stingifying an objects created with a class.
 *
 * @example
 * ```ts
 * class Person extends withStrinify() {
 *   constructor(
 *     name: string,
 *     age: number,
 *   ) {}
 * }
 *
 * const you = new Person("You!", 42);
 * console.log(you);
 * ````
 */
export function withStringify<TBase extends Constructor>(Base: TBase) {
  return class A extends Base {
    public override toString(): string {
      return JSON.stringify(this);
    }
  };
}
