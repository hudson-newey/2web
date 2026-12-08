import { assert } from "../../../iron";

type ClampOptions =
  | { readonly min: number; readonly max?: undefined }
  | { readonly min?: undefined; readonly max: number }
  | { readonly min: number; readonly max: number };

export function clamp(value: number, options: ClampOptions): number {
  const { min, max } = options;
  if (min === undefined) {
    return Math.min(value, max);
  } else if (max === undefined) {
    return Math.max(value, min);
  }

  assert(
    () => min <= max,
    `min value '${min}' must be <= max value '${max}'`,
  );

  return Math.max(min, Math.min(max, value));
}
