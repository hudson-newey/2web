import type { Brand } from "../../../typescript";

export type Id = Brand<number>;

export interface WithId {
  readonly id: Id;
}
