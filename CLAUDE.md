# Cove — Claude Context

## Project Overview

Cove is a monorepo containing the Cove iOS app and (eventually) a web client, backend services, and shared packages. The iOS app uses SwiftUI with MVVM, Firebase Auth, Swift Package Manager, and targets iOS 26+. All app data comes from the Go services behind the `cove-api` gateway; Firebase is used only for sign-in (Firestore and Firebase Storage are retired).

**Repo layout:**

```
cove/
├── apps/                   # Client applications
│   └── ios/                # Swift / SwiftUI iOS app — see apps/ios/Cove/
├── services/               # Backend services
│   ├── cove-api/           # Go gateway: verifies Firebase tokens, routes to the services below
│   ├── cove-media/         # Go image service (signed imgproxy URLs)
│   ├── cove-catalog/       # Go service: categories and items
│   ├── cove-directory/     # Go service: businesses, places and vendors
│   └── cove-user/          # Go service: profiles, favorites, follows, interests, recommendations
├── packages/               # Shared Go code (entity, imgproxy); api-schema and design-tokens planned
├── deploy/                 # cove-migrate image (migrations + seeds) and the GAR cleanup policy
├── scripts/                # migration-order, migrate-fresh.sh, seed.sh, check-migration-versions.sh
├── seeds/                  # Demo data for staging and local databases (never prod)
└── docs/                   # Cross-cutting product/architecture docs
```

Backend services live under `services/` using the `cove-<name>` convention (e.g. `services/cove-api/`). `apps/` is reserved for client applications — the iOS app today, a web client later.

**iOS-specific:**

- **Required Xcode version: 26.4+** — `objectVersion = 100` requires Xcode 26.4+. CI selects Xcode 26.4.1 via `DEVELOPER_DIR=/Applications/Xcode_26.4.1.app/Contents/Developer`.
- All iOS commands (`swiftformat`, `swiftlint`, `bundle exec fastlane ...`) must be run from `apps/ios/`.

See `docs/README.md` for the full docs index. The most used: `IOS_APP_ARCHITECTURE.md`, `BACKEND_INFRASTRUCTURE.md`, `DATABASE_MIGRATIONS.md`, `DATA_MODEL.md`, `DESIGN_SYSTEM.md`, `QUICK_START.md`, `CI_CD_WORKFLOWS.md`.

---

## Git Workflow

### Switching branches

Always `git pull` immediately after switching to an existing branch — integration branches, `main`, and long-lived feature branches all receive commits from other contributors and agents. Starting work on a stale branch causes unnecessary conflicts.

```bash
git checkout integration/COVE-228-phase-1-gateway
git pull  # always — before touching anything
```

### Creating branches

Always set the remote upstream when pushing a new branch for the first time (`-u`). This lets subsequent `git pull` and `git push` calls work without specifying the remote explicitly.

```bash
git checkout -b feature/COVE-123-my-feature
# ... commit changes ...
git push -u origin feature/COVE-123-my-feature  # -u on first push, always
```

---

## Branch Naming

Format: `<label>/<REPO>-<issue-number>-<short-description-in-kebab-case>`

When no GitHub issue exists for the change, omit the `<REPO>-<issue-number>` segment:
`<label>/<short-description-in-kebab-case>`

The `<REPO>` prefix is always ALL CAPS and identifies which repo's issue tracker the number comes from. For this repo all issues live in `COVE` (`danicajiao/cove`). If a branch is opened in `danicajiao/homelab` for a cove issue, the prefix is still `COVE`.

| Label | Use |
|---|---|
| `feature/` | New screens or user-facing functionality |
| `enhancement/` | Improvements to existing features |
| `bugfix/` | Bug fixes |
| `docs/` | Documentation-only changes |
| `chore/` | Refactoring, cleanup, config, tooling |
| `integration/` | An epic's integration branch only (see "Integration branches"). Never used for a branch that makes changes of its own |

Examples — with issue:
- `feature/COVE-137-profile-view-model`
- `enhancement/COVE-66-improve-tab-navigation`
- `bugfix/COVE-3-fix-login-crash`

Example — integration branch:
- `integration/COVE-430-guest-browsing`

Examples — no issue (off-cycle fixes):
- `docs/update-readme`
- `chore/bump-cloudflared-2026-6`

---

## Commit Messages

Imperative mood, sentence case.

```
Add ProfileViewModel with Firebase Auth user data
```

