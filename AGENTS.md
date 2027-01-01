# AGENTS.md — authoring Plans for the ShipProven Plan Catalog

You are (probably) an AI submitting a **Plan** or **PlanTemplate** to this catalog by
opening a PR. This file tells you, in machine-legible terms, how to produce one that
passes the gate — and how to read the gate's feedback and self-correct.

## The loop

1. Write a Plan to `plans/<name>.yaml` (or a PlanTemplate to `templates/<name>.yaml`).
2. Open a PR. Three checks run:
   - **`plan-lint`** — the deterministic HARD gate (rules R1–R27 + kubeconform; must pass).
   - **`plan-cluster-verify`** — server-side dry-run against the live CRD (must pass).
   - **`plan-ai-review`** — an advisory model review (never blocks).
   - **`plan-arch-review`** — an advisory ARCHITECTURE-FIT review against the
     Cartographer's dossiers (never blocks; runs with `plan-ai-review`).
3. Read the feedback (see "Reading feedback" below), fix, push again.
4. A human maintainer merges. On merge the release **auto-submits** your Plan to
   `plan-api` as a **paused proposal** (both clusters) — merging does **not** run
   it; execution is a separate, human-gated unpause. See
   [docs/plan-lifecycle.md](docs/plan-lifecycle.md).

## Machine-readable references (read these to author + repair)

- **Rule catalog:** [`docs/rules.json`](docs/rules.json) — every rule as
  `{id, title, why, fix}`. [`docs/rules.md`](docs/rules.md) is the same for humans;
  the PR comment deep-links each failure to it (e.g. `#r11`).
- **JSON Schema:** [`schemas/plan_v1alpha1.json`](schemas/plan_v1alpha1.json) and
  [`schemas/plantemplate_v1alpha1.json`](schemas/plantemplate_v1alpha1.json) —
  validate/repair your YAML against these (the gate runs `kubeconform` against them).
- **Canonical examples:** everything under [`plans/`](plans/) and
  [`templates/`](templates/) is lint-clean — pattern-match them.
- **Review format:** [`docs/review-format.md`](docs/review-format.md) — the one shape
  (`leartech.review/v1`) every review comment uses (human, model, or tool). Parse the
  fenced `json` block in any review to get `verdict` + `findings[{severity, fix, refs}]`.

## Reading feedback

The `plan-lint` PR comment contains a fenced ```json block with this shape — parse
**that**, not the prose:

```json
{ "gate": "plan-lint", "pass": false,
  "errors": [
    { "rule": "R8", "where": "plans/x.yaml step[0]=a",
      "message": "dependsOn references unknown step \"ghost\"",
      "fix": "Point dependsOn at existing step names, or remove the dangling entry.",
      "doc": ".../docs/rules.md#r8" } ] }
