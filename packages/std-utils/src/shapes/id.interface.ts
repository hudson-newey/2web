import type { Brand } from "../../../typescript";

export type Id = Brand<number>;

export interface IWithId {
  readonly id: Id;
}