- Start with a verb: `Add`, `Update`, `Fix`, `Refactor`, `Remove`, `Build`
- Keep the subject line under 72 characters
- PR merge commits include the PR number: `Build ProfileRowView (#145)`

---

## Networking

### Two backends — keep them separate

The app talks to two completely independent backends. Never mix them up:

| Backend | How to call it | Used for |
|---|---|---|
| Firebase | Firebase iOS SDK (`FirebaseAuth`) | Sign-in only (email, Apple, Google, Facebook) and the ID token sent to the gateway |
| cove-api gateway | `CoveAPIClient` | All app data, including image URLs via `CoveAPIImageRepository` |

Firestore and Firebase Storage are retired and no longer linked in the iOS target. Don't add them back: new data goes through a service behind the gateway.

### CoveAPIClient — the only path to cove-api

`CoveAPIClient` is the sole entry point for all cove-api calls. It wraps a `Client` generated by `swift-openapi-generator` from `openapi.yaml`. Do not add raw `URLSession` calls or a new HTTP wrapper — add the endpoint to the spec and expose it through `CoveAPIClient`.

```swift
// Correct
let health = try await CoveAPIClient.shared.health()

// Wrong — never do this
let url = URL(string: "https://api.coveapp.dev/health")!
let (data, _) = try await URLSession.shared.data(from: url)
```

### OpenAPI spec sync

The iOS copy of the spec lives at `apps/ios/Cove/Networking/Generated/openapi.yaml`. It is **not** auto-synced from `services/cove-api/api/openapi.yaml`. The app only consumes the gateway spec; each backing service also has its own spec under `services/<service>/api/openapi.yaml`. When the gateway spec changes, copy it manually and regenerate:

```bash
cp services/cove-api/api/openapi.yaml apps/ios/Cove/Networking/Generated/openapi.yaml
# Then build in Xcode (⌘B) — the plugin regenerates Types.swift and Client.swift
```

### Adding a new gateway endpoint

1. Add the route to the owning service's spec (e.g. `services/cove-user/api/openapi.yaml`) and to the gateway spec, `services/cove-api/api/openapi.yaml`
2. Copy the updated spec into iOS (command above)
3. Build — the generated `Client` now has a new method
4. Add a method to `CoveAPIClient.swift` that calls the generated method and unwraps the response enum into a plain Swift type

### APIEnvironment

`APIEnvironment.current` selects the server URL at compile time:
- **Debug** builds → `staging-api.coveapp.dev`
- **Release** builds → `api.coveapp.dev`

`CoveAPIClient` reads this automatically — no configuration needed at call sites.

---

## iOS Code Conventions

### Architecture — MVVM

- **Views** (`apps/ios/Cove/Views/`, `apps/ios/Cove/Components/`): SwiftUI only, no business logic
- **ViewModels** (`apps/ios/Cove/View Models/`): `ObservableObject`, marked `@MainActor`, one per major view
- **Models** (`apps/ios/Cove/Models/`): Data structures and global state (e.g. `AppState`, `FavoritesStore`, `FollowStore`). The shared enums `AuthState`, `AuthMethod` and `Path` live in `Models/AppState.swift`
- **Networking** (`apps/ios/Cove/Networking/`): `CoveAPIClient`, `APIEnvironment`, and repositories. ViewModels depend on repository protocols (`ItemRepository`, `UserRepository`, `FavoritesRepository`, `FollowRepository`, `ImageRepository`, `PlaceRepository`, `BusinessRepository`, `HomeRepository`) with the `CoveAPI*Repository` implementations as defaults, so they can be swapped in tests and previews
- **Styles** (`apps/ios/Cove/Styles/`): Custom `PrimitiveButtonStyle` implementations

### Naming

- Types: `PascalCase` — `HomeView`, `ItemDetailViewModel`, `DiscoveryItem`
- Properties/variables: `camelCase` — `viewModel`, `itemId`, `averageColor`
- Files: match the primary type — `HomeView.swift` contains `struct HomeView: View`

### View Patterns

```swift
// Top-level screen: owns the ViewModel
struct HomeView: View {
    @StateObject private var viewModel = HomeViewModel()
    @EnvironmentObject private var appState: AppState
}

// Child component: receives ViewModel from parent
struct ProfileHeaderView: View {
    @ObservedObject var viewModel: ProfileViewModel
}

// Complex views: extract content into a private struct
private struct ItemDetailContent: View { ... }
```