```

For each error: apply `fix`, consult `doc`, re-validate against the schema, push.
`plan-ai-review` adds advisory design feedback, and `plan-arch-review` adds
advisory architecture-fit findings (does the Plan duplicate a domain, ignore a
published SDK, cross dossier boundaries) — address each where sound, but only
`plan-lint` blocks the merge.

## Hard requirements (the ones that most often fail)

- **`spec.paused: true`** on every Plan (R5) — hold-by-default; a catalog Plan is a proposal.
- **`apiVersion: agent.leartech.io/v1alpha1`**, **kind** `Plan`|`PlanTemplate` (R2/R3).
- **Short DNS-1123 name**, ≤58 chars (R4).
- Each concrete step has a **name**, **kind** (`pr`|`apply`|`check`) and **agentType** (R6);
  a `use:` step carries only name/use/with/dependsOn (R14).
- **Acyclic** `dependsOn` that resolves to real steps; no self-deps (R7/R8/R11/R12).
- **No laptop/absolute paths** — reference only repo-committed or defined-store artifacts (R10).

## Step `inputs` by agent type (the shape that most often bites)

A step's `inputs` is projected verbatim into the AgentRun and consumed by the agent
runtime — so it must match what that `agentType` expects, or the agent Job fails at
run time (there is no `goal` field at step level; it goes **inside** `inputs`). R20
(no unknown CRD fields) + R21 (inputs shape per agentType) enforce this.

- **Dev agents** — `leartech-agent-go`, `leartech-agent-ng`, `leartech-agent-rust`,
  `leartech-agent-py` (every agentType whose runtime uses the default Initiative
  entrypoint). `inputs` is an **Initiative**:
  ```yaml
  inputs:
    name: kebab-id            # required — short kebab id (also the branch suffix)
    repo: owner/name          # required — owner defaults to mikelear if omitted
    branch: feat/thing        # required (legacy single-repo shape) — the branch the agent pushes to
    goal: |                   # required — what the agent must achieve + the done-check
      …
  ```
- **Infra agent** — `leartech-agent-infra`. **Infra steps are TEMPLATE-ONLY (R22):**
  a plain `kind: Plan` MUST NOT hand-author a `leartech-agent-infra` step — infra is
  privileged, cross-cutting work (release-verify / deploy-health / chart-config) that
  lives in curated, OWNERS-gated **PlanTemplates** and is composed into a Plan via a
  `use:` step (e.g. `use: verify-release-flow`). The `inputs` shape below is what you
  put on the infra step **inside a PlanTemplate**; it is **action-driven** (a fixed
  vocabulary, not a free-form goal):
  ```yaml
  inputs:
    action: chart-config             # or: release-health-check, …
    cluster: gcp                     # action-specific fields
    service: leartech-plan-api
    goal: | …                        # config actions take a goal; health checks don't
  ```
  Known actions — `chart-config` (`cluster`, `service`, `goal`), `release-health-check`
  (`service`, `namespace`, `budgetMinutes`), and the four the `verify-release-flow`
  template composes, which are what real release verification runs on:
  `release-pipeline-status`, `promote-status`, `bootjob-for-commit`, `deploy-health`.
  Use a canned action — the infra agent does not run arbitrary free-form goals.

  **Verification belongs HERE, not in a dev-agent goal (R25).** If you need to PROVE
  something — a health check, a rollout landed, an endpoint answers — it must be an
  infra step with a canned action, composed via `use:`. A `kind: check` step on a dev
  agentType CANNOT fail: a dev agent is one LLM `query()` session that exits 0 unless
  it crashes, so a goal saying "FAIL (exit non-zero) if any assertion fails" is not
  true — the runtime discards the verdict
  (`hub/status/agent-verdict-exit-code-fix-2026-08-05.md`, still SPEC). This was
  observed live on 2026-08-12: a verify step reported *six of six assertion classes
  un-executed → verdict FAIL* in prose and its session still exited 0.

  Note the trap R22 sets on its own: it pushes you OFF hand-authored infra, and the
  path of least resistance is then a dev-agent `check` step that passes every gate and
  silently cannot fail. The correct move is `use:` a PlanTemplate — or propose one.

  If no template covers your need, PROPOSE a new
  PlanTemplate (OWNERS review it) rather than hand-authoring the infra step.

  **A step is "infra" two ways — both are gated.** R22 catches it by **agentType**
  (`leartech-agent-infra*`). **R26** catches it by **target repo**: any step — even a
  `leartech-agent-go` dev step — whose `repo`/`inputs.repo` is a cluster GitOps repo
  (`jx-build-cluster-*`) is infra too, because editing cluster helmfiles /
  `config-root` is privileged cross-cutting work no matter who does it. Source-only
  helmfile edits and `config-root` edits are treated the same: both mutate cluster
  desired-state, so both are `needs-human:gitops-overlay`. A one-off GitOps change is
  an operator action; a recurring one belongs in an OWNERS-gated PlanTemplate. And
  **never instruct `config-root` edits in a goal** — it is boot-rendered output and
  hand-edits are clobbered on the next reconcile (**R27** warns when a goal names it).
- **BA agent** — `leartech-agent-ba` runs its own entrypoint (`gate.agent.ba_agent`),
  so it is neither the Initiative nor the infra-action shape. R21 does **not** yet
  enforce its inputs (it passes unvalidated); match an existing BA step if you write one.

The full rule list with rationale + fixes is `docs/rules.md`. A Plan the catalog accepts
is one the controller will admit **and** the agents can actually run.

## A design artefact is the WHOLE screen — what a design-driving goal must say

When a Plan's step builds a UI from a **sealed design artefact** (`mcp__design__read_artifact_file`,
its `option-*.html`), that artefact is a whole page — **shell included** — and the delivered page
must equal it. Two things go wrong otherwise, and both have been measured:

- the golden service template's own demo chrome ends up wrapped around the design (its nav, its demo
  screens, its token dump), and the template's own specs assert that chrome — so keeping it is the
  way to stay green;
- the goal says "match the design's LOOK", which an agent reads as *style this component*, not
  *this IS the page*.

So a design-driving goal MUST say, in these words or their like:

```
DESIGN SOURCE — SEALED ARTEFACT <id> (label <label>). Read its files with
mcp__design__read_artifact_file (never curl a signed URL):
  - DESIGN.md      — the written spec
  - option-*.html  — the approved page: THE WHOLE SCREEN, shell included

