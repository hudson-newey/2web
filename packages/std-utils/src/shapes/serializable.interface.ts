import type { ObjectType } from "../../../typescript";

export interface Serializable<T extends ObjectType = ObjectType> {
  serialize(): T;
}
