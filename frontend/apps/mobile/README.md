# WiChat mobile (`mobile-client`)

Expo (React Native) client for WiChat — scaffold only. Uses **Expo Router**, **TanStack Query v5**, and shared packages `@wichat/api-client` + `@wichat/contracts`, aligned with `frontend/apps/web`.

This slice proves install, lint, typecheck, Metro bundling (including pnpm workspace packages), and **React Native Web** (`pnpm dev:web`). It does **not** include auth UI, chat, or push.

**Stack:** Expo SDK 57 (React Native 0.86, React 19.2) — the official `create-expo-app` default as of Dec 2026. Latest stable is SDK 58.1.1 (React Native 0.88, React 19.3, Dec 2, 2026); upgrade with `npx expo install expo@^58.0.0 --fix` (check Expo Go availability for SDK 58 before relying on the Expo Go QR path).

## Prerequisites

- Node v24.x and pnpm 10.12.2 (from repo `frontend/package.json`)
- From repo: `cd frontend && pnpm install`

## Environment

Copy `.env.example` to `.env` in this directory (or export vars in your shell). Expo reads `EXPO_PUBLIC_*` at bundle time.

| Variable              | Purpose                                                                                           |
| --------------------- | ------------------------------------------------------------------------------------------------- |
| `EXPO_PUBLIC_API_URL` | API gateway origin, e.g. `http://localhost:3000` (default if unset). REST uses `{origin}/api/v1`. |

On a **physical device**, `localhost` is the device itself — use your dev machine's LAN IP or a tunneled URL instead.

## Development loop

### Quality (CI-style)

```bash
cd frontend
pnpm check:mobile
# or: pnpm --filter mobile-client check
```

Runs Prettier check, ESLint (`--max-warnings 0`), and `tsc --noEmit`.

### Expo dev server (device / simulator)

```bash
cd frontend/apps/mobile
pnpm dev
```

- **Expo Go (physical device):** scan the QR code; ensure `EXPO_PUBLIC_API_URL` reaches your gateway from the phone.
- **iOS Simulator (macOS):** press `i` in the Expo CLI, or open Simulator and load the project from the dev menu.
- **Android Emulator:** start an AVD, press `a` in the Expo CLI, or use `adb reverse` so the emulator can reach `localhost` on the host (document your team's port mapping when gateway is not on the default port).

### Browser (Linux-friendly smoke path)

```bash
pnpm dev:web
```

Runs the same app via **React Native Web** (Metro). Use this when you cannot run iOS/Android native builds (e.g. Linux CI/VM).

### EAS development builds

For native modules or a fixed runtime outside Expo Go, use [EAS Build](https://docs.expo.dev/build/introduction/) development profiles. That requires an Expo account, `eas-cli`, and `eas.json` (not added in this scaffold). Install the resulting build on a device and point `EXPO_PUBLIC_API_URL` at your gateway.

### Health check

```bash
npx expo-doctor
```

Run from `frontend/apps/mobile` after install to catch SDK / dependency mismatches.

## API wiring

- `integrations/api-client.ts` — `createApiClient()` with `createMemoryTokenStorage()` and `getApiV1BaseUrl()`.
- Home screen calls **`GET /users/check-username`** through the shared client (Zod: `CheckUsernameResponseSchema`) as an unauthenticated probe.

### TODOs (next slices)

- **Auth flow:** login/register mutations, persist access token in memory (or secure storage), session via `GET /auth/me` with `UserSchema`. See web `services/auth/*`.
- **Chat / realtime:** WebSocket client + Query cache updates (not started).
- **Push:** deferred.

## Appetize.io (browser-native simulator)

Expo does **not** provide a maintained, one-click “open in Appetize” flow tied to `expo start` in current SDK generations. Shipping a binary to [Appetize.io](https://appetize.io/) is a **separate** step: you need an **EAS Build** (or local) artifact — an iOS simulator `.app` (EAS build profile with `simulator: true`) or an Android `.apk` — plus an **Appetize account** (free tier has limited streaming minutes; see [appetize.io/pricing](https://appetize.io/pricing)), then upload the artifact in Appetize's dashboard. Treat Appetize as optional third-party hosting, not a substitute for `pnpm dev:web` or Expo Go.

## Monorepo notes

- Metro is configured in `metro.config.js` for **pnpm** workspaces (`watchFolders`, `nodeModulesPaths`, symlink resolution).
- Import workspace packages by subpath (no barrel `index.ts`); match `wichat-no-export-barrels` rules.

## Known client caveat (shared package)

`@wichat/api-client` uses `err instanceof DOMException` on network failures. Verify DOMException exists in your React Native / Hermes runtime; if not, that branch can throw `ReferenceError` instead of `ApiError("error.network")`. Fix belongs in `frontend/packages/api-client`, not in this app.
