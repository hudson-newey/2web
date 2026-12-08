import type { ObjectType } from "../../../typescript";

export class DataModel<T extends ObjectType> {
  public constructor(data: T) {
    Object.assign(this, data);
  }
}
