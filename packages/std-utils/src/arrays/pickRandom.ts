import { random } from "../math";

/**
 * @summary
 * Picks a random item from an array.
 */
export function pickRandom<const T>(arr: T[]): T | undefined {
    // Returning undefined here follows the normal pattern of accessing an index
    // that hasn't been populated in javascript.
    if (arr.length === 0) {
        return undefined;
    }

    // Arrays are 0-indexed while the length is 1-indexed.
    // Therefore, subtract 1 from the length.
    return arr[random({ min: 0, max: arr.length - 1 })];
}
