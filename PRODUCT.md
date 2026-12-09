# Codex Proxy Start

<!-- impeccable:product-schema 1 -->

## Platform

adaptive

Windows x64 and macOS arm64 / amd64 native desktop utility. Linux is outside scope.

## Stack

Go and MyGO native controls. No WebView or web frontend.

## Users

Chinese-speaking users who already run a local HTTP proxy, commonly Clash, and want to start the Codex desktop app with it.

## Product Purpose

Start Codex through the local proxy and manage its desktop process. The compact 460x420 light window has a centered status circle, two explicit start/restart and stop buttons, and a top-right settings gear. The circle refreshes discovery and status; it never starts, stops or restarts Codex. Stop is disabled when not running. Refresh uses a smooth spinning arc with fade-in/out, stable text, a minimum visible duration and reduced-motion support. Existing processes change only after the user clicks a lifecycle button; start and restart verify HTTPS access to chatgpt.com through the configured proxy before changing the Codex process.

The local HTTP proxy defaults to 127.0.0.1:7897. The gear dialog edits the port used to start or restart Codex and tests the current input by requesting a public HTTPS resource on chatgpt.com. No inline brand lockup, proxy evidence or explanatory boilerplate. Proxy observations remain available through diagnostics. The interface is always light; no theme selector exists.

## Capabilities and Constraints

Windows uses package identity; macOS validates the Codex bundle identifier. Refresh running state every three seconds. Read main-process argv for explicit proxy evidence, skip Chromium children, and cache evidence by process identity. An absent proxy argument is not proof of direct traffic. A successful launch or listening port is not verified target connectivity.

The launcher passes proxy arguments and environment variables to the new Codex process. It clears any inherited NO_PROXY values in the new process. No global environment, Clash, TUN or system routing changes. No other application adapters, multiple profiles, authentication, domain bypass, interception engine, helper, service or driver.

Settings v2 persists the local proxy port. Read compatible v1 local HTTP / auto ports in memory and back up original bytes before the first v2 save. Ignore legacy themes. Preserve existing credentials and installed system components.

The desktop launcher uses one instance per user. Opening it again restores and focuses the existing window. Closing the main window quits Codex Proxy Start. Running Codex instances stay active. macOS supports cross-compilation. Developer ID signing, notarization, and real-device GUI and Codex network acceptance require macOS verification.

## Product Principles

- Status is visible immediately; uncertainty stays explicit.
- Native controls, concise Chinese copy, one blue accent on light neutral surfaces.
- Defaults remove setup steps; existing user processes remain untouched.
