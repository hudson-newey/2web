# @two-web/state

```ts
import { state } from "@two-web/state";

const session = state(
    await fetchCurrentUser(),
    subscribeSession(),
    (event) => ({ ...curr, isAdmin: isAdmin(event) }),
);

const reviews = state(
    await getReviews(session.user.id),
    subscribeReviews(session.user.id),
    (event) => ({ ...curr, reviews: event }),
);

const view = state(session, reviews, (session, reviews) => ({
    isAdmin:     session.isAdmin,
    username:    session.username,
    starRating:  computeStarRating(session.user.id, reviews),
    isPositive:  isPositive(session.user.id, reviews),

    contact: state(getContactDetails(session.user.id), details => ({
        email:      details.email,
        validEmail: isValidEmail(details.email),
    })),
}));
```
