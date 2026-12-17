# 2Web Language

## State Management Solutions

```ts
fetchCurrentUser() =>
    (({ body }) => body) =>
        getReviews() =>
        getUser() =>
            ({ isAdmin }) => isAdmin;
            ({ username }) => username;
            ({ friends }) => friends;
            ({ id }, { reviews }) =>
                starRating(id, reviews) => starRating;
                isPositive(id, reviews) => isPositive;

            ({ id }) => getContactDetails(id)
                ({ phoneNumber }) => phoneNumber;
                ({ email}) => email;
                    ({ email } => isValidEmail()) => isValidEmail
                ({ address }) => address;
                    ({ email } => isValidAddress()) => isValidEmail
```

```ts
source currentUser <- fetchCurrentUser().body

user <- getUser(currentUser.id)
    -> isAdmin
    -> username
    -> friends
    -> starRating
    -> isPositive
    -> contact
        -> phoneNumber
        -> email
            -> validEmail
        -> address
            -> validAddress

reviews <- getReviews(currentUser.id)
    -> starRating
    -> isPositive
```

```ts
const currentUser = await fetchCurrentUser() {
    user = getUser(currentUser.id) {
        isAdmin,
        username,
        friends,
        starRating = starRating(user.id, reviews),
        isPositive = isPositive(user.id, reviews),
        contact = getContactDetails(user.id) {
            email    { validEmail = isValidEmail(email) },
            address  { validAddress = isValidAddress(address) },
        },
    },
    reviews = getReviews(currentUser.id),
};
```

```ts
const currentUser = await fetchCurrentUser();

const reviews = getReviews(currentUser.id);

const user = state(getUser(currentUser.id), $ => ({
    isAdmin:    $.isAdmin,
    username:   $.username,
    friends:    $.friends,
    starRating: starRating($.id, reviews),
    isPositive: isPositive($.id, reviews),

    contact: state(getContactDetails($.id), $ => ({
        email:        $.email,
        validEmail:   isValidEmail($.email),
        address:      $.address,
        validAddress: isValidAddress($.address),   // bug still glaring
    })),
}));
```

```ts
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