- Use `@StateObject` when the view owns and instantiates the ViewModel
- Use `@ObservedObject` when passing a ViewModel down to a child component
- Use `@EnvironmentObject` for global state (`AppState`, `FavoritesStore`, `FollowStore`)
- Extract large `body` blocks into private structs or computed properties
- Include `#Preview` at the bottom of every view file
- Load data with `.task { await viewModel.fetch...() }` so the work is cancelled when the view disappears

### Colors & Fonts

Always use semantic tokens — never hardcode hex values or use system colors. See `docs/DESIGN_SYSTEM.md` for the full token reference including all color groups, type scale, spacing, and radius values.

The four rules to remember:
- `Backgrounds.*` — canvas layers only (outermost `.background()` of a screen)
- `Fills.*` — component surfaces and non-text foreground elements (icons, shapes)
- `Text.*` — `.foregroundStyle()` on SwiftUI `Text` views only
- `Strokes.*` — `.strokeBorder()` on shapes and overlays, so borders stay inside the element (never `.stroke()`)

### Formatting

- Indentation: 4 spaces
- Max line width: 150 characters (SwiftFormat), 200 warning / 250 error (SwiftLint)
- No semicolons
- From `apps/ios/`, run `swiftformat .` before committing (config in `apps/ios/.swiftformat`)
- From `apps/ios/`, run `swiftlint` before committing and resolve any errors

---

## iOS File Organization

```
apps/ios/Cove/
├── Supporting Files/   # App entry point
├── Models/             # Data + global state
├── View Models/        # Business logic
├── Views/              # Screens (subfolders group related views, e.g. Profile/)
├── Components/         # Reusable UI components
├── Networking/         # CoveAPIClient, APIEnvironment, repositories, generated OpenAPI spec
├── Styles/             # Button styles and view modifiers
├── Constants/          # Design token constants (Spacing.swift, Radius.swift) and LevelOneCategories
└── Resources/          # Assets, fonts, Rive animations
```

Group new views in a subfolder when they belong to the same feature screen (e.g., `Views/Profile/`).

---

## Agent Workflows

Claude agents run in isolated git worktrees — each agent gets its own directory on disk and its own branch, allowing multiple agents to work on the codebase simultaneously without interfering with each other.

### Full Pipeline

```
github-project-planner
  └── creates epic + sub-issues on GitHub
        └── (optional) creates integration branch: integration/COVE-<epic-id>-<description>
              └── sub-issue is picked up by an agent
                    └── harness spins up a worktree: branch claude/<name>, isolated directory
                          └── agent renames branch: feature/COVE-<issue-id>-<desc>
                                └── agent implements, runs swiftformat + swiftlint from the affected app dir, commits, pushes
                                      └── PR created targeting integration branch (or main) with "Closes #<issue-id>"
                                            └── PRs merged into integration branch → tested
                                                  └── integration branch PR merged to main → epic closed
```

Multiple sub-issues can be in-flight simultaneously, each in its own worktree, each on its own branch. They never touch each other's files.

### Integration branches

Integration branches are optional and used for **cross-cutting epics** that span multiple apps/services (e.g. iOS + a backend service in the same epic). Single-area epics can target `main` directly.

- Integration branch name follows the convention: `integration/COVE-<epic-id>-<description>`. The `integration/` label marks a branch that collects sub-issue PRs; the sub-issue branches keep their own labels (`feature/`, `docs/`, ...)
- The integration branch is created from `main` at the time the epic is planned
- A PR from the integration branch to `main` is opened once all sub-issues are merged and tested. Its body must include `Closes #<epic-id>`: it targets `main`, so the keyword links the epic and closes it on merge
- Don't list sub-issues in the epic body or the integration PR body. The epic's sub-issues panel shows them with live progress; the integration PR links to the epic instead

### Issue and PR bodies: always use `--body-file`

When creating issues or PRs with `gh`, write the body to a temp file and pass it via `--body-file`. Never use inline `--body "..."` with multi-line content — backticks and other special characters get mangled by the shell.

```bash
cat > /tmp/body.md << 'EOF'
## Description
Body content with `backticks` and other special characters works fine here.
EOF

gh issue create --title "My issue" --body-file /tmp/body.md
gh pr create --title "My PR" --body-file /tmp/body.md
```

