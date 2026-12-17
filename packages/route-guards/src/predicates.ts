import type { MaybeAsync } from "../../typescript";

type RedirectLocation = Parameters<Location["replace"]>[0];

/**
 * @returns undefined - If the route guard was successful
 * @returns RedirectLocation - If the user needs to redirect to another page
 */
export type RouteGuard = () =>
  | MaybeAsync<undefined>
  | MaybeAsync<RedirectLocation>;
