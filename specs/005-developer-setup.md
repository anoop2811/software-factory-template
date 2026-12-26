# Restore a developer checkout

**Spec 005 · Developer setup · Codex · 2026-12-23 · Tier 1**

## 1. Overview

Use the trusted global Factory CLI to restore the ignored runtime of an initialized Git project.

## 2. Problem

A clone contains the launcher but lacks its executable. Initialization would change team
files and the disposable checkout contract cannot protect an active developer workspace.

## 3. User Stories

A teammate can start work after cloning, including with staged edits. A maintainer can
keep CI, hook policy and tracked files identical across developer machines.

## 4. Acceptance Criteria

1. In a real Git clone, the new launcher explains how to run setup before a runtime exists.
2. Restore the pinned authenticated release, preserve staged, unstaged and private work,
   and admit the installed launcher. Repeating setup preserves an intact installation.
3. Reject invalid selectors, changed public assets, exposed private paths, failed
   authentication, links and partial state without overwriting files.
4. For a portable launcher from another supported target, preserve the authenticated
   public selection and use the matching native private selection. Never run foreign code.

## 5. Functional Requirements

Read the version marker at the checkout root. Use the official release repository and
require the recorded source revision. Ignore ambient version overrides. Acquire a second
image only for a different declared origin. Validate the launcher against that image.
Keep CI preparation separate and retain previous release generation rules.

Accept owner-only public files from a Git clone made under `umask 077`.
Preserve those permissions on setup and repeat. Reject added permissions,
missing owner bits and subsequent drift in assets bound by the descriptor.

## 6. Non-Functional Requirements

Use confined writes, exclusive publication, the pending barrier and full admission checks.
Do not execute repository scripts, model calls, hooks, or application checks during setup.

## 7. Data Model

Track the release marker and public launcher. Only the runtime, controls, scaffold assets
and installation descriptor belong in ignored private storage. Origin and host must agree
on the tag and revision. Digest checks cover every selected file and the native binary.

## 8. API Contract

Run `factory setup` from the root with Git and authenticated GitHub CLI access.
Help is local. Exit 0 for a healthy selection, 2 for invalid arguments and 1 for failure.
Offer `./factory doctor` as the next explicit step in a trusted checkout.

## 9. Out of Scope

No repair of interrupted transactions, upgrades, local-only builds or dependency installs.
Older launchers require the original platform. A team upgrade enables portable launchers.

## 10. Open Questions

No blocking questions. Offline acquisition and automated recovery can be considered separately.

## 11. Decision Record

Decision 223. Separate the developer operation from disposable CI preparation.
[ADR-0158](../docs/adr/0158-developer-checkout-permissions.md) covers restrictive
checkout permissions and installed integrity checks.

## 12. Success Metrics

A new teammate can run the installed CLI after one command with zero tracked changes,
zero application commands run during setup and zero additional private files on repeat.