This applies to `gh issue edit` and `gh pr edit` as well — pass `--body-file` not `--body`.

### GitHub operations: use `gh`, not the MCP

All GitHub interactions in this project — issue reads/writes, PR creation, sub-issue linking, label lookups, GraphQL mutations — must go through the `gh` CLI. **Never call a `mcp__plugin_github_github__*` tool.**

Why: the GitHub MCP doesn't propagate into agent worktrees. Even when the parent Claude Code session has the plugin authenticated, agents spawned in worktrees see only the OAuth-stub tools (`authenticate` / `complete_authentication`) and silently fall back to `gh`, which produces inconsistent behavior across runs. Making `gh` the explicit and only path removes that ambiguity. `gh` is preauthenticated machine-wide, works in every worktree, and survives session restarts.

This rule applies to every agent **and** to the main session. If the MCP propagation gets fixed in a future Claude Code release, revisit — but until then, `gh` is the path.

### When you are running as an agent in a worktree

- You are already on an isolated branch (initially named `claude/<worktree-name>`) — do not run `git checkout -b`
- Rename the branch to follow the naming convention before pushing: `git branch -m <label>/COVE-<issue-id>-<description>`
- For iOS work: `cd apps/ios` before running `swiftformat .` and `swiftlint`
- Commit and push your changes to that branch
- Open a PR targeting the epic's integration branch (provided in your task prompt) or `main` if there is no epic
- Include `Closes #<issue-id>` in the PR description

### Pull request body format

Every PR body written to a `--body-file` must follow this layout. The `## Issue` section is required whenever the branch name contains `<REPO>-<ISSUE-NO>`; omit it for off-cycle branches with no associated issue.

**PR title rules:**
- Never include the issue reference in the title — no `(#373)`, `[#373]`, or similar suffix. The issue link belongs in the body (`## Issue` + `Closes #N`), not the title.
- Keep it under 72 characters, imperative mood, sentence case (matches commit message style).

```bash
cat > /tmp/pr-body.md << 'EOF'
## Issue

* <owner>/<repo>#<issue-number>

## Summary

<!-- What changed and why -->

## Test plan

- [ ] ...

Closes #<issue-number>

🤖 Generated with [Claude Code](https://claude.com/claude-code)
EOF

gh pr create --title "..." --body-file /tmp/pr-body.md
```

**Off-cycle PR (no issue)** — omit `## Issue` and `Closes #N`:

```bash
cat > /tmp/pr-body.md << 'EOF'
## Summary

<!-- What changed and why -->

## Test plan

- [ ] ...

🤖 Generated with [Claude Code](https://claude.com/claude-code)
EOF
```

### Pre-review AC check

Before opening a PR, fetch the associated issue and verify every Acceptance Criteria item is satisfied by the changes. Determine the issue number from the branch name (`<REPO>-<ISSUE-NO>`).

```bash
gh issue view <issue-number> --repo danicajiao/cove --json body -q .body
```

Do not open the PR if any AC item is unmet — finish the work first. Skip this step for off-cycle branches that have no associated issue.

### Post-merge AC verification

After the user confirms a PR is merged, perform these steps **in order**:

1. **Check the AC boxes in the issue body.** Fetch the issue, mark every satisfied item `[x]`, leave unmet or deferred items `[ ]`, and write the updated body back with `gh issue edit --body-file`.

2. **Post the AC comment.** Write a comment listing each AC item with ✅ or ❌ and a brief note on how it was verified.

```bash
# 1. Fetch current issue body, edit checkboxes, write back
gh issue view <issue-number> --repo danicajiao/cove --json body -q .body
# ... update [ ] → [x] for satisfied items ...
gh issue edit <issue-number> --repo danicajiao/cove --body-file /tmp/issue-body.md

# 2. Post the verification comment
gh issue comment <issue-number> --repo danicajiao/cove --body-file /tmp/ac-comment.md
```

The comment should list each AC item with ✅ or ❌ and a brief note on how it was verified. For an issue that implements a Figma design, end the comment with the Figma nodes to mark **Completed** (see "Figma handoff status"). Skip both steps for off-cycle PRs with no associated issue.

### Pull request and issue linking

GitHub's `Closes #<issue-id>` keyword in the PR body is the standard linking mechanism. When the PR targets `main` it auto-closes the issue and populates the Development sidebar automatically. When targeting an integration branch, GitHub ignores the keyword, so the PR has no Development link unless you add one.

