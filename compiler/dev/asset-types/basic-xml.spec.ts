import { beforeEach, it } from "vitest";
import { navigateToPage } from "../tests/helpers/fixture";
import { assertNoErrors } from "../tests/helpers/assertions";

beforeEach(async () => {
  await navigateToPage("asset-types/basic-xml.xml");
});

it("has no errors", () => {
  assertNoErrors();
});
