# Restaurant frontend

Next.js interface for the Go API in the repository root.

## Run locally

1. Start the Go API from the repository root:

   ```powershell
   $env:FRONTEND_ORIGIN = "http://localhost:3001"
   $env:ADMIN_SIGNUP_INVITE_CODE = "choose-a-long-random-invite"
   go run .
   ```

2. In `frontend`, install dependencies and start Next.js:

   ```powershell
   npm install
   Copy-Item .env.example .env.local
   npm run dev
   ```

3. Open <http://localhost:3001>.

The public menu uses `GET /menus` and `GET /menus/:id`. Customer and admin
sign-in use `POST /login`; customer signup uses `POST /signup`; invitation
gated admin signup uses `POST /admin/signup`. The admin dashboard uses the
existing protected menu create, update, and delete endpoints.

Guests and customers can add meals to the shopping bag and order without signing
in through `POST /guest-orders`. Guest orders have no profile or rewards.
Customers can also submit orders through `POST /orders` and view points and order
history at `/profile` (backed by `GET /profile`). Paid orders earn 10 points each;
redeeming a meal costs 50 points. Admins do not see customer cart controls.
Bag selections are kept in the browser between visits.

Set `ADMIN_SIGNUP_INVITE_CODE` only in the backend process environment. Do not
put the invite code in frontend environment variables or commit it to source.
Public signup always creates a regular user; admin role assignment is handled
only by the invitation-gated backend endpoint.
