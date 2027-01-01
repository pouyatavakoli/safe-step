# Authentication and authorisation

- **Authentication** answers "who are you?"
- **Authorisation** answers "what are you allowed to do?"

| Question | Our choice | Main reason |
|---|---|---|
| Authentication | Server sessions, with the session ID in a cookie | We must be able to end access immediately |
| Authorisation | RBAC, plus permissions that can be limited to a city | Admins need different powers in different cities |

This file explains the choices. [RULES.md](RULES.md) holds the business rules. If the two disagree, RULES.md is right and this file needs fixing.

## What SafeStep needs

The choices follow from these facts about the project:

1. There is one website and one Go API. No mobile app or other service shares the login.
2. Access must end at once when someone logs out, resets their password, is banned or loses a permission.
3. Admins are trusted with only part of the system, often in only one city.
4. The API already reads the user and their bans from PostgreSQL before every write, and their permissions before every admin action.

## Authentication: server sessions

### How it works

```mermaid
sequenceDiagram
    participant B as Browser
    participant N as Next.js
    participant A as Go API
    participant D as PostgreSQL
    B->>N: Email and password
    N->>A: Forward the request
    A->>D: Find the user
    A->>A: Check the password with bcrypt
    A->>D: Save the hash of a new session ID
    A-->>B: Set a cookie with the session ID
    Note over B,D: Later requests
    B->>N: Request with the cookie
    N->>A: Forward the request
    A->>D: Find the session by hash, then the user
    A-->>B: Response for that user
```

1. After a correct login, the API creates a session ID from 32 secure random bytes.
2. The browser keeps the ID in a cookie. The database stores only its SHA-256 hash.
3. On each request, the API hashes the cookie value and looks for a session that has not expired.
4. Logging out deletes the session row, so the cookie stops working even if someone copied it.

**Why store only a hash?** Someone who reads the database cannot use the hashes to log in.

**Why SHA-256 here but bcrypt for passwords?** People choose passwords that can be guessed, so checking one must be slow. A session ID is 32 random bytes and cannot be guessed, so a fast hash is safe, and it runs on every request.

### Options compared

| | Server sessions | JWT in a cookie | JWT access and refresh tokens |
|---|---|---|---|
| What the browser holds | A random ID with no meaning | A signed token with user data | A short-lived token and a longer refresh token |
| What the server stores | One row per session | Nothing | Refresh tokens |
| Logout | Immediate | A copied token works until it expires | A copied access token works until it expires |
| End all of a user's sessions | Delete their rows | Needs extra storage | Delete refresh tokens, then wait for access tokens to expire |
| Role changes | Apply on the next request | Old role stays in the token until it expires | Old role stays until the next refresh |
| Database lookup to identify the user | Yes | No | Only when refreshing |
| Signing key to protect | No | Yes | Yes |
| Best suited to | One website with one backend | Several services that trust the same login | Mobile apps and larger systems |

### Why we chose sessions

**JWT's main advantage does not help us.** A JWT identifies the user without a database lookup. SafeStep still has to check bans and permissions in the database, because they can change at any moment. We would keep the lookups and take on the disadvantages.

**We need to end access immediately.** A signed JWT stays valid until it expires. To cancel one early, the server must keep a list of cancelled tokens and check it on every request. That is a session table under another name.

**There is less to get wrong.** Sessions need no signing key, no algorithm choice and no refresh logic.

**The team already knows the pattern.** Password reset and email verification tokens (T08) are also random values stored as SHA-256 hashes.

### What it costs us

| Downside | How we handle it |
|---|---|
| An extra database lookup on each request | The hash column has a unique index, so the lookup is small |
| Expired sessions build up | The API deletes them at startup and once an hour |
| Several API servers would need shared sessions | They would share PostgreSQL, so this already works |
| Browsers send cookies automatically, which allows CSRF | See "Protecting the cookie" below |

JWT in a cookie would need the same CSRF protection. Keeping a JWT in `localStorage` avoids CSRF, but any malicious script on the page could then read the token. An `HttpOnly` cookie cannot be read by scripts.

### Protecting the cookie

| Setting | Value | Why |
|---|---|---|
| `HttpOnly` | On | Page scripts cannot read the session ID |
| `Secure` | On, except in local development | The cookie is sent only over HTTPS |
| `SameSite` | `Lax` | Other sites cannot send it with their POST requests, but normal links to SafeStep still work |
| `Path` | `/` | The whole site uses one login |
| Lifetime | 7 or 30 days | Matches the session in the database |

`SameSite` is not enough on its own, so the API also rejects cross-origin requests that change data, using Go's `http.CrossOriginProtection`. It trusts the address in `APP_URL`. That check always allows `GET`, so **a `GET` request must never change data**.

The browser talks only to Next.js, which forwards `/api` requests to Go. Everything is on one origin, so the cookie needs no CORS setup.

### Session length

- A normal login lasts **7 days**.
- With "Stay signed in" ticked, it lasts **30 days**. The box is not ticked by default.
- Using the site does not extend a session, so a stolen one always has a fixed end.
- Every login creates a new session ID, so an ID planted before login is useless.
- A password reset ends all of the user's sessions.

Longer sessions are more convenient but riskier on shared computers. That is why the longer one is the user's choice.

## Authorisation: RBAC with scoped permissions

### Roles

| Role | Who it is | How the API decides |
|---|---|---|
| Guest | Anyone not logged in | No valid session |
| User | Anyone with an account | Valid session |
| Admin | A user approved by the owner | `is_admin` is true and `removed_at` is null |
| Owner | The one person in charge | `is_owner` is true |

Each role can do everything the role above it can, with two exceptions: only guests register and log in, and only ordinary users apply to become an admin.

