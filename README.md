# argon-stack

`argon-stack` is an interactive CLI for scaffolding a modern `Next.js` app with optional `Convex`, `Clerk`, `shadcn/ui`, and starter pages.

It builds projects from layered templates, installs dependencies with `pnpm`, and can initialize `shadcn/ui` for you.

## What It Generates

Every project starts with a base `Next.js` + `TypeScript` + Tailwind v4 app. You can then add these layers:

- `Convex`: backend client setup, `convex/` directory, schema, auth config, and a React provider.
- `Clerk`: auth pages, proxy, protected layout, and provider wiring.
- `shadcn/ui`: `components.json`, theme provider, and supporting UI utilities.
- `Starter pages`: a simple landing page plus auth and dashboard flow. If you enable this, `Clerk` is enabled automatically.

## Prerequisites

To use the CLI to generate apps:

- `Node.js`
- `pnpm`
- Network access for dependency installation

To build this CLI from source:

- `Go 1.25.4+`

Optional, depending on the stack you choose:

- A `Convex` project
- A `Clerk` application

## Installation

### Run From Source

Clone the repository and run it directly:

```bash
git clone https://github.com/onlyargon/argon-stack.git
cd argon-stack
go run .
```

Build a local binary:

```bash
make build
./npm/bin/argon-stack-$(go env GOOS)-$(go env GOARCH)
```

### Install the Local CLI Command

If you want an `argon-stack` command on your machine from this repo:

```bash
make build
cd npm
npm link
argon-stack
```

### Use the Node Wrapper

This repo includes a Node launcher at `npm/bin/argon-stack` that selects the correct platform binary from:

- `darwin-arm64`
- `darwin-amd64`
- `linux-arm64`
- `linux-amd64`
- `windows-amd64`

If the matching binary is missing, the wrapper exits with an error and tells you to build it first.

## Version

```bash
go run . --version
```

Current version in this repo: `0.1.1`

## Usage

Start the CLI:

```bash
go run .
```

You will be prompted for:

1. `Project name`
2. `Add Convex (backend + realtime DB)?`
3. `Add Clerk (auth + protected routes)?`
4. `Add shadcn/ui v2 (Base UI primitives)?`
5. `Add starter pages (landing, auth, dashboard)?`
6. `Proceed?`

Example session:

```text
Project name (my-app): acme-app
Add Convex (backend + realtime DB)? [Y/n]:
Add Clerk (auth + protected routes)? [Y/n]:
Add shadcn/ui v2 (Base UI primitives)? [Y/n]:
Add starter pages (landing, auth, dashboard)? [Y/n]:
Proceed? [Y/n]:
```

## CLI Behavior

- The project directory is created from the project name.
- If that directory already exists and is not empty, the CLI aborts.
- Templates are applied in layers: `base`, then any selected optional layers.
- After files are written, the CLI runs `pnpm install` inside the generated app.
- If `shadcn/ui` is enabled, the CLI also runs `pnpx shadcn@latest init -y -d`.
- If a post-scaffold command fails, the scaffold still finishes and prints a warning.
- There are no user-facing CLI flags yet other than `--version`.

## Generated Environment Variables

The scaffold writes `.env.example` only for the features you choose.

If `Convex` is enabled:

```env
NEXT_PUBLIC_CONVEX_URL=
CONVEX_DEPLOYMENT=
```

If `Clerk` is enabled:

```env
NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY=
CLERK_SECRET_KEY=
NEXT_PUBLIC_CLERK_SIGN_IN_URL=/sign-in
NEXT_PUBLIC_CLERK_SIGN_UP_URL=/sign-up
NEXT_PUBLIC_CLERK_AFTER_SIGN_IN_URL=/dashboard
NEXT_PUBLIC_CLERK_AFTER_SIGN_UP_URL=/dashboard
```

If both `Convex` and `Clerk` are enabled:

```env
CLERK_JWT_ISSUER_DOMAIN=
```

After scaffolding, copy and fill the env file when applicable:

```bash
cp .env.example .env.local
```

## After Scaffolding

The CLI now prints feature-specific next steps after generation. In practice, the flow is:

```bash
cd <project-name>
cp .env.example .env.local   # only if Clerk or Convex is enabled
```

Then fill the relevant variables in `.env.local`:

- Clerk: `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY`, `CLERK_SECRET_KEY`
- Convex: `NEXT_PUBLIC_CONVEX_URL`, `CONVEX_DEPLOYMENT`
- Clerk + Convex: `CLERK_JWT_ISSUER_DOMAIN`

Then run the generated app:

```bash
pnpx convex dev              # only if Convex is enabled
pnpm dev
```

If Clerk is enabled, open `http://localhost:3000/sign-up` to create the first user. Otherwise, open `http://localhost:3000`.

Generated app scripts:

- `pnpm dev`: starts `Next.js`; if `Convex` is enabled it first runs `pnpx convex dev --once`
- `pnpm build`: runs `next build`, or `pnpx convex deploy --cmd 'next build'` when `Convex` is enabled
- `pnpm start`: starts the production server
- `pnpm lint`: runs `next lint`

## Project Structure

The exact output depends on your choices, but a full scaffold can include files like:

```text
app/
  layout.tsx
  page.tsx
  (auth)/
  (protected)/
components/
  convex-client-provider.tsx
  theme-provider.tsx
convex/
  auth.config.ts
  schema.ts
lib/
  utils.ts
proxy.ts
components.json
.env.example
```

## What Each Option Adds

### Base

- `Next.js 16`
- `React 19`
- `TypeScript`
- Tailwind v4 setup
- `app/` router layout and starter homepage

### Convex

- `convex` dependency
- `convex/` directory with schema and auth config
- `ConvexClientProvider`
- `NEXT_PUBLIC_CONVEX_URL` based client wiring

### Clerk

- `@clerk/nextjs`
- `ClerkProvider` in the root layout
- `sign-in` and `sign-up` routes
- protected route proxy
- protected dashboard layout with `UserButton`

### shadcn/ui

- `components.json`
- theme provider via `next-themes`
- `sonner`, `lucide-react`, and utility packages

### Starter Pages

- landing page
- auth flow wiring
- dashboard entry route

## Developing This Repository

Common commands:

```bash
make dev
make build
make build-all
make clean
```

What they do:

- `make dev`: runs `go run .`
- `make build`: builds the binary for the current OS and architecture into `npm/bin/`
- `make build-all`: builds all bundled release binaries
- `make clean`: removes generated binaries from `npm/bin/`

## Notes and Limitations

- The CLI is currently interactive only.
- Platform support in the included wrapper is limited to the bundled binaries listed above.
- `Starter pages` currently assume an auth flow and will force-enable `Clerk`.
- `pnpm`, `pnpx`, and external service configuration must already be available on the machine running the scaffold.