**Link these PRs to their issue right after `gh pr create`:**

- every cove PR that targets an integration branch;
- every `danicajiao/homelab` PR made for a cove issue. A cross-repo `Closes` never links, whatever the base branch. Link it to the issue in its `## Issue` section.

Use the GraphQL `addCloseIssueReferences` mutation. It adds the same manual link as the gear icon in the PR's Development section, and works across repos:

```bash
PR_REPO=cove; PR=420; ISSUE=398   # PR_REPO=homelab for a homelab PR
ISSUE_ID=$(gh api graphql -f query="{repository(owner:\"danicajiao\",name:\"cove\"){issue(number:$ISSUE){id}}}" -q .data.repository.issue.id)
PR_ID=$(gh api graphql -f query="{repository(owner:\"danicajiao\",name:\"$PR_REPO\"){pullRequest(number:$PR){id}}}" -q .data.repository.pullRequest.id)
gh api graphql -f query='mutation($i:ID!,$p:[ID!]!){addCloseIssueReferences(input:{issueId:$i,pullRequestIds:$p}){clientMutationId}}' \
  -f i="$ISSUE_ID" -f 'p[]'="$PR_ID"

# Verify
gh pr view $PR --repo danicajiao/$PR_REPO --json closingIssuesReferences -q '[.closingIssuesReferences[].number]'
```

- The target must be an issue, not a PR. One call links up to 10 PRs to one issue.
- `removeCloseIssueReferences` undoes a manual link. It can't remove links that come from body keywords; edit the body instead.
- A manual link never closes the issue on merge. Issues are closed in the post-merge steps above.
- Quote `'p[]'` — zsh treats an unquoted `p[]` as a glob and the call fails.

Don't use the REST API `issue` parameter (`gh api ... -F issue=<id>`). It converts an issue into a PR, and GitHub blocks it for any issue with a parent/sub-issue relationship, which is every issue in this repo.

### Cross-repo references

This project spans two repos: `danicajiao/cove` (app + services) and `danicajiao/homelab` (infrastructure). A bare `#number` in any PR or issue body always resolves within the repo it lives in. **Always use the fully qualified `owner/repo#number` format when referencing across repos.**

| Situation | Correct | Wrong |
|---|---|---|
| Referencing a homelab PR from a cove PR | `danicajiao/homelab#28` | `#28` |
| Referencing a cove issue from a homelab PR | `danicajiao/cove#234` | `#234` |

Note: `Closes owner/repo#N` does **not** auto-close cross-repo — GitHub only auto-closes issues in the same repo. Cross-repo references are documentation only.

### Issue dependency linking

Use the GitHub issue dependencies API to formally mark which issues block which. This shows a "Blocked by #X" indicator in the issue sidebar — more visible than a line in the body, and machine-readable.

Always use the internal issue `id` (not the issue number) for the `issue_id` parameter:

```bash
# Mark #225 as blocked by #224
BLOCKING_ID=$(gh api repos/danicajiao/cove/issues/224 --jq '.id')
gh api repos/danicajiao/cove/issues/225/dependencies/blocked_by \
  --method POST \
  -F issue_id=$BLOCKING_ID
```

The `github-project-planner` agent should wire these after creating sub-issues, reading dependencies from each issue's description to determine the correct relationships.

### Figma handoff status

UI work is built from Figma nodes marked **Ready for dev** in Dev Mode (see `docs/DESIGN_SYSTEM.md` "Design Handoff").

- **Before building a design**, read the status of the node the issue links to with `use_figma`: its `devStatus`, or the nearest parent's when it has none (a component set is marked through its documentation frame; snippet in `docs/DESIGN_SYSTEM.md` "Design Handoff"). If nothing up to the page is marked, the design isn't final: stop and tell the user instead of building it. `READY_FOR_DEV` or `COMPLETED` is fine to build from
- **Agents can't set statuses.** The Plugin API is read-only for `devStatus`. Never try to mark a node yourself; the user does it in Figma
- **After a UI PR merges**, the post-merge AC comment lists the Figma nodes (name and URL) for the user to mark **Completed**

### Issue-to-agent routing

| Sub-issue labels | Handled by |
|---|---|
| `ios` (matches a Figma design when also `ui/ux`) | `swiftui-engineer` |
| `docs` | `documentation-maintainer` |
| planning / epics | `github-project-planner` |