A role alone gives an admin no special powers. They also need a **permission**, such as `content.moderate`, given to them as a grant. Some permissions can be limited to one city. The owner has every permission.

**Example:** Sara is an admin with `content.moderate` for one city. Sara can remove a review there, but not in another city, and cannot ban anyone.

### Options compared

| | Pure RBAC | RBAC with scoped permissions | Separate rules for every resource |
|---|---|---|---|
| How it works | Each role has a fixed set of permissions | A few roles, plus permissions given to each admin | Every item has its own access list |
| Simple to explain | Yes | Mostly | No |
| Different powers for each admin | Needs a new role for each combination | Yes | Yes |
| Limits by city | Needs a role for each city | Yes | Yes |
| Work to manage | Low at first, then grows with the number of roles | Low | High |

### Why we chose it

**Pure RBAC would need too many roles.** A moderator for one city, a moderator for another and a moderator who can also review reports would be three roles. Every new city would add more.

**Admins get only what they need.** A new admin starts with no permissions. If an admin account is stolen, the damage is limited to that admin's grants.

**The simple parts stay simple.** Four roles are enough to decide which pages someone sees. Only admin actions need the detailed check.

**It is already built.** The schema, the `can` check and RULES.md use this model.

### What it costs us

- "Is this person an admin?" is not enough. Code must ask "does this person hold this permission in this city?"
- Someone must manage grants. RULES.md limits this: admins can give only permissions they hold, with the same or narrower scope, and nobody can change their own.

### Who can do what

| Action | Guest | User | Admin | Owner |
|---|---|---|---|---|
| See the city list, map, and content in open cities | Yes | Yes | Yes | Yes |
| Register and log in | Yes | | | |
| Write reviews, add images, reply, vote and report | No | Yes | Yes | Yes |
| Edit or delete own content | No | Yes | Yes | Yes |
| Apply to become an admin | No | With enough karma | No | No |
| Manage neighbourhoods, moderate content, review reports, view statistics | No | No | With the permission, possibly for one city | Yes |
| Manage cities, users, bans, review aspects, settings and admins | No | No | With the permission | Yes |
| Decide admin applications | No | No | No | Yes |

| Page | Guest | User | Admin | Owner |
|---|---|---|---|---|
| Home, register, login and password reset | Yes | Yes | Yes | Yes |
| `/account` | Sent to login | Yes | Yes | Yes |
| `/admin` | Sent to login | "No access" page | Yes | Yes |

Bans and locked cities apply on top of this table:

- A banned user can log in, read and reset their password, but cannot write, upload images, vote or report. A banned admin's permissions stop working.
- Nobody can open or review a neighbourhood in a locked city.

### Where the checks happen

**The Go API makes every access decision.** Next.js hides pages and buttons that a person cannot use, but only for convenience. Anyone can call the API directly without the website.

| Layer | What it checks |
|---|---|
| Next.js | Which pages and buttons to show |
| API middleware | Whether the person is logged in, their role, and permissions that are not limited to a city |
| Service layer | City permissions, bans, locked cities and content ownership |

City permissions are checked in the service layer because only that layer knows which city an item belongs to.

The API answers **401** when it does not know who you are, and **403** when it knows but you are not allowed.

## Account rules

| Rule | Reason |
|---|---|
| Registering also logs the user in, for 7 days | The user has just typed their password, so asking again adds nothing |
| Users can log in before verifying their email | Without `MAILER=smtp`, email is only written to the server log |
| Login errors do not say whether the email or the password was wrong | Otherwise login would reveal who has an account |
| The forgot password and resend pages always show the same message | Same reason |
| Users and admins share one login page | It is one kind of account, and the role is checked after login |

**Requiring verified emails later.** The `REQUIRE_VERIFIED_EMAIL` setting (T31) is off by default. When on, only verified users can log in. The rule is kept in one function, so it can change without touching the rest of the code.

**One accepted risk.** Registration does say when an email is already in use, and offers links to log in or reset the password. This reveals that an account exists. We accept it because:

- Without the message, someone who forgot they had an account would be stuck.
- It reveals only that the account exists, not the name, city or activity behind it.
- Registration attempts are limited, so checking a long list of emails is slow.

### Limits on attempts

| Action | Limit | Reason |
|---|---|---|
| Failed logins for one email from one IP address | 5 in 15 minutes | Allows a few typing mistakes but makes guessing slow |
| Failed logins from one IP address | 20 in 15 minutes | Slows someone trying many accounts, with room for people sharing a network |
| Registration attempts from one IP address | 10 in 1 hour | Slows checking which emails have accounts, and creating many fake accounts |
| Reset and verification emails to one address | 3 in 1 hour | Stops our email being used to spam someone |

Failed logins are counted by email **and** IP address. Counting by email alone would let anyone lock another person out by typing wrong passwords. The cost is that an attacker using many IP addresses is slowed down less.

These numbers are starting points, not measurements. Review them once there is real use.

## When to rethink this

| If this happens | Then consider |
|---|---|
| A mobile app or another company needs to use the API | Access and refresh tokens for those clients |
| Session lookups become a measured performance problem | A cache in front of the sessions table |
| Many admins need the same set of permissions | Named groups of permissions |
| The site opens to the public | Real email, `REQUIRE_VERIFIED_EMAIL`, and two-factor login for admins |

## References

- [OWASP: Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
- [OWASP: CSRF Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)
- [OWASP: Authorization](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html)
- [RFC 7519: JSON Web Token](https://www.rfc-editor.org/rfc/rfc7519)
- [NIST: Role Based Access Control](https://csrc.nist.gov/projects/role-based-access-control)
- [Go: `http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection)