THE ARTEFACT IS THE WHOLE PAGE. It REPLACES the template's placeholder landing and any
template chrome the design does not show — template navigation, demo screens, debug
panels, and the specs/tests that assert them. Do not add the design's screen NEXT TO the
template's own page, and do not keep template chrome around it. If a delivered page
differs from the artefact, the artefact is right.
```

A *scaffold* is not a design. The golden templates are scaffolds (`AGENTS.md` in each template says
so): the auth wiring, the runtime config (`api.conf.json`), prerender/SEO and the `/auth/callback`
route are the platform contract and stay; anything that is only there as a demo of the template is
not. If the goal does not say which, the agent keeps the template's screen — the safer-looking
choice against its own gates, and the wrong one for the product.

## The design-driven step ALSO ships its tests — preview (mocked) and staging (real), in the same PR

A goal that builds a screen from a design artefact has not finished when the page renders. The
screen's STATES and the wiring that makes it work are what a test pack is for, and the step that
delivers the page delivers its packs too — **in the same PR**, because a spec nobody runs is not
coverage and a spec written in a follow-up PR never gets written.

Two lists, two environments, not one list run twice:

- **PREVIEW packs (mocked, per PR — the design's states, driven by fixtures the repo OWNS).**
  Playwright specs under `end2end-ui/` that walk the artefact's states with the peer mocked
  (`page.route` / a fixture JSON): the signed-out state, the loading state, the "unavailable / 503"
  state, and the ready state rendered from a mocked response. Plus the one assertion that catches
  the failure below every time: **the deployed landing page is the artefact's page** — the design's
  own heading/testid — and NOT the template's placeholder landing.
  Preview NEVER deploys another service to make a spec pass: a peer in preview is a mock the repo
  owns. That is the point of preview (it is where the design's surface and its error paths get
  covered cheaply), and it is the rule the first design Plan broke.
- **STAGING pack (real, per Arrival).** ONE path through the real thing — sign in with the seeded
  user, then the primary read through the real service and its datastore. That is what staging is
  for; it is not the preview pack with a different URL.

Say both in the goal:

```
TESTS IN THIS PR — the page is not the deliverable on its own.
  - end2end-ui/*.spec.ts: one spec per state the design shows (signed-out / loading / 503 /
    ready), the peer MOCKED (page.route or a fixture committed in the repo — do NOT bring
    another service into preview), and a spec asserting the landing page is the design's page,
    not the template's placeholder landing.
  - the STAGING pack: the one real end-to-end — sign in with the seeded test user, then the
    primary read against the real service. Declare it where the observer reads the pack rows
    (the cluster's config/qa-services.yaml, or the service repo's own pack declaration if that
    is where this cluster reads it) — an undeclared pack never runs.
  - do NOT copy the staging pack's real-auth spec into preview: a preview namespace deploys only
    this service, so the login spec belongs to staging (it is `testIgnore`d in preview mode by
    the template's playwright.config.ts).
```

Two structural notes, both measured:

- the preview specs live in the SERVICE repo (`end2end-ui/`), so a Plan's PR can add them;
- the staging pack ROWS live in the customer's GitOps repo (`config/qa-services.yaml`), which a
  Plan step does not target — so a step that needs a staging pack must say so and a human (or a
  follow-up gitops PR) adds the row, or the declaration moves into the service repo so one PR
  carries both. Do not invent a row in a repo the step cannot write.
