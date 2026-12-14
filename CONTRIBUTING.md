# Contributing to andtls

Thanks for stopping by. andtls is a terminal UI for Android ADB, written in Go.
Bug reports, fixes, and small features are all welcome.

## Reporting a bug

Open an issue with:

- what you did, step by step,
- what you expected to happen,
- what actually happened (error text or a screenshot helps),
- your OS, Go version, and how the device is connected (USB or Wi-Fi).

## Making a change

1. Fork the repo and create a branch: `fix/short-description` or `feat/short-description`.
2. Keep the change small and focused. One fix per pull request.
3. Preserve the existing functions, look, and controls unless the change is about them.
4. Add or update tests for what you changed.
5. Run the checks before opening the PR:

   ```sh
   go test ./...
   go vet ./...
   ```

   You need Go 1.25 or newer. `make build` builds the binary.

6. Open the pull request against `main` and describe what changed and how you tested it.

## Safety rules

andtls talks to real devices, so a few rules are not negotiable:

- Never run destructive operations (wipe, uninstall, reboot into recovery, …)
  on a connected device while developing. Test with mocks or dry runs.
- Validate anything that ends up in an `adb shell` command. No string
  interpolation of user input into shell commands.
- Destructive actions in the UI must ask for confirmation first.

## Review

Every PR gets a real review. If something needs changing, you will get a
comment saying exactly what and why, with an example where it helps. That is
not a rejection — fix it, push again, and we continue.

Commit messages in English, please.
