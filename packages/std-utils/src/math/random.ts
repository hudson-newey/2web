import { assert } from "node:console";
import type { MinMax } from "../shapes/minMax.interface";

/**
 * @summary
 * A pseudo random function to get a random number in a range.
 * This function is NOT considered cryptographically secure.
 */
export function random(params: Partial<MinMax>): number {
    const { min = 0, max = 1 } = params;
    assert(
        () => min <= max,
        `min value '${min}' must be <= max value '${max}'`,
    );

    return Math.random() * (max - min) + min;
}
