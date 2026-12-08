import { assert } from "../../../iron";

export interface IRange {
  readonly start: number;
  readonly stop: number;
}

export function range(params: Readonly<IRange>): number[] {
  const { start, stop } = params;
  assert(
    () => start < stop,
    `start value '${start}' must be <= to end value '${stop}'`,
  );

  return Array.from({ length: stop - start }).map((_, i) => i);
}
